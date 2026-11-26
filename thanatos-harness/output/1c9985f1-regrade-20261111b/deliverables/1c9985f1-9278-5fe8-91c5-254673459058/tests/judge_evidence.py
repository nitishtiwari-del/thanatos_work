import os, pathlib, re, shutil, subprocess, sys, tempfile

PART_LIMIT = 1024 * 1024
FILE_LIMIT = 256 * 1024
EMPTY_TREE = "4b825dc642cb6eb9a060e54bf8d69288fbee4904"
LOCKFILES = {"go.sum", "go.work.sum", "package-lock.json", "npm-shrinkwrap.json", "yarn.lock", "pnpm-lock.yaml",
             "bun.lockb", "bun.lock", "Cargo.lock", "Gemfile.lock", "poetry.lock", "uv.lock", "Pipfile.lock", "composer.lock"}
VENDORED = re.compile(r"(^|/)(vendor|node_modules|third_party)/")
GENERATED_NAME = re.compile(r"\.min\.(js|css)$|\.map$|\.pb\.go$|_generated\.\w+$|(^|/)zz_generated[^/]*$")
GENERATED_HEADER = re.compile(rb"^// Code generated .* DO NOT EDIT\.$", re.M)


def main(workspace, base, out):
    tmp = pathlib.Path(tempfile.mkdtemp(prefix="judge-evidence-"))
    try:
        blocks = build(pathlib.Path(workspace), base, tmp)
    finally:
        shutil.rmtree(tmp, ignore_errors=True)
    out = pathlib.Path(out)
    if out.is_dir(): shutil.rmtree(out)
    elif out.exists(): out.unlink()
    parts = pack(blocks)
    if len(parts) == 1:
        out.write_bytes(parts[0])
    else:
        out.mkdir()
        for i, part in enumerate(parts, 1): (out / f"part-{i:03d}.diff").write_bytes(part)
    print(f"judge evidence: {sum(map(len, parts))} bytes in {len(parts)} part(s)")


def build(ws, base, tmp):
    (tmp / "home").mkdir(); (tmp / "objects").mkdir()
    env = {"PATH": "/usr/local/bin:/usr/bin:/bin", "HOME": str(tmp / "home"), "LC_ALL": "C.UTF-8",
           "GIT_CONFIG_NOSYSTEM": "1", "GIT_CONFIG_GLOBAL": "/dev/null", "GIT_TERMINAL_PROMPT": "0",
           "GIT_INDEX_FILE": str(tmp / "index"), "GIT_OBJECT_DIRECTORY": str(tmp / "objects")}
    prefix = []
    if os.geteuid() == 0:
        for p in tmp.rglob("*"): os.chown(p, 1000, 1000)
        os.chown(tmp, 1000, 1000)
        prefix = ["setpriv", "--reuid", "1000", "--regid", "1000", "--clear-groups", "--"]
    opts = ["-c", "safe.directory=*", "-c", "core.fsmonitor=false", "-c", "core.hooksPath=/dev/null", "-c", "core.quotePath=false"]

    def git(*args, check=True, data=b""):
        p = subprocess.run(prefix + ["git", *opts, *args], cwd=ws, env=env, input=data,
                           stdout=subprocess.PIPE, stderr=subprocess.PIPE, timeout=900)
        if check and p.returncode: raise RuntimeError(f"git {args[0]} failed: {p.stderr.decode(errors='replace')[:2000]}")
        return p

    note = ""
    probe = git("rev-parse", "--absolute-git-dir", check=False)
    if probe.returncode == 0:
        gitdir = pathlib.Path(probe.stdout.decode().strip())
        env["GIT_ALTERNATE_OBJECT_DIRECTORIES"] = str(gitdir / "objects")
        head = git("rev-parse", "--verify", "--quiet", "HEAD^{commit}", check=False).stdout.decode().strip()
        if git("rev-parse", "--verify", "--quiet", f"{base}^{{commit}}", check=False).returncode == 0:
            start = base
        else:
            roots = git("rev-list", "--max-parents=0", "HEAD", check=False).stdout.decode().split() if head else []
            start = roots[-1] if roots else EMPTY_TREE
            note = f"# base commit {base} is not in the workspace history; diffing against {start}\n"
        git("read-tree", head or "--empty")
    else:
        git("init", "-q", "--bare", str(tmp / "git"))
        env.update(GIT_DIR=str(tmp / "git"), GIT_WORK_TREE=str(ws))
        start = EMPTY_TREE
        note = "# workspace has no readable git repository; every file is shown as added\n"
    git("add", "-A", "--ignore-errors", "--", ".", check=False)

    raw = git("diff", "--cached", "--no-renames", "--raw", "-z", "--abbrev=40", start).stdout.split(b"\0")
    binary = set()
    num = git("diff", "--cached", "--no-renames", "--numstat", "-z", start).stdout.split(b"\0")
    for rec in num:
        if rec.startswith(b"-\t-\t"): binary.add(os.fsdecode(rec[4:]))
    entries = []
    for i in range(0, len(raw) - 1, 2):
        meta, path = raw[i].decode(), os.fsdecode(raw[i + 1])
        if not meta.startswith(":"): continue
        old_mode, new_mode, old_sha, new_sha, status = meta[1:].split()
        entries.append((status, path, old_mode, new_mode, old_sha, new_sha))
    shas = sorted({s for e in entries for s in e[4:6] if s.strip("0")})
    sizes = {}
    if shas:
        check = git("cat-file", "--batch-check=%(objectname) %(objectsize)", check=False,
                    data="\n".join(shas).encode() + b"\n")
        for line in check.stdout.decode().splitlines():
            sha, _, size = line.partition(" ")
            if size.isdigit(): sizes[sha] = int(size)

    deleted, listed, diffs = [], [], []
    for status, path, old_mode, new_mode, old_sha, new_sha in entries:
        name = path.rsplit("/", 1)[-1]
        if status == "D":
            deleted.append(shown(path)); continue
        reason = None
        if "160000" in (old_mode, new_mode): reason = "submodule"
        elif name in LOCKFILES or name.endswith(".lock"): reason = "lockfile"
        elif VENDORED.search(path): reason = "vendored"
        elif GENERATED_NAME.search(path): reason = "generated"
        elif path in binary: reason = "binary"
        elif max(sizes.get(old_sha, 0), sizes.get(new_sha, 0)) > FILE_LIMIT:
            reason = f"over {FILE_LIMIT // 1024} KiB"
        elif GENERATED_HEADER.search(git("cat-file", "blob", new_sha).stdout[:16384]):
            reason = "generated"
        if reason:
            listed.append(f"{shown(path)} ({reason}, {sizes.get(new_sha, 0)} bytes)"); continue
        d = git("diff", "--cached", "--no-color", "--no-ext-diff", "--no-textconv", "--irreversible-delete",
                "--unified=2", "--no-renames", start, "--", f":(literal){path}").stdout
        if d: diffs.append(d.decode(errors="replace"))

    header = [f"# Changes in /workspace against {start}: committed, staged, unstaged and untracked work.\n", note]
    if deleted:
        header.append(f"# Deleted files ({len(deleted)}), named only:\n")
        header += [f"#   {p}\n" for p in deleted]
    if listed:
        header.append(f"# Changed files listed but not diffed ({len(listed)}):\n")
        header += [f"#   {p}\n" for p in listed]
    if not diffs:
        header.append("# No text changes to show.\n")
    return ["".join(header)] + diffs


def shown(path):
    return os.fsencode(path).decode(errors="replace")


def pack(blocks):
    parts, cur = [], b""
    for block in blocks:
        data = block.encode()
        if len(cur) + len(data) <= PART_LIMIT:
            cur += data; continue
        if cur: parts.append(cur); cur = b""
        if len(data) <= PART_LIMIT:
            cur = data; continue
        for line in data.splitlines(keepends=True):
            while len(line) > PART_LIMIT:
                cut = PART_LIMIT
                while cut and (line[cut] & 0xC0) == 0x80: cut -= 1
                if cur: parts.append(cur); cur = b""
                parts.append(line[:cut]); line = line[cut:]
            if cur and len(cur) + len(line) > PART_LIMIT:
                parts.append(cur); cur = b""
            cur += line
    if cur or not parts: parts.append(cur)
    return parts


if __name__ == "__main__":
    main(*sys.argv[1:4])
