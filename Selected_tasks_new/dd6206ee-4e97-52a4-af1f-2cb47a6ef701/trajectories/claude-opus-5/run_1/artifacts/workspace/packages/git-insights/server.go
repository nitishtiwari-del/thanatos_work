package gitinsights

import (
	"fmt"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/basitalisandhu/dev-mcp-servers/internal/jsval"
	"github.com/basitalisandhu/dev-mcp-servers/internal/mcp"
)

// ServerName and ServerVersion identify this server to clients.
const (
	ServerName    = "git-insights"
	ServerVersion = "0.1.0"
)

// Field and record separators used in the git --format strings.
const (
	sep = "\x1f"
	rec = "\x1e"
)

var readOnly = mcp.Annotations{ReadOnly: true, Destructive: false, Idempotent: true, OpenWorld: false}

func repoParam() *mcp.Param {
	return mcp.Str("repo").Len(1, 4096).Desc("Path to the repository (any directory inside the work tree).")
}

func revParam() *mcp.Param {
	return mcp.Str("rev").Len(1, 200).Optional().Desc("Branch, tag, commit or HEAD~n. Default HEAD.")
}

func sinceParam() *mcp.Param {
	return mcp.Str("since").Len(1, 64).Optional().Desc("Only commits after this date, in any form git accepts, for example 2026-01-01 or '3 months ago'.")
}

func untilParam() *mcp.Param {
	return mcp.Str("until").Len(1, 64).Optional().Desc("Only commits before this date.")
}

func pathParam() *mcp.Param {
	return mcp.Str("path").Len(1, 1024).Optional().Desc("Limit to this file or directory, relative to the repository root.")
}

// isoZ keeps one canonical form for UTC offsets, which git prints as +00:00 or Z.
func isoZ(date string) string {
	if strings.HasSuffix(date, "+00:00") {
		return strings.TrimSuffix(date, "+00:00") + "Z"
	}
	return date
}

// NewServer builds the git-insights MCP server.
func NewServer() *mcp.Server {
	return &mcp.Server{
		Name:    ServerName,
		Version: ServerVersion,
		Instructions: "Read-only statistics for a local git repository: repo_summary (branch, head, remotes, counts), git_log (commits with filters), blame_summary (who owns the lines of a file), " +
			"churn (files changed most often, with lines added and removed), authors (commits per author with first and last dates) and large_files (biggest blobs in a tree or in history). " +
			"Every tool takes a repo path. Nothing is written, fetched or checked out; remote URLs are shown with credentials removed.",
		Tools: []*mcp.Tool{
			{
				Name:  "repo_summary",
				Title: "Summarise a repository",
				Description: "Return the repository's top-level path, current branch, HEAD commit (hash, author, date, subject), remotes with credential-free URLs, number of commits reachable from HEAD, " +
					"number of tags and local branches, and the count of modified or untracked files in the work tree.",
				Params:      []*mcp.Param{repoParam()},
				Annotations: readOnly,
				Handler:     repoSummaryTool,
			},
			{
				Name:  "git_log",
				Title: "List commits",
				Description: "List commits reachable from rev (default HEAD), newest first, with hash, short hash, author name and email, ISO date, subject and (optionally) the files touched. " +
					"Filters: path, author (substring of name or email), since, until, grep (substring of the message), no_merges. limit is 1 to 500, default 50.",
				Params: []*mcp.Param{
					repoParam(), revParam(),
					mcp.Int("limit").Range(1, 500).Optional(),
					pathParam(),
					mcp.Str("author").Len(1, 200).Optional(),
					sinceParam(), untilParam(),
					mcp.Str("grep").Len(1, 200).Optional(),
					mcp.Bool("no_merges").Optional(),
					mcp.Bool("with_files").Optional().Desc("Include the list of files changed by each commit. Default false."),
				},
				Annotations: readOnly,
				Handler:     gitLogTool,
			},
			{
				Name:  "blame_summary",
				Title: "Summarise blame for a file",
				Description: "Attribute every line of one file at rev (default HEAD) to its last author and return, per author, the number of lines, the percentage, and the most recent commit date; plus the total " +
					"line count and the number of distinct commits involved. With ignore_whitespace, whitespace-only changes are attributed to the earlier author.",
				Params: []*mcp.Param{
					repoParam(),
					mcp.Str("path").Len(1, 1024).Desc("File path relative to the repository root."),
					revParam(),
					mcp.Bool("ignore_whitespace").Optional(),
				},
				Annotations: readOnly,
				Handler:     blameSummaryTool,
			},
			{
				Name:  "churn",
				Title: "Files changed most often",
				Description: "Rank files by how many commits touched them, with lines added and removed, over the commits reachable from rev (default HEAD) and optionally limited by since, until and path. " +
					"Renames are followed and reported under the newest name. Binary files count commits but not lines. limit is 1 to 200, default 25. Also returns the number of commits examined.",
				Params: []*mcp.Param{
					repoParam(), revParam(), sinceParam(), untilParam(), pathParam(),
					mcp.Int("limit").Range(1, 200).Optional(),
					mcp.Int("max_commits").Range(1, 20000).Optional().Desc("Cap on commits examined. Default 5000."),
				},
				Annotations: readOnly,
				Handler:     churnTool,
			},
			{
				Name:  "authors",
				Title: "Commits per author",
				Description: "Count commits per author (grouped by email) over the commits reachable from rev (default HEAD), optionally limited by since, until and path, with each author's first and last commit dates. " +
					"Merge commits are excluded unless include_merges is true.",
				Params: []*mcp.Param{
					repoParam(), revParam(), sinceParam(), untilParam(), pathParam(),
					mcp.Bool("include_merges").Optional(),
					mcp.Int("limit").Range(1, 500).Optional().Desc("Default 50."),
				},
				Annotations: readOnly,
				Handler:     authorsTool,
			},
			{
				Name:  "large_files",
				Title: "Largest files",
				Description: "List the largest blobs in the tree at rev (default HEAD) with their paths and sizes in bytes. With include_history, instead scan every object reachable from any ref " +
					"(git rev-list --objects --all piped to cat-file --batch-check) and report the largest blobs ever committed, including ones no longer in the tree, which is what makes a clone big. " +
					"limit is 1 to 100, default 20.",
				Params: []*mcp.Param{
					repoParam(), revParam(),
					mcp.Int("limit").Range(1, 100).Optional(),
					mcp.Bool("include_history").Optional(),
				},
				Annotations: readOnly,
				Handler:     largeFilesTool,
			},
		},
	}
}

// guard turns a git failure into the tool's error result.
func guard(err error) mcp.Result {
	var gitErr *Error
	if ok := asGitError(err, &gitErr); ok {
		return mcp.Fail(gitErr.Message)
	}
	return mcp.Failf("unexpected error: %s", err)
}

func asGitError(err error, target **Error) bool {
	if gitErr, ok := err.(*Error); ok {
		*target = gitErr
		return true
	}
	return false
}

func repoSummaryTool(args mcp.Args) mcp.Result {
	info, err := OpenRepo(args.Str("repo"))
	if err != nil {
		return guard(err)
	}
	top := info.Cwd()
	branch := ""
	if out, err := RunGit(top, "rev-parse", "--abbrev-ref", "HEAD"); err == nil {
		branch = strings.TrimSpace(out)
	}
	headRaw := ""
	if out, err := RunGit(top, "log", "-1", "--format=%H"+sep+"%an"+sep+"%aI"+sep+"%s"); err == nil {
		headRaw = out
	}
	fields := strings.Split(strings.TrimSpace(headRaw), sep)
	head := jsval.NullValue()
	if len(fields) > 0 && fields[0] != "" {
		date := ""
		if len(fields) > 2 {
			date = isoZ(fields[2])
		}
		subject := ""
		if len(fields) > 3 {
			subject = fields[3]
		}
		author := ""
		if len(fields) > 1 {
			author = fields[1]
		}
		head = jsval.O(
			jsval.P("hash", jsval.S(fields[0])),
			jsval.P("author", jsval.S(author)),
			jsval.P("date", jsval.S(date)),
			jsval.P("subject", jsval.S(subject)),
		)
	}
	remotes := []jsval.Value{}
	if out, err := RunGit(top, "remote", "-v"); err == nil {
		for _, line := range nonEmptyLines(out) {
			parts := regexp.MustCompile(`\s+`).Split(line, -1)
			if len(parts) > 2 && parts[2] == "(fetch)" {
				remotes = append(remotes, jsval.O(
					jsval.P("name", jsval.S(parts[0])),
					jsval.P("url", jsval.S(SanitizeRemoteURL(parts[1]))),
				))
			}
		}
	}
	commitCount := 0.0
	if out, err := RunGit(top, "rev-list", "--count", "HEAD"); err == nil {
		commitCount = toNumber(strings.TrimSpace(out))
	}
	tags := 0
	if out, err := RunGit(top, "tag", "--list"); err == nil {
		tags = len(nonEmptyLines(out))
	}
	branches := 0
	if out, err := RunGit(top, "branch", "--list", "--format=%(refname:short)"); err == nil {
		branches = len(nonEmptyLines(out))
	}
	workTree := jsval.NullValue()
	if !info.Bare {
		status := ""
		if out, err := RunGit(top, "status", "--porcelain", "--untracked-files=normal"); err == nil {
			status = out
		}
		modified, untracked := 0, 0
		for _, line := range nonEmptyLines(status) {
			if strings.HasPrefix(line, "??") {
				untracked++
			} else {
				modified++
			}
		}
		workTree = jsval.O(
			jsval.P("modified", jsval.I(modified)),
			jsval.P("untracked", jsval.I(untracked)),
		)
	}
	if branch == "HEAD" {
		branch = "(detached)"
	}
	return mcp.JSONResult(jsval.O(
		jsval.P("path", jsval.S(info.Path)),
		jsval.P("top_level", jsval.S(top)),
		jsval.P("bare", jsval.B(info.Bare)),
		jsval.P("branch", jsval.S(branch)),
		jsval.P("head", head),
		jsval.P("remotes", jsval.A(remotes...)),
		jsval.P("commits", jsval.N(commitCount)),
		jsval.P("tags", jsval.I(tags)),
		jsval.P("branches", jsval.I(branches)),
		jsval.P("work_tree", workTree),
	))
}

func gitLogTool(args mcp.Args) mcp.Result {
	info, err := OpenRepo(args.Str("repo"))
	if err != nil {
		return guard(err)
	}
	withFiles := args.BoolOr("with_files", false)
	cmd := []string{"log", "--format=" + rec + "%H" + sep + "%h" + sep + "%an" + sep + "%ae" + sep + "%aI" + sep + "%s",
		"-n", strconv.Itoa(args.Int("limit", 50)), "--date=iso-strict"}
	if args.BoolOr("no_merges", false) {
		cmd = append(cmd, "--no-merges")
	}
	for _, filter := range []struct {
		name  string
		flag  string
		max   int
		extra []string
	}{
		{"author", "--author=", 200, nil},
		{"since", "--since=", 64, nil},
		{"until", "--until=", 64, nil},
		{"grep", "--grep=", 200, []string{"--fixed-strings"}},
	} {
		if !args.Has(filter.name) {
			continue
		}
		value, err := SafeText(args.Str(filter.name), filter.name, filter.max)
		if err != nil {
			return guard(err)
		}
		cmd = append(cmd, filter.flag+value)
		cmd = append(cmd, filter.extra...)
	}
	if withFiles {
		cmd = append(cmd, "--name-only")
	}
	rev, err := SafeRev(args.Str("rev"), args.Has("rev"))
	if err != nil {
		return guard(err)
	}
	cmd = append(cmd, rev, "--")
	if args.Has("path") {
		path, err := SafePath(args.Str("path"))
		if err != nil {
			return guard(err)
		}
		cmd = append(cmd, path)
	}
	out, err := RunGit(info.Cwd(), cmd...)
	if err != nil {
		return guard(err)
	}
	commits := []jsval.Value{}
	for _, chunk := range strings.Split(out, rec) {
		trimmed := strings.TrimSpace(chunk)
		if trimmed == "" {
			continue
		}
		lines := strings.Split(trimmed, "\n")
		fields := strings.Split(lines[0], sep)
		entry := jsval.NewObj()
		entry.Set("hash", jsval.S(field(fields, 0)))
		entry.Set("short", jsval.S(field(fields, 1)))
		entry.Set("author", jsval.S(field(fields, 2)))
		entry.Set("email", jsval.S(field(fields, 3)))
		entry.Set("date", jsval.S(isoZ(field(fields, 4))))
		entry.Set("subject", jsval.S(field(fields, 5)))
		if withFiles {
			files := []jsval.Value{}
			for _, l := range lines[1:] {
				if trimmedLine := strings.TrimSpace(l); trimmedLine != "" {
					files = append(files, jsval.S(trimmedLine))
				}
			}
			entry.Set("files", jsval.A(files...))
		}
		commits = append(commits, entry.Value())
	}
	return mcp.JSONResult(jsval.O(
		jsval.P("repo", jsval.S(info.TopLevel)),
		jsval.P("rev", jsval.S(args.StrOr("rev", "HEAD"))),
		jsval.P("count", jsval.I(len(commits))),
		jsval.P("commits", jsval.A(commits...)),
	))
}

var blameHeader = regexp.MustCompile(`^[0-9a-f]{40} \d+ \d+`)

func blameSummaryTool(args mcp.Args) mcp.Result {
	info, err := OpenRepo(args.Str("repo"))
	if err != nil {
		return guard(err)
	}
	cmd := []string{"blame", "--line-porcelain"}
	if args.BoolOr("ignore_whitespace", false) {
		cmd = append(cmd, "-w")
	}
	rev, err := SafeRev(args.Str("rev"), args.Has("rev"))
	if err != nil {
		return guard(err)
	}
	path, err := SafePath(args.Str("path"))
	if err != nil {
		return guard(err)
	}
	cmd = append(cmd, rev, "--", path)
	out, err := RunGit(info.Cwd(), cmd...)
	if err != nil {
		return guard(err)
	}
	type authorStat struct {
		lines  int
		latest float64
		email  string
	}
	order := []string{}
	byAuthor := map[string]*authorStat{}
	commits := map[string]bool{}
	total := 0
	currentAuthor, currentEmail := "", ""
	currentTime := 0.0
	hasAuthor := false
	for _, line := range strings.Split(out, "\n") {
		switch {
		case blameHeader.MatchString(line):
			commits[line[:40]] = true
			currentAuthor, currentEmail, currentTime, hasAuthor = "", "", 0, false
		case strings.HasPrefix(line, "author "):
			currentAuthor = line[len("author "):]
			hasAuthor = true
		case strings.HasPrefix(line, "author-mail "):
			currentEmail = strings.NewReplacer("<", "", ">", "").Replace(line[len("author-mail "):])
		case strings.HasPrefix(line, "author-time "):
			currentTime = toNumber(line[len("author-time "):])
		case strings.HasPrefix(line, "\t"):
			total++
			key := "unknown"
			if hasAuthor {
				key = currentAuthor
			}
			entry, ok := byAuthor[key]
			if !ok {
				entry = &authorStat{email: currentEmail}
				byAuthor[key] = entry
				order = append(order, key)
			}
			entry.lines++
			entry.latest = math.Max(entry.latest, currentTime)
		}
	}
	type row struct {
		author string
		stat   *authorStat
	}
	rows := make([]row, 0, len(order))
	for _, key := range order {
		rows = append(rows, row{author: key, stat: byAuthor[key]})
	}
	sort.SliceStable(rows, func(i, j int) bool { return rows[i].stat.lines > rows[j].stat.lines })
	authors := make([]jsval.Value, 0, len(rows))
	for _, r := range rows {
		percent := 0.0
		if total != 0 {
			percent = math.Floor(float64(r.stat.lines)/float64(total)*1000+0.5) / 10
		}
		latest := jsval.NullValue()
		if r.stat.latest != 0 {
			latest = jsval.S(isoMillis(int64(r.stat.latest) * 1000))
		}
		authors = append(authors, jsval.O(
			jsval.P("author", jsval.S(r.author)),
			jsval.P("email", jsval.S(r.stat.email)),
			jsval.P("lines", jsval.I(r.stat.lines)),
			jsval.P("percent", jsval.N(percent)),
			jsval.P("latest_commit", latest),
		))
	}
	return mcp.JSONResult(jsval.O(
		jsval.P("repo", jsval.S(info.TopLevel)),
		jsval.P("path", jsval.S(args.Str("path"))),
		jsval.P("rev", jsval.S(args.StrOr("rev", "HEAD"))),
		jsval.P("total_lines", jsval.I(total)),
		jsval.P("commits", jsval.I(len(commits))),
		jsval.P("authors", jsval.A(authors...)),
	))
}

var numstatLine = regexp.MustCompile(`^(\d+|-)\t(\d+|-)\t(.+)$`)

func churnTool(args mcp.Args) mcp.Result {
	info, err := OpenRepo(args.Str("repo"))
	if err != nil {
		return guard(err)
	}
	cmd := []string{"log", "--numstat", "-M", "--format=" + rec + "%H", "-n", strconv.Itoa(args.Int("max_commits", 5000))}
	for _, name := range []string{"since", "until"} {
		if !args.Has(name) {
			continue
		}
		value, err := SafeText(args.Str(name), name, 64)
		if err != nil {
			return guard(err)
		}
		cmd = append(cmd, "--"+name+"="+value)
	}
	rev, err := SafeRev(args.Str("rev"), args.Has("rev"))
	if err != nil {
		return guard(err)
	}
	cmd = append(cmd, rev, "--")
	if args.Has("path") {
		path, err := SafePath(args.Str("path"))
		if err != nil {
			return guard(err)
		}
		cmd = append(cmd, path)
	}
	out, err := RunGit(info.Cwd(), cmd...)
	if err != nil {
		return guard(err)
	}
	type fileStat struct {
		commits int
		added   float64
		deleted float64
		binary  bool
	}
	order := []string{}
	files := map[string]*fileStat{}
	aliases := map[string]string{}
	current := func(name string) string {
		n := name
		for hop := 0; hop < 64; hop++ {
			next, ok := aliases[n]
			if !ok {
				break
			}
			n = next
		}
		return n
	}
	commitCount := 0
	for _, chunk := range strings.Split(out, rec) {
		lines := nonEmptyLines(strings.TrimSpace(chunk))
		if len(lines) == 0 {
			continue
		}
		commitCount++
		for _, l := range lines[1:] {
			m := numstatLine.FindStringSubmatch(l)
			if m == nil {
				continue
			}
			var name string
			if oldPath, newPath, ok := RenamePaths(m[3]); ok {
				name = current(newPath)
				if oldPath != name {
					aliases[oldPath] = name
				}
			} else {
				name = current(m[3])
			}
			entry, ok := files[name]
			if !ok {
				entry = &fileStat{}
				files[name] = entry
				order = append(order, name)
			}
			entry.commits++
			if m[1] == "-" {
				entry.binary = true
			} else {
				entry.added += toNumber(m[1])
				entry.deleted += toNumber(m[2])
			}
		}
	}
	type row struct {
		file string
		stat *fileStat
	}
	rows := make([]row, 0, len(order))
	for _, name := range order {
		rows = append(rows, row{file: name, stat: files[name]})
	}
	sort.SliceStable(rows, func(i, j int) bool {
		if rows[i].stat.commits != rows[j].stat.commits {
			return rows[i].stat.commits > rows[j].stat.commits
		}
		return rows[i].stat.added+rows[i].stat.deleted > rows[j].stat.added+rows[j].stat.deleted
	})
	limit := args.Int("limit", 25)
	if len(rows) > limit {
		rows = rows[:limit]
	}
	ranked := make([]jsval.Value, 0, len(rows))
	for _, r := range rows {
		ranked = append(ranked, jsval.O(
			jsval.P("file", jsval.S(r.file)),
			jsval.P("commits", jsval.I(r.stat.commits)),
			jsval.P("added", jsval.N(r.stat.added)),
			jsval.P("deleted", jsval.N(r.stat.deleted)),
			jsval.P("binary", jsval.B(r.stat.binary)),
			jsval.P("churn", jsval.N(r.stat.added+r.stat.deleted)),
		))
	}
	return mcp.JSONResult(jsval.O(
		jsval.P("repo", jsval.S(info.TopLevel)),
		jsval.P("rev", jsval.S(args.StrOr("rev", "HEAD"))),
		jsval.P("commits_examined", jsval.I(commitCount)),
		jsval.P("files_total", jsval.I(len(files))),
		jsval.P("files", jsval.A(ranked...)),
	))
}

func authorsTool(args mcp.Args) mcp.Result {
	info, err := OpenRepo(args.Str("repo"))
	if err != nil {
		return guard(err)
	}
	cmd := []string{"log", "--format=%an" + sep + "%ae" + sep + "%aI"}
	if !args.BoolOr("include_merges", false) {
		cmd = append(cmd, "--no-merges")
	}
	for _, name := range []string{"since", "until"} {
		if !args.Has(name) {
			continue
		}
		value, err := SafeText(args.Str(name), name, 64)
		if err != nil {
			return guard(err)
		}
		cmd = append(cmd, "--"+name+"="+value)
	}
	rev, err := SafeRev(args.Str("rev"), args.Has("rev"))
	if err != nil {
		return guard(err)
	}
	cmd = append(cmd, rev, "--")
	if args.Has("path") {
		path, err := SafePath(args.Str("path"))
		if err != nil {
			return guard(err)
		}
		cmd = append(cmd, path)
	}
	out, err := RunGit(info.Cwd(), cmd...)
	if err != nil {
		return guard(err)
	}
	type authorStat struct {
		name    string
		commits int
		first   string
		last    string
	}
	order := []string{}
	byEmail := map[string]*authorStat{}
	total := 0
	for _, line := range strings.Split(out, "\n") {
		if line == "" {
			continue
		}
		fields := strings.Split(line, sep)
		name, email := field(fields, 0), field(fields, 1)
		date := isoZ(field(fields, 2))
		total++
		key := strings.ToLower(email)
		entry, ok := byEmail[key]
		if !ok {
			byEmail[key] = &authorStat{name: name, commits: 1, first: date, last: date}
			order = append(order, key)
			continue
		}
		entry.commits++
		if date < entry.first {
			entry.first = date
		}
		if date > entry.last {
			entry.last = date
		}
	}
	type row struct {
		email string
		stat  *authorStat
	}
	rows := make([]row, 0, len(order))
	for _, email := range order {
		rows = append(rows, row{email: email, stat: byEmail[email]})
	}
	sort.SliceStable(rows, func(i, j int) bool { return rows[i].stat.commits > rows[j].stat.commits })
	limit := args.Int("limit", 50)
	if len(rows) > limit {
		rows = rows[:limit]
	}
	authors := make([]jsval.Value, 0, len(rows))
	for _, r := range rows {
		percent := 0.0
		if total != 0 {
			percent = math.Floor(float64(r.stat.commits)/float64(total)*1000+0.5) / 10
		}
		authors = append(authors, jsval.O(
			jsval.P("email", jsval.S(r.email)),
			jsval.P("name", jsval.S(r.stat.name)),
			jsval.P("commits", jsval.I(r.stat.commits)),
			jsval.P("percent", jsval.N(percent)),
			jsval.P("first_commit", jsval.S(r.stat.first)),
			jsval.P("last_commit", jsval.S(r.stat.last)),
		))
	}
	return mcp.JSONResult(jsval.O(
		jsval.P("repo", jsval.S(info.TopLevel)),
		jsval.P("rev", jsval.S(args.StrOr("rev", "HEAD"))),
		jsval.P("commits", jsval.I(total)),
		jsval.P("authors", jsval.A(authors...)),
	))
}

var lsTreeLine = regexp.MustCompile(`^(\d+) (\w+) ([0-9a-f]+)\s+(\d+|-)\t(.+)$`)

func largeFilesTool(args mcp.Args) mcp.Result {
	info, err := OpenRepo(args.Str("repo"))
	if err != nil {
		return guard(err)
	}
	cwd := info.Cwd()
	n := args.Int("limit", 20)
	if args.BoolOr("include_history", false) {
		out, err := PipeGit(cwd,
			[]string{"rev-list", "--objects", "--all"},
			[]string{"cat-file", "--batch-check=%(objecttype) %(objectname) %(objectsize) %(rest)"})
		if err != nil {
			return guard(err)
		}
		type blob struct {
			hash string
			size float64
			path jsval.Value
		}
		blobs := []blob{}
		for _, line := range strings.Split(out, "\n") {
			if !strings.HasPrefix(line, "blob ") {
				continue
			}
			parts := strings.Split(line, " ")
			path := jsval.NullValue()
			if len(parts) > 3 {
				joined := strings.Join(parts[3:], " ")
				if joined != "" {
					path = jsval.S(joined)
				}
			}
			size := 0.0
			if len(parts) > 2 {
				size = toNumber(parts[2])
			}
			blobs = append(blobs, blob{hash: field(parts, 1), size: size, path: path})
		}
		sort.SliceStable(blobs, func(i, j int) bool { return blobs[i].size > blobs[j].size })
		if len(blobs) > n {
			blobs = blobs[:n]
		}
		items := make([]jsval.Value, 0, len(blobs))
		for _, b := range blobs {
			items = append(items, jsval.O(
				jsval.P("hash", jsval.S(b.hash)),
				jsval.P("size", jsval.N(b.size)),
				jsval.P("path", b.path),
			))
		}
		return mcp.JSONResult(jsval.O(
			jsval.P("repo", jsval.S(info.TopLevel)),
			jsval.P("scope", jsval.S("history")),
			jsval.P("files", jsval.A(items...)),
		))
	}
	rev, err := SafeRev(args.Str("rev"), args.Has("rev"))
	if err != nil {
		return guard(err)
	}
	out, err := RunGit(cwd, "ls-tree", "-r", "-l", rev)
	if err != nil {
		return guard(err)
	}
	type blob struct {
		hash string
		size float64
		path string
	}
	blobs := []blob{}
	for _, line := range nonEmptyLines(out) {
		m := lsTreeLine.FindStringSubmatch(line)
		if m == nil || m[2] != "blob" {
			continue
		}
		size := 0.0
		if m[4] != "-" {
			size = toNumber(m[4])
		}
		blobs = append(blobs, blob{hash: m[3], size: size, path: m[5]})
	}
	sort.SliceStable(blobs, func(i, j int) bool { return blobs[i].size > blobs[j].size })
	if len(blobs) > n {
		blobs = blobs[:n]
	}
	items := make([]jsval.Value, 0, len(blobs))
	for _, b := range blobs {
		items = append(items, jsval.O(
			jsval.P("hash", jsval.S(b.hash)),
			jsval.P("size", jsval.N(b.size)),
			jsval.P("path", jsval.S(b.path)),
		))
	}
	return mcp.JSONResult(jsval.O(
		jsval.P("repo", jsval.S(info.TopLevel)),
		jsval.P("scope", jsval.S(fmt.Sprintf("tree at %s", args.StrOr("rev", "HEAD")))),
		jsval.P("files", jsval.A(items...)),
	))
}

func nonEmptyLines(text string) []string {
	out := []string{}
	for _, line := range strings.Split(text, "\n") {
		if line != "" {
			out = append(out, line)
		}
	}
	return out
}

func field(fields []string, i int) string {
	if i < len(fields) {
		return fields[i]
	}
	return ""
}

// toNumber converts text the way Number(text) does, yielding 0 for the empty string.
func toNumber(text string) float64 {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return 0
	}
	f, err := strconv.ParseFloat(trimmed, 64)
	if err != nil {
		return math.NaN()
	}
	return f
}

// isoMillis renders a UTC instant the way Date.prototype.toISOString does.
func isoMillis(ms int64) string {
	t := time.UnixMilli(ms).UTC()
	return fmt.Sprintf("%04d-%02d-%02dT%02d:%02d:%02d.%03dZ",
		t.Year(), int(t.Month()), t.Day(), t.Hour(), t.Minute(), t.Second(), t.Nanosecond()/1e6)
}
