package gitinsights

import (
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/basitalisandhu/dev-mcp-servers/internal/jsval"
	"github.com/basitalisandhu/dev-mcp-servers/internal/mcpserver"
)

// ServerName and ServerVersion are the identity the server reports.
const (
	ServerName    = "git-insights"
	ServerVersion = "0.1.0"
)

// unitSeparator and recordSeparator are the field markers the original uses.
const (
	sep = "\x1f"
	rec = "\x1e"
)

// jsonResult renders a value like the original's JSON.stringify(value, null, 1).
func jsonResult(value jsval.Value) mcpserver.CallToolResult {
	return mcpserver.CallToolResult{Text: jsval.MustStringify(value, 1)}
}

// failResult is the original's fail() helper.
func failResult(message string) mcpserver.CallToolResult {
	return mcpserver.CallToolResult{Text: message, IsError: true}
}

// isoZ canonicalises a UTC offset to Z.
var rePlus0000 = regexp.MustCompile(`\+00:00$`)

func isoZ(d string) string {
	return rePlus0000.ReplaceAllString(d, "Z")
}

// guarded runs fn, turning failures into error results the way the original
// does.
func guarded(fn func() (mcpserver.CallToolResult, error)) mcpserver.CallToolResult {
	out, err := fn()
	if err != nil {
		if ge, ok := err.(*GitError); ok {
			return failResult(ge.msg)
		}
		return failResult("unexpected error: " + err.Error())
	}
	return out
}

// NewServer wires the six read-only tools in the original's order.
func NewServer() *mcpserver.Server {
	server := mcpserver.New(ServerName, ServerVersion,
		"Read-only statistics for a local git repository: repo_summary (branch, head, remotes, counts), git_log (commits with filters), blame_summary (who owns the lines of a file), "+
			"churn (files changed most often, with lines added and removed), authors (commits per author with first and last dates) and large_files (biggest blobs in a tree or in history). "+
			"Every tool takes a repo path. Nothing is written, fetched or checked out; remote URLs are shown with credentials removed.")

	repoSchema := func() *mcpserver.Z {
		return mcpserver.String().Min(1).Max(4096).Describe("Path to the repository (any directory inside the work tree).")
	}
	revSchema := func() *mcpserver.Z {
		return mcpserver.String().Min(1).Max(200).Optional().Describe("Branch, tag, commit or HEAD~n. Default HEAD.")
	}
	sinceSchema := func() *mcpserver.Z {
		return mcpserver.String().Min(1).Max(64).Optional().Describe("Only commits after this date, in any form git accepts, for example 2026-01-01 or '3 months ago'.")
	}
	untilSchema := func() *mcpserver.Z {
		return mcpserver.String().Min(1).Max(64).Optional().Describe("Only commits before this date.")
	}
	pathSchema := func() *mcpserver.Z {
		return mcpserver.String().Min(1).Max(1024).Optional().Describe("Limit to this file or directory, relative to the repository root.")
	}
	readOnly := jsval.NewObj()
	readOnly.Set("readOnlyHint", true)
	readOnly.Set("destructiveHint", false)
	readOnly.Set("idempotentHint", true)
	readOnly.Set("openWorldHint", false)

	intOpt := func(min, max int) *mcpserver.Z { return mcpserver.Number().Int().Min(min).Max(max).Optional() }

	server.RegisterTool(&mcpserver.Tool{
		Name:  "repo_summary",
		Title: "Summarise a repository",
		Description: "Return the repository's top-level path, current branch, HEAD commit (hash, author, date, subject), remotes with credential-free URLs, number of commits reachable from HEAD, " +
			"number of tags and local branches, and the count of modified or untracked files in the work tree.",
		Schema:      mcpserver.Object(mcpserver.Field{Name: "repo", Schema: repoSchema()}),
		Annotations: readOnly,
		Handler: func(args *jsval.Obj) (mcpserver.CallToolResult, error) {
			return guarded(func() (mcpserver.CallToolResult, error) {
				repo, _ := args.GetString("repo")
				info, err := OpenRepo(repo)
				if err != nil {
					return mcpserver.CallToolResult{}, err
				}
				top := info.Path
				if !info.Bare {
					top = info.TopLevel
				}
				branch := ""
				if out, err := runGit(top, []string{"rev-parse", "--abbrev-ref", "HEAD"}); err == nil {
					branch = strings.TrimSpace(out)
				}
				headRaw := ""
				if out, err := runGit(top, []string{"log", "-1", "--format=%H" + sep + "%an" + sep + "%aI" + sep + "%s"}); err == nil {
					headRaw = out
				}
				head := jsval.Value(nil)
				fields := strings.Split(strings.TrimSpace(headRaw), sep)
				if fields[0] != "" {
					date := fields[2]
					if date != "" {
						date = isoZ(date)
					}
					h := jsval.NewObj()
					h.Set("hash", fields[0])
					h.Set("author", fields[1])
					h.Set("date", date)
					h.Set("subject", fields[3])
					head = h
				}
				remotes := &jsval.Arr{}
				if out, err := runGit(top, []string{"remote", "-v"}); err == nil {
					for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
						if line == "" {
							continue
						}
						parts := strings.Fields(line)
						if len(parts) >= 3 && parts[2] == "(fetch)" {
							entry := jsval.NewObj()
							entry.Set("name", parts[0])
							entry.Set("url", SanitizeRemoteUrl(parts[1]))
							remotes.Append(entry)
						}
					}
				}
				commitCount := 0.0
				if out, err := runGit(top, []string{"rev-list", "--count", "HEAD"}); err == nil {
					if n, perr := strconv.ParseFloat(strings.TrimSpace(out), 64); perr == nil {
						commitCount = n
					}
				}
				countLines := func(args ...string) float64 {
					out, err := runGit(top, args)
					if err != nil {
						return 0
					}
					n := 0
					for _, l := range strings.Split(strings.TrimSpace(out), "\n") {
						if l != "" {
							n++
						}
					}
					return float64(n)
				}
				tags := countLines("tag", "--list")
				branches := countLines("branch", "--list", "--format=%(refname:short)")
				workTree := jsval.Value(nil)
				if !info.Bare {
					status := ""
					if out, err := runGit(top, []string{"status", "--porcelain", "--untracked-files=normal"}); err == nil {
						status = out
					}
					modified, untracked := 0.0, 0.0
					for _, l := range strings.Split(status, "\n") {
						if l == "" {
							continue
						}
						if strings.HasPrefix(l, "??") {
							untracked++
						} else {
							modified++
						}
					}
					wt := jsval.NewObj()
					wt.Set("modified", modified)
					wt.Set("untracked", untracked)
					workTree = wt
				}
				result := jsval.NewObj()
				result.Set("path", info.Path)
				result.Set("top_level", top)
				result.Set("bare", info.Bare)
				if branch == "HEAD" {
					branch = "(detached)"
				}
				result.Set("branch", branch)
				result.Set("head", head)
				result.Set("remotes", remotes)
				result.Set("commits", commitCount)
				result.Set("tags", tags)
				result.Set("branches", branches)
				result.Set("work_tree", workTree)
				return jsonResult(result), nil
			}), nil
		},
	})

	logFields := func() []mcpserver.Field {
		return []mcpserver.Field{
			{Name: "repo", Schema: repoSchema()},
			{Name: "rev", Schema: revSchema()},
			{Name: "limit", Schema: intOpt(1, 500)},
			{Name: "path", Schema: pathSchema()},
			{Name: "author", Schema: mcpserver.String().Min(1).Max(200).Optional()},
			{Name: "since", Schema: sinceSchema()},
			{Name: "until", Schema: untilSchema()},
			{Name: "grep", Schema: mcpserver.String().Min(1).Max(200).Optional()},
			{Name: "no_merges", Schema: mcpserver.Boolean().Optional()},
			{Name: "with_files", Schema: mcpserver.Boolean().Optional().Describe("Include the list of files changed by each commit. Default false.")},
		}
	}

	server.RegisterTool(&mcpserver.Tool{
		Name:  "git_log",
		Title: "List commits",
		Description: "List commits reachable from rev (default HEAD), newest first, with hash, short hash, author name and email, ISO date, subject and (optionally) the files touched. " +
			"Filters: path, author (substring of name or email), since, until, grep (substring of the message), no_merges. limit is 1 to 500, default 50.",
		Schema:      mcpserver.Object(logFields()...),
		Annotations: readOnly,
		Handler: func(args *jsval.Obj) (mcpserver.CallToolResult, error) {
			return guarded(func() (mcpserver.CallToolResult, error) {
				repo, _ := args.GetString("repo")
				rev, _ := args.GetString("rev")
				limit := 50.0
				if v, ok := args.GetNumber("limit"); ok {
					limit = v
				}
				path, pathSet := args.GetString("path")
				author, authorSet := args.GetString("author")
				since, sinceSet := args.GetString("since")
				until, untilSet := args.GetString("until")
				grep, grepSet := args.GetString("grep")
				noMerges, _ := args.GetBool("no_merges")
				withFiles, _ := args.GetBool("with_files")

				info, err := OpenRepo(repo)
				if err != nil {
					return mcpserver.CallToolResult{}, err
				}
				revArg, err := SafeRev(rev, "HEAD")
				if err != nil {
					return mcpserver.CallToolResult{}, err
				}
				gitArgs := []string{"log", "--format=" + rec + "%H" + sep + "%h" + sep + "%an" + sep + "%ae" + sep + "%aI" + sep + "%s",
					"-n", strconv.FormatFloat(limit, 'f', -1, 64), "--date=iso-strict"}
				if noMerges {
					gitArgs = append(gitArgs, "--no-merges")
				}
				if authorSet {
					safe, err := SafeText(author, "author", 200)
					if err != nil {
						return mcpserver.CallToolResult{}, err
					}
					gitArgs = append(gitArgs, "--author="+safe)
				}
				if sinceSet {
					safe, err := SafeText(since, "since", 64)
					if err != nil {
						return mcpserver.CallToolResult{}, err
					}
					gitArgs = append(gitArgs, "--since="+safe)
				}
				if untilSet {
					safe, err := SafeText(until, "until", 64)
					if err != nil {
						return mcpserver.CallToolResult{}, err
					}
					gitArgs = append(gitArgs, "--until="+safe)
				}
				if grepSet {
					safe, err := SafeText(grep, "grep", 200)
					if err != nil {
						return mcpserver.CallToolResult{}, err
					}
					gitArgs = append(gitArgs, "--grep="+safe, "--fixed-strings")
				}
				if withFiles {
					gitArgs = append(gitArgs, "--name-only")
				}
				gitArgs = append(gitArgs, revArg, "--")
				if pathSet {
					safe, err := SafePath(path)
					if err != nil {
						return mcpserver.CallToolResult{}, err
					}
					gitArgs = append(gitArgs, safe)
				}
				cwd := info.Path
				if !info.Bare {
					cwd = info.TopLevel
				}
				out, err := runGit(cwd, gitArgs)
				if err != nil {
					return mcpserver.CallToolResult{}, err
				}
				commits := &jsval.Arr{}
				for _, chunk := range strings.Split(out, rec) {
					trimmed := strings.TrimSpace(chunk)
					if trimmed == "" {
						continue
					}
					lines := strings.Split(trimmed, "\n")
					header := strings.Split(lines[0], sep)
					entry := jsval.NewObj()
					entry.Set("hash", header[0])
					entry.Set("short", header[1])
					entry.Set("author", header[2])
					entry.Set("email", header[3])
					date := header[4]
					if date != "" {
						date = isoZ(date)
					}
					entry.Set("date", date)
					entry.Set("subject", header[5])
					if withFiles {
						files := &jsval.Arr{}
						for _, l := range lines[1:] {
							lt := strings.TrimSpace(l)
							if lt != "" {
								files.Append(lt)
							}
						}
						entry.Set("files", files)
					}
					commits.Append(entry)
				}
				result := jsval.NewObj()
				result.Set("repo", info.TopLevel)
				result.Set("rev", revOrHead(rev))
				result.Set("count", float64(commits.Len()))
				result.Set("commits", commits)
				return jsonResult(result), nil
			}), nil
		},
	})

	server.RegisterTool(&mcpserver.Tool{
		Name:  "blame_summary",
		Title: "Summarise blame for a file",
		Description: "Attribute every line of one file at rev (default HEAD) to its last author and return, per author, the number of lines, the percentage, and the most recent commit date; plus the total " +
			"line count and the number of distinct commits involved. With ignore_whitespace, whitespace-only changes are attributed to the earlier author.",
		Schema: mcpserver.Object(
			mcpserver.Field{Name: "repo", Schema: repoSchema()},
			mcpserver.Field{Name: "path", Schema: mcpserver.String().Min(1).Max(1024).Describe("File path relative to the repository root.")},
			mcpserver.Field{Name: "rev", Schema: revSchema()},
			mcpserver.Field{Name: "ignore_whitespace", Schema: mcpserver.Boolean().Optional()},
		),
		Annotations: readOnly,
		Handler: func(args *jsval.Obj) (mcpserver.CallToolResult, error) {
			return guarded(func() (mcpserver.CallToolResult, error) {
				repo, _ := args.GetString("repo")
				path, _ := args.GetString("path")
				rev, _ := args.GetString("rev")
				ignoreWS, _ := args.GetBool("ignore_whitespace")
				info, err := OpenRepo(repo)
				if err != nil {
					return mcpserver.CallToolResult{}, err
				}
				revArg, err := SafeRev(rev, "HEAD")
				if err != nil {
					return mcpserver.CallToolResult{}, err
				}
				safeP, err := SafePath(path)
				if err != nil {
					return mcpserver.CallToolResult{}, err
				}
				gitArgs := []string{"blame", "--line-porcelain"}
				if ignoreWS {
					gitArgs = append(gitArgs, "-w")
				}
				gitArgs = append(gitArgs, revArg, "--", safeP)
				cwd := info.Path
				if !info.Bare {
					cwd = info.TopLevel
				}
				out, err := runGit(cwd, gitArgs)
				if err != nil {
					return mcpserver.CallToolResult{}, err
				}
				type authorStat struct {
					email  string
					lines  int
					latest int64
				}
				var order []string
				byAuthor := map[string]*authorStat{}
				commits := map[string]bool{}
				total := 0
				var curAuthor, curEmail string
				var curTime int64
				authorSet, emailSet, timeSet := false, false, false
				reset := func() {
					curAuthor, curEmail, curTime = "", "", 0
					authorSet, emailSet, timeSet = false, false, false
				}
				headerLine := regexp.MustCompile(`^[0-9a-f]{40} \d+ \d+`)
				for _, line := range strings.Split(out, "\n") {
					switch {
					case headerLine.MatchString(line):
						commits[line[:40]] = true
						reset()
					case strings.HasPrefix(line, "author "):
						curAuthor = line[7:]
						authorSet = true
					case strings.HasPrefix(line, "author-mail "):
						curEmail = strings.NewReplacer("<", "", ">", "").Replace(line[12:])
						emailSet = true
					case strings.HasPrefix(line, "author-time "):
						t, _ := strconv.ParseInt(line[12:], 10, 64)
						curTime = t
						timeSet = true
					case strings.HasPrefix(line, "\t"):
						total++
						key := curAuthor
						if !authorSet {
							key = "unknown"
						}
						entry, ok := byAuthor[key]
						if !ok {
							entry = &authorStat{}
							byAuthor[key] = entry
							order = append(order, key)
						}
						entry.lines++
						if emailSet {
							entry.email = curEmail
						}
						if timeSet && curTime > entry.latest {
							entry.latest = curTime
						}
					}
				}
				authors := &jsval.Arr{}
				type row struct {
					name string
					stat *authorStat
				}
				rows := make([]row, 0, len(order))
				for _, name := range order {
					rows = append(rows, row{name, byAuthor[name]})
				}
				sort.SliceStable(rows, func(i, j int) bool { return rows[i].stat.lines > rows[j].stat.lines })
				for _, r := range rows {
					percent := 0.0
					if total > 0 {
						percent = math.Round(float64(r.stat.lines)/float64(total)*1000) / 10
					}
					entry := jsval.NewObj()
					entry.Set("author", r.name)
					entry.Set("email", r.stat.email)
					entry.Set("lines", float64(r.stat.lines))
					entry.Set("percent", percent)
					if r.stat.latest != 0 {
						entry.Set("latest_commit", time.Unix(r.stat.latest, 0).UTC().Format("2006-01-02T15:04:05.000Z"))
					} else {
						entry.Set("latest_commit", nil)
					}
					authors.Append(entry)
				}
				result := jsval.NewObj()
				result.Set("repo", info.TopLevel)
				result.Set("path", path)
				result.Set("rev", revOrHead(rev))
				result.Set("total_lines", float64(total))
				result.Set("commits", float64(len(commits)))
				result.Set("authors", authors)
				return jsonResult(result), nil
			}), nil
		},
	})

	server.RegisterTool(&mcpserver.Tool{
		Name:  "churn",
		Title: "Files changed most often",
		Description: "Rank files by how many commits touched them, with lines added and removed, over the commits reachable from rev (default HEAD) and optionally limited by since, until and path. " +
			"Renames are followed and reported under the newest name. Binary files count commits but not lines. limit is 1 to 200, default 25. Also returns the number of commits examined.",
		Schema: mcpserver.Object(
			mcpserver.Field{Name: "repo", Schema: repoSchema()},
			mcpserver.Field{Name: "rev", Schema: revSchema()},
			mcpserver.Field{Name: "since", Schema: sinceSchema()},
			mcpserver.Field{Name: "until", Schema: untilSchema()},
			mcpserver.Field{Name: "path", Schema: pathSchema()},
			mcpserver.Field{Name: "limit", Schema: intOpt(1, 200)},
			mcpserver.Field{Name: "max_commits", Schema: intOpt(1, 20000).Describe("Cap on commits examined. Default 5000.")},
		),
		Annotations: readOnly,
		Handler: func(args *jsval.Obj) (mcpserver.CallToolResult, error) {
			return guarded(func() (mcpserver.CallToolResult, error) {
				repo, _ := args.GetString("repo")
				rev, _ := args.GetString("rev")
				since, sinceSet := args.GetString("since")
				until, untilSet := args.GetString("until")
				path, pathSet := args.GetString("path")
				limit := 25.0
				if v, ok := args.GetNumber("limit"); ok {
					limit = v
				}
				maxCommits := 5000.0
				if v, ok := args.GetNumber("max_commits"); ok {
					maxCommits = v
				}
				info, err := OpenRepo(repo)
				if err != nil {
					return mcpserver.CallToolResult{}, err
				}
				revArg, err := SafeRev(rev, "HEAD")
				if err != nil {
					return mcpserver.CallToolResult{}, err
				}
				gitArgs := []string{"log", "--numstat", "-M", "--format=" + rec + "%H", "-n", strconv.FormatFloat(maxCommits, 'f', -1, 64)}
				if sinceSet {
					safe, err := SafeText(since, "since", 64)
					if err != nil {
						return mcpserver.CallToolResult{}, err
					}
					gitArgs = append(gitArgs, "--since="+safe)
				}
				if untilSet {
					safe, err := SafeText(until, "until", 64)
					if err != nil {
						return mcpserver.CallToolResult{}, err
					}
					gitArgs = append(gitArgs, "--until="+safe)
				}
				gitArgs = append(gitArgs, revArg, "--")
				if pathSet {
					safe, err := SafePath(path)
					if err != nil {
						return mcpserver.CallToolResult{}, err
					}
					gitArgs = append(gitArgs, safe)
				}
				cwd := info.Path
				if !info.Bare {
					cwd = info.TopLevel
				}
				out, err := runGit(cwd, gitArgs)
				if err != nil {
					return mcpserver.CallToolResult{}, err
				}
				type fileStat struct {
					commits int
					added   float64
					deleted float64
					binary  bool
				}
				var order []string
				files := map[string]*fileStat{}
				aliases := map[string]string{}
				current := func(name string) string {
					n := name
					for hop := 0; hop < 64; hop++ {
						next, ok := aliases[n]
						if !ok {
							return n
						}
						n = next
					}
					return n
				}
				numstat := regexp.MustCompile(`^(\d+|-)\t(\d+|-)\t(.+)$`)
				commitCount := 0
				for _, chunk := range strings.Split(out, rec) {
					var lines []string
					for _, l := range strings.Split(strings.TrimSpace(chunk), "\n") {
						if l != "" {
							lines = append(lines, l)
						}
					}
					if len(lines) == 0 {
						continue
					}
					commitCount++
					for _, l := range lines[1:] {
						m := numstat.FindStringSubmatch(l)
						if m == nil {
							continue
						}
						var name string
						if rename := RenamePaths(m[3]); rename != nil {
							name = current(rename.NewPath)
							if rename.OldPath != name {
								aliases[rename.OldPath] = name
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
							added, _ := strconv.ParseFloat(m[1], 64)
							deleted, _ := strconv.ParseFloat(m[2], 64)
							entry.added += added
							entry.deleted += deleted
						}
					}
				}
				type ranked struct {
					file string
					stat *fileStat
				}
				rankedRows := make([]ranked, 0, len(order))
				for _, name := range order {
					rankedRows = append(rankedRows, ranked{name, files[name]})
				}
				sort.SliceStable(rankedRows, func(i, j int) bool {
					if rankedRows[i].stat.commits != rankedRows[j].stat.commits {
						return rankedRows[i].stat.commits > rankedRows[j].stat.commits
					}
					ci := rankedRows[i].stat.added + rankedRows[i].stat.deleted
					cj := rankedRows[j].stat.added + rankedRows[j].stat.deleted
					return ci > cj
				})
				n := int(limit)
				if n > len(rankedRows) {
					n = len(rankedRows)
				}
				rankedArr := &jsval.Arr{}
				for _, r := range rankedRows[:n] {
					entry := jsval.NewObj()
					entry.Set("file", r.file)
					entry.Set("commits", float64(r.stat.commits))
					entry.Set("added", r.stat.added)
					entry.Set("deleted", r.stat.deleted)
					entry.Set("binary", r.stat.binary)
					entry.Set("churn", r.stat.added+r.stat.deleted)
					rankedArr.Append(entry)
				}
				result := jsval.NewObj()
				result.Set("repo", info.TopLevel)
				result.Set("rev", revOrHead(rev))
				result.Set("commits_examined", float64(commitCount))
				result.Set("files_total", float64(len(files)))
				result.Set("files", rankedArr)
				return jsonResult(result), nil
			}), nil
		},
	})

	server.RegisterTool(&mcpserver.Tool{
		Name:  "authors",
		Title: "Commits per author",
		Description: "Count commits per author (grouped by email) over the commits reachable from rev (default HEAD), optionally limited by since, until and path, with each author's first and last commit dates. " +
			"Merge commits are excluded unless include_merges is true.",
		Schema: mcpserver.Object(
			mcpserver.Field{Name: "repo", Schema: repoSchema()},
			mcpserver.Field{Name: "rev", Schema: revSchema()},
			mcpserver.Field{Name: "since", Schema: sinceSchema()},
			mcpserver.Field{Name: "until", Schema: untilSchema()},
			mcpserver.Field{Name: "path", Schema: pathSchema()},
			mcpserver.Field{Name: "include_merges", Schema: mcpserver.Boolean().Optional()},
			mcpserver.Field{Name: "limit", Schema: intOpt(1, 500).Describe("Default 50.")},
		),
		Annotations: readOnly,
		Handler: func(args *jsval.Obj) (mcpserver.CallToolResult, error) {
			return guarded(func() (mcpserver.CallToolResult, error) {
				repo, _ := args.GetString("repo")
				rev, _ := args.GetString("rev")
				since, sinceSet := args.GetString("since")
				until, untilSet := args.GetString("until")
				path, pathSet := args.GetString("path")
				includeMerges, _ := args.GetBool("include_merges")
				limit := 50.0
				if v, ok := args.GetNumber("limit"); ok {
					limit = v
				}
				info, err := OpenRepo(repo)
				if err != nil {
					return mcpserver.CallToolResult{}, err
				}
				revArg, err := SafeRev(rev, "HEAD")
				if err != nil {
					return mcpserver.CallToolResult{}, err
				}
				gitArgs := []string{"log", "--format=%an" + sep + "%ae" + sep + "%aI"}
				if !includeMerges {
					gitArgs = append(gitArgs, "--no-merges")
				}
				if sinceSet {
					safe, err := SafeText(since, "since", 64)
					if err != nil {
						return mcpserver.CallToolResult{}, err
					}
					gitArgs = append(gitArgs, "--since="+safe)
				}
				if untilSet {
					safe, err := SafeText(until, "until", 64)
					if err != nil {
						return mcpserver.CallToolResult{}, err
					}
					gitArgs = append(gitArgs, "--until="+safe)
				}
				gitArgs = append(gitArgs, revArg, "--")
				if pathSet {
					safe, err := SafePath(path)
					if err != nil {
						return mcpserver.CallToolResult{}, err
					}
					gitArgs = append(gitArgs, safe)
				}
				cwd := info.Path
				if !info.Bare {
					cwd = info.TopLevel
				}
				out, err := runGit(cwd, gitArgs)
				if err != nil {
					return mcpserver.CallToolResult{}, err
				}
				type authorRow struct {
					name    string
					commits int
					first   string
					last    string
				}
				var order []string
				byEmail := map[string]*authorRow{}
				total := 0
				for _, line := range strings.Split(out, "\n") {
					if line == "" {
						continue
					}
					fields := strings.Split(line, sep)
					date := fields[2]
					if date != "" {
						date = isoZ(date)
					}
					total++
					key := strings.ToLower(fields[1])
					entry, ok := byEmail[key]
					if !ok {
						byEmail[key] = &authorRow{name: fields[0], commits: 1, first: date, last: date}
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
					data  *authorRow
				}
				rows := make([]row, 0, len(order))
				for _, email := range order {
					rows = append(rows, row{email, byEmail[email]})
				}
				sort.SliceStable(rows, func(i, j int) bool { return rows[i].data.commits > rows[j].data.commits })
				n := int(limit)
				if n > len(rows) {
					n = len(rows)
				}
				authors := &jsval.Arr{}
				for _, r := range rows[:n] {
					percent := 0.0
					if total > 0 {
						percent = math.Round(float64(r.data.commits)/float64(total)*1000) / 10
					}
					entry := jsval.NewObj()
					entry.Set("email", r.email)
					entry.Set("name", r.data.name)
					entry.Set("commits", float64(r.data.commits))
					entry.Set("percent", percent)
					entry.Set("first_commit", r.data.first)
					entry.Set("last_commit", r.data.last)
					authors.Append(entry)
				}
				result := jsval.NewObj()
				result.Set("repo", info.TopLevel)
				result.Set("rev", revOrHead(rev))
				result.Set("commits", float64(total))
				result.Set("authors", authors)
				return jsonResult(result), nil
			}), nil
		},
	})

	server.RegisterTool(&mcpserver.Tool{
		Name:  "large_files",
		Title: "Largest files",
		Description: "List the largest blobs in the tree at rev (default HEAD) with their paths and sizes in bytes. With include_history, instead scan every object reachable from any ref " +
			"(git rev-list --objects --all piped to cat-file --batch-check) and report the largest blobs ever committed, including ones no longer in the tree, which is what makes a clone big. " +
			"limit is 1 to 100, default 20.",
		Schema: mcpserver.Object(
			mcpserver.Field{Name: "repo", Schema: repoSchema()},
			mcpserver.Field{Name: "rev", Schema: revSchema()},
			mcpserver.Field{Name: "limit", Schema: intOpt(1, 100)},
			mcpserver.Field{Name: "include_history", Schema: mcpserver.Boolean().Optional()},
		),
		Annotations: readOnly,
		Handler: func(args *jsval.Obj) (mcpserver.CallToolResult, error) {
			return guarded(func() (mcpserver.CallToolResult, error) {
				repo, _ := args.GetString("repo")
				rev, _ := args.GetString("rev")
				limit := 20.0
				if v, ok := args.GetNumber("limit"); ok {
					limit = v
				}
				includeHistory, _ := args.GetBool("include_history")
				info, err := OpenRepo(repo)
				if err != nil {
					return mcpserver.CallToolResult{}, err
				}
				cwd := info.Path
				if !info.Bare {
					cwd = info.TopLevel
				}
				n := int(limit)
				if includeHistory {
					out, err := pipeGit(cwd,
						[]string{"rev-list", "--objects", "--all"},
						[]string{"cat-file", "--batch-check=%(objecttype) %(objectname) %(objectsize) %(rest)"})
					if err != nil {
						return mcpserver.CallToolResult{}, err
					}
					type blob struct {
						hash string
						size float64
						path string
						has  bool
					}
					var blobs []blob
					for _, l := range strings.Split(out, "\n") {
						if !strings.HasPrefix(l, "blob ") {
							continue
						}
						fields := strings.Split(l, " ")
						if len(fields) < 3 {
							continue
						}
						b := blob{hash: fields[1]}
						if size, perr := strconv.ParseFloat(fields[2], 64); perr == nil {
							b.size = size
						}
						if len(fields) > 3 {
							b.path = strings.Join(fields[3:], " ")
							b.has = b.path != ""
						}
						blobs = append(blobs, b)
					}
					sort.SliceStable(blobs, func(i, j int) bool { return blobs[i].size > blobs[j].size })
					if n > len(blobs) {
						n = len(blobs)
					}
					files := &jsval.Arr{}
					for _, b := range blobs[:n] {
						entry := jsval.NewObj()
						entry.Set("hash", b.hash)
						entry.Set("size", b.size)
						if b.has {
							entry.Set("path", b.path)
						} else {
							entry.Set("path", nil)
						}
						files.Append(entry)
					}
					result := jsval.NewObj()
					result.Set("repo", info.TopLevel)
					result.Set("scope", "history")
					result.Set("files", files)
					return jsonResult(result), nil
				}
				revArg, err := SafeRev(rev, "HEAD")
				if err != nil {
					return mcpserver.CallToolResult{}, err
				}
				out, err := runGit(cwd, []string{"ls-tree", "-r", "-l", revArg})
				if err != nil {
					return mcpserver.CallToolResult{}, err
				}
				lsLine := regexp.MustCompile(`^(\d+) (\w+) ([0-9a-f]+)\s+(\d+|-)\t(.+)$`)
				type fileRow struct {
					hash string
					size float64
					path string
				}
				var rows []fileRow
				for _, l := range strings.Split(out, "\n") {
					if l == "" {
						continue
					}
					m := lsLine.FindStringSubmatch(l)
					if m == nil || m[2] != "blob" {
						continue
					}
					size := 0.0
					if m[4] != "-" {
						if s, perr := strconv.ParseFloat(m[4], 64); perr == nil {
							size = s
						}
					}
					rows = append(rows, fileRow{hash: m[3], size: size, path: m[5]})
				}
				sort.SliceStable(rows, func(i, j int) bool { return rows[i].size > rows[j].size })
				if n > len(rows) {
					n = len(rows)
				}
				files := &jsval.Arr{}
				for _, r := range rows[:n] {
					entry := jsval.NewObj()
					entry.Set("hash", r.hash)
					entry.Set("size", r.size)
					entry.Set("path", r.path)
					files.Append(entry)
				}
				result := jsval.NewObj()
				result.Set("repo", info.TopLevel)
				result.Set("scope", "tree at "+revOrHead(rev))
				result.Set("files", files)
				return jsonResult(result), nil
			}), nil
		},
	})

	return server
}

func revOrHead(rev string) string {
	if rev == "" {
		return "HEAD"
	}
	return rev
}
