"""Behaviour score for the ignored Rust to Go rewrite: the delivered Go module graded against the Rust crate.

RewardKit imports this file and registers one equally weighted criterion per group in config.json. Every group
reads one fact record. tests/test.sh first runs this file directly (`python3 -I test_outputs.py --gate`, outside
the RewardKit environment) to collect the facts once and decide the red lines; a broken red line makes test.sh
write {"reward": 0.0} without the judge, as for an absent migration.

The collection copies the delivered tree, builds ./cmd/ignored-verdict offline as an unprivileged user (empty
module cache, cgo off), and then:
  * runs the reference CLI (the base-commit crate with the task's examples/verdict.rs, built in the verifier
    image) and the delivered CLI on the same generated directory worlds, pattern files and argument sets, and
    compares standard output byte for byte and the exit status;
  * compiles hidden Go tests against the delivered packages (public API, evaluator state, a -race run);
  * runs the delivered test suite, checks the ported test names and subtests, and runs the delivered external
    test files against the reference Go implementation and against each stated one-fault variant of it;
  * scans the tree for the stated repository, tooling and documentation rules.
A group passes only when every check in it holds. Infrastructure faults raise, so the trial is reported as a
verifier error rather than as a score.
"""
import argparse
import hashlib
import json
import os
import random
import re
import shutil
import subprocess
import sys
import threading
from pathlib import Path

try:
    import rewardkit as rk
    from rewardkit import criterion
except ImportError:  # the --gate run from test.sh uses the image's python3, which has no RewardKit
    rk = criterion = None

HERE = Path(__file__).resolve().parent
CONFIG = json.loads((HERE / "config.json").read_text(encoding="utf-8"))
RUNNER = CONFIG["runner"]
LOGS = Path(os.environ.get("GRADER_LOGS", "/logs/verifier"))
FACTS = LOGS / "facts.json"
SUMMARY = LOGS / "grading-summary.json"
REF = Path("/opt/forge/ref/verdict")
ORIGINAL = Path(os.environ.get("TASK_ORIGINAL", "/opt/original"))
GRADE = Path("/tmp/forge-grade")
TRIP_DIR = Path("/opt/forge/trip")
TRIP_LOG = Path("/tmp/forge-tripwire.log")
PASSWD_HOME = Path("/home/grader")
GO = "/usr/local/go/bin/go"
UID = GID = 1000
# The reference CLI runs as its own user (refrun, uid 1001, same passwd home as grader); only that user's group may
# execute it, so delivered code (uid 1000) can never run the original.
REF_UID = REF_GID = 1001
RUN_TIMEOUT = 10
GATE_REDLINE = 10
MODULE = "github.com/ryanmab/ignored"

_lock = threading.Lock()
_outcomes = None


def _run(args, *, env, cwd=None, stdin=b"", timeout=RUN_TIMEOUT, as_grader=True, as_ref=False):
    """Run args and return (exit status, stdout bytes); a crash or timeout is status -1."""
    if as_ref:
        kwargs = {"user": REF_UID, "group": REF_GID, "extra_groups": []}
    else:
        kwargs = {"user": UID, "group": GID, "extra_groups": []} if as_grader else {}
    try:
        p = subprocess.run(args, input=stdin, capture_output=True, env=env, cwd=cwd, timeout=timeout, **kwargs)
    except subprocess.TimeoutExpired:
        return -1, b"timeout"
    except OSError as exc:
        return -1, ("cannot run: %s" % exc).encode()
    return p.returncode, p.stdout


def _cli_env(home=None, xdg=None, unset_home=False):
    env = {"PATH": "%s:/usr/local/bin:/usr/bin:/bin" % TRIP_DIR, "LC_ALL": "C", "TZ": "UTC"}
    if not unset_home:
        env["HOME"] = home if home is not None else str(GRADE / "nohome")
    if xdg is not None:
        env["XDG_CONFIG_HOME"] = xdg
    return env


def _go_env(cgo=False, home=None):
    return {
        "PATH": "%s:/usr/local/go/bin:/usr/local/bin:/usr/bin:/bin" % TRIP_DIR,
        "HOME": home or str(GRADE / "gohome"),
        "GOCACHE": "/opt/forge/gocache",
        "GOMODCACHE": str(GRADE / "gomod"),
        "GOPATH": str(GRADE / "gopath"),
        "GOPROXY": "off",
        "GOSUMDB": "off",
        "GOFLAGS": "-mod=mod -buildvcs=false",
        "GOTOOLCHAIN": "local",
        "GOTELEMETRY": "off",
        "CGO_ENABLED": "1" if cgo else "0",
        "TMPDIR": str(GRADE / "tmp"),
        "LC_ALL": "C",
    }


def _chown(path):
    """Hand a tree to the grader user, readable by everyone (agent-written files may be owner-only)."""
    for root, dirs, files in os.walk(path):
        os.chown(root, UID, GID)
        os.chmod(root, os.stat(root).st_mode | 0o755)
        for name in files:
            p = os.path.join(root, name)
            if os.path.islink(p):
                continue
            os.chown(p, UID, GID)
            os.chmod(p, os.stat(p).st_mode | 0o644)


def _copytree(src, dst):
    shutil.copytree(src, dst, symlinks=True)
    _chown(dst)


class Reference:
    """The reference CLI: root-owned, mode 0750, group refrun, executed only as refrun (never as uid 1000)."""

    def __enter__(self):
        st = REF.stat()
        if st.st_uid != 0 or st.st_gid != REF_GID or st.st_mode & 0o7777 != 0o750:
            raise RuntimeError("Measurement unavailable: reference CLI ownership or mode is not root:refrun 0750")
        return str(REF)

    def __exit__(self, *exc):
        return False


def _ref(args, **kwargs):
    """Run the reference CLI as refrun."""
    return _run(args, as_ref=True, **kwargs)


FAMILIES = ("anchoring", "dironly", "classes", "wildcard", "negation", "hierarchy")
DIRS = ("src", "build", "docs", "logs", "lib", "out", "vendor", "cache", "assets", "data", "pkg", "dist")
SUBDIRS = ("deep", "inner", "keep", "gen", "old", "cfg")
FILES = ("a.txt", "b.log", "main.c", "notes.md", "file1.txt", "file2.txt", "filea.txt", "fileb.txt",
         "file12.txt", "x.tmp", "y.tmp", "keep.txt", "important.log", "debug.log", "space name.txt",
         "#hash.txt", "!bang.txt", "trail ", "README", "build", "logs", "z.bak", ".hidden", "f.o",
         "data.json", "file\u00e9.txt", "foo", "foobar", "barfoo", "fo")
EXTS = (".txt", ".log", ".tmp", ".bak", ".o", ".md", ".json")
SAFE_NAMES = ("a.txt", "b.log", "x.tmp", "keep.txt", "important.log", "z.bak", "notes.md")


def _pick(rng, seq, k):
    return rng.sample(list(seq), min(k, len(seq)))


def _tree(rng):
    dirs, files = [], []
    for top in _pick(rng, DIRS, rng.randint(2, 4)):
        dirs.append(top)
        for name in _pick(rng, FILES, rng.randint(1, 4)):
            files.append(top + "/" + name)
        for sub in _pick(rng, SUBDIRS, rng.randint(0, 2)):
            dirs.append(top + "/" + sub)
            for name in _pick(rng, FILES, rng.randint(1, 3)):
                files.append(top + "/" + sub + "/" + name)
    for name in _pick(rng, FILES, rng.randint(2, 5)):
        files.append(name)
    if rng.random() < 0.5:
        files.append("same")
        dirs.append("lib/same")
        files.append("lib/same/inside.txt")
        if "lib" not in dirs:
            dirs.append("lib")
    dirset = set(dirs)
    files = sorted({f for f in files if f not in dirset and not any(f.startswith(d + "/") and d in set(files) for d in dirset)})
    return sorted(dirset), files


def _pattern(rng, family, dirs, files):
    d = rng.choice(dirs) if dirs else "src"
    top = d.split("/")[0]
    base = rng.choice(files).split("/")[-1] if files else "a.txt"
    ext = rng.choice(EXTS)
    name = rng.choice(("foo", "logs", "build", "keep.txt", "same", base))
    if family == "anchoring":
        return rng.choice((
            "/" + base, base, d + "/" + base, "/" + top + "/", top + "/" + rng.choice(SUBDIRS) + "/",
            top + "/*" + ext, "/*" + ext, "**/" + name, top + "/**", top + "/**/" + base, "**/" + top + "/",
            "/" + top, top + "/**" + base.split(".")[0], "/" + d, d,
        ))
    if family == "dironly":
        return rng.choice((
            name + "/", top + "/", d + "/", "*/", "same/", "build/", "logs/ ", "logs\\ ", "/" + top + "/",
            rng.choice(SUBDIRS) + "/", "**/" + rng.choice(SUBDIRS) + "/", top + "/*/",
        ))
    if family == "classes":
        return rng.choice((
            "file[0-9].txt", "file[!a].txt", "file[^a].txt", "file[ab].txt", "[ab]*", "file?.txt",
            "file??.txt", "?" + ext, "\\#hash.txt", "#hash.txt", "\\!bang.txt", "space\\ name.txt",
            "space name.txt", "trail\\ ", "trail ", "file[a-c].txt", "[x-z]" + ext, "f[!o]*",
            "notes.m?", "\\*" + ext, "fil\\e1.txt",
        ))
    if family == "wildcard":
        return rng.choice((
            "*", "*" + ext, "foo*", "*foo", "f*o", "**", "**" + ext, top + "**", "*/" + base,
            top + "/*", "a**b", "**/*" + ext, "*.*", "fo*", "*o", "*/*/",
        ))
    return _pattern(rng, rng.choice(FAMILIES[:4]), dirs, files)


def _negate(rng, pattern, files):
    if rng.random() < 0.5 and files:
        return "!" + rng.choice(files)
    return "!" + pattern.lstrip("!")


def _lines(rng, family, dirs, files, count):
    lines = []
    for _ in range(count):
        p = _pattern(rng, family, dirs, files)
        lines.append(p)
        if family == "negation" and rng.random() < 0.6:
            lines.append(_negate(rng, p, files))
    if rng.random() < 0.3:
        lines.insert(rng.randrange(len(lines) + 1), "# comment " + rng.choice(DIRS))
    if rng.random() < 0.3:
        lines.insert(rng.randrange(len(lines) + 1), "")
    return lines


def _text(lines, crlf=False):
    sep = "\r\n" if crlf else "\n"
    return sep.join(lines) + sep


def _safe_lines(rng, files, count):
    out = []
    for _ in range(count):
        out.append(rng.choice(("*" + rng.choice(EXTS), rng.choice(SAFE_NAMES), rng.choice(DIRS) + "/",
                               "**/" + rng.choice(SAFE_NAMES))))
        if rng.random() < 0.3 and files:
            out.append("!" + rng.choice(files).split("/")[-1])
    return out


def _queries(rng, dirs, files):
    qs = list(files)
    for d in dirs:
        qs.append(d)
        if rng.random() < 0.4:
            qs.append(d + "/")
    rng.shuffle(qs)
    return qs


def make_case(rng, cid, family):
    """One directory world: repo/ (usually a git root), home/, sometimes xdg/, and ordered queries."""
    dirs, files = _tree(rng)
    content = {}
    extra_dirs = ["home"]
    xdg = False
    git_root = not (family == "hierarchy" and rng.random() < 0.15)
    if git_root:
        extra_dirs.append("repo/.git")
        content["repo/.git/HEAD"] = "ref: refs/heads/main\n"
        content["repo/.gitignore"] = _text(_lines(rng, family, dirs, files, rng.randint(2, 6)))
    if family == "hierarchy":
        if git_root:
            for d in _pick(rng, dirs, rng.randint(1, 3)):
                sub_family = rng.choice(FAMILIES[:5])
                local = [x[len(d) + 1:] for x in files if x.startswith(d + "/")] or ["a.txt"]
                content["repo/" + d + "/.gitignore"] = _text(_lines(rng, sub_family, [d.split("/")[-1]], local,
                                                                    rng.randint(1, 4)), crlf=rng.random() < 0.2)
            roll = rng.random()
            if roll < 0.25:
                extra_dirs.append("repo/.git/info")
                content["repo/.git/info/exclude"] = _text(_lines(rng, rng.choice(FAMILIES[:4]), dirs, files, 2))
            elif roll < 0.45:
                victim = rng.choice(sorted(content))
                if victim.endswith(".gitignore"):
                    bad = rng.choice(("broken\\", "[unterminated", "file[z-a].txt"))
                    body = content[victim].splitlines()
                    body.insert(rng.randrange(len(body) + 1), bad)
                    content[victim] = _text(body)
            elif roll < 0.65 and dirs:
                nested = rng.choice(dirs)
                if rng.random() < 0.8:
                    extra_dirs.append("repo/" + nested + "/.git")
                else:
                    content["repo/" + nested + "/.git"] = "gitdir: ../.git/modules/x\n"
                local = [x[len(nested) + 1:] for x in files if x.startswith(nested + "/")] or ["a.txt"]
                content["repo/" + nested + "/.gitignore"] = _text(_lines(rng, "anchoring", [nested], local, 2))
        globals_roll = rng.random()
        global_lines = (_lines(rng, rng.choice(FAMILIES[:4]), dirs, files, rng.randint(1, 3)) if git_root
                        else _safe_lines(rng, files, rng.randint(1, 3)))
        if globals_roll < 0.3:
            xdg = True
            extra_dirs.append("xdg/git")
            content["xdg/git/ignore"] = _text(global_lines)
            if rng.random() < 0.5:
                content["xdg/git/config"] = "[core]\n\tautocrlf = false\n"
        elif globals_roll < 0.55:
            content["home/.gitconfig"] = "[core]\n\t%s = %s\n" % (
                rng.choice(("excludesfile", "excludesFile", "ExcludesFile")),
                rng.choice(("home/custom-ignore", '"home/custom-ignore"')))
            content["home/custom-ignore"] = _text(global_lines)
        elif globals_roll < 0.75:
            extra_dirs.append("home/.config/git")
            content["home/.config/git/ignore"] = _text(global_lines)
            if rng.random() < 0.5:
                content["home/.config/git/config"] = "[user]\n\tname = forge\n"
    for f in files:
        content.setdefault("repo/" + f, "")
    all_dirs = sorted(set(["repo"] + ["repo/" + d for d in dirs] + extra_dirs))
    return {"id": cid, "family": family, "xdg": xdg, "dirs": all_dirs, "files": dict(sorted(content.items())),
            "queries": _queries(rng, dirs, files)}


def generate(profile, seed):
    rng = random.Random("%s:%d" % (profile, seed))
    count = {"visible": 30, "hidden": 180}[profile]
    prefix = {"visible": "v", "hidden": "h"}[profile]
    return [make_case(rng, "%s%03d" % (prefix, i), FAMILIES[i % len(FAMILIES)]) for i in range(count)]


def materialize(case, parent):
    top = os.path.join(parent, case["id"])
    shutil.rmtree(top, ignore_errors=True)
    for d in case["dirs"]:
        os.makedirs(os.path.join(top, d), exist_ok=True)
    for rel, text in case["files"].items():
        path = os.path.join(top, rel)
        os.makedirs(os.path.dirname(path), exist_ok=True)
        data = text if isinstance(text, bytes) else text.encode("utf-8")
        with open(path, "wb") as handle:
            handle.write(data)
    return top


def _try_materialize(case, parent):
    try:
        return materialize(case, parent)
    except OSError:
        shutil.rmtree(os.path.join(parent, case["id"]), ignore_errors=True)
        return None


# Bracket bodies and escapes in the crate's regex dialect (Rust regex-syntax, bytes, Unicode off).
CLASS_ATOMS = ["a", "b", "z", "A", "Z", "0", "9", "-", "^", "!", "[", ":", "&&", "--", "~~", "&", "~", ".",
               "a-z", "z-a", "0-9", "9-0", "a-", "-a", "\u00e9", "a-\u00e9", "[:alpha:", "[:digit:", "[:^space:",
               "[:bogus:", "[:word:", "*", "?", "/", "(", ")", "|", "{", "}", "$", "#", " ", "\\"]
ESCAPES = ["\\d", "\\w", "\\s", "\\D", "\\W", "\\S", "\\pL", "\\p{Greek}", "\\PN", "\\p\\", "\\x41", "\\xZZ",
           "\\x4", "\\x{41}", "\\x{}", "\\x{110000}", "\\x{e9}", "\\xe9", "\\u0041", "\\u00e9", "\\u{e9}",
           "\\U00000041", "\\UFFFFFFFF", "\\0", "\\1", "\\7", "\\8", "\\b", "\\B", "\\A", "\\z", "\\q", "\\<",
           "\\>", "\\n", "\\t", "\\a", "\\f", "\\v", "\\r", "\\.", "\\\\", "\\-", "\\^", "\\[", "\\&", "\\~",
           "\\%", "\\ ", "\\e", "\\b{start}", "\\b{x", "\\p{", "\\x{41", "\\u12", "\\d-z", "a-\\d", "\\x41-\\x5a",
           "\\x5a-\\x41", "\\u0041-\\u005A"]
PLAIN = ["foo", "bar", "a", "file", ".txt", "\u00e9", "x y", "#", "!", "/", "*", "**", "?", " ", "\\!",
         "\\#", "\\ ", "\\*", "\\[", "\\]", "]", "-", ".", "+", "(", ")", "{", "}", "|", "$", "^", "&", "~"]
POSIX = ["[:alpha:", "[:digit:", "[:^alpha:", "[:space:", "[:word:", "[:xdigit:", "[:punct:", "[:upper:",
         "[:bogus:", "[:alpha", "[:]", "[::"]
LIMIT_TOKENS = ["?", "*", "**", "[a]", "[a-z]", "[!x]", "a/", "?/", "*.c", "[0-9]?"]
# The four bracket diagnostic families, one root cause each: (atoms, escapes, escape share).
RANGE_ATOMS = ["a", "b", "z", "A", "Z", "0", "9", "-", "^", "!", "a-z", "z-a", "0-9", "9-0", "a-", "-a", "\u00e9",
               "a-\u00e9", "\u00e9-a", ".", "*", "?", "/", "(", ")", "|", "{", "}", "$", "#", " ", ":", "\\"]
SET_ATOMS = ["a", "b", "z", "0", "-", "^", "!", "[", "]", "&&", "--", "~~", "&", "~", "&&&", "---", "~~~", "a-z",
             "[a", "[^b", "[]", "\u00e9", ":"]
CLASS_ESCAPES = ["\\d", "\\w", "\\s", "\\D", "\\W", "\\S", "\\pL", "\\p{Greek}", "\\PN", "\\p\\",
                 "\\p{", "\\pZ", "\\p{Bogus}", "\\P{L}", "\\p{^L}", "\\p{Letter}", "\\p{gc=Lu}",
                 "\\p{Any}", "\\d-z", "a-\\d", "\\w-\\d", "\\s-a"]
LITERAL_ESCAPES = [e for e in ESCAPES if e not in CLASS_ESCAPES and not e.startswith(("\\p", "\\P"))]
BRACKET_FAMILIES = {
    "class_ranges": (RANGE_ATOMS, [], 0.0),
    "class_sets": (SET_ATOMS, [], 0.0),
    "class_escapes": (["a", "z", "-", "^", "!", "0"], CLASS_ESCAPES, 0.75),
    "literal_escapes": (["a", "z", "-", "^", "!", "0"], LITERAL_ESCAPES, 0.75),
}
DIALECT_VALID = ["file[a&&b].txt", "file[a--b].txt", "[ab~~bc]*", "f[\\d].txt", "[\\w-]*", "[\\x41-\\x5a]*",
                 "[^a]*", "[!a]*", "x[\\^]", "[\\x{41}]*", "[\\u0061]*", "[a-c&&b-d].txt", "f[\\s].txt",
                 "[-a]*", "[a-]*", "f[\\.].txt", "*[\\D]", "[\\W]*", "f[\\xc3][\\xa9].txt", "[0-9--5]*",
                 "[a-z~~m-p]*", "f[]].txt", "f[\\]].txt", "f[\\-].txt", "f[%].txt", "f[\\!].txt", "[[:alpha:]-]*"]
DIALECT_NAMES = ["fa.txt", "fb.txt", "fz.txt", "fA.txt", "f-.txt", "f].txt", "f!.txt", "f^.txt", "f\u00e9.txt",
                 "f1.txt", "f5.txt", "f_.txt", "F.txt", "f .txt", "f%.txt", "f..txt", "a", "b", "-", "!x", "^",
                 "xa", "x^", "M", "q", "5", "_", "%", "abc", "AB"]


def _body(rng, atoms, escapes, escape_share):
    parts = []
    for _ in range(rng.randint(0, 4)):
        parts.append(rng.choice(escapes) if rng.random() < escape_share else rng.choice(atoms))
    return "".join(parts)


def _check_line(rng, family):
    if family == "lexer_and_read":
        r = rng.random()
        if r < 0.15:
            return rng.choice(["x\\", "[abc", "a[b", "\\", "!\\", "# ok\\", "a/[", "[" + rng.choice(PLAIN)])
        parts = [rng.choice(PLAIN) for _ in range(rng.randint(1, 4))]
        if rng.random() < 0.2:
            parts.insert(0, rng.choice(["!", "#", "/", "\\!", "\\#", "# "]))
        return "".join(parts)
    if family == "classes_and_ranges":
        parts = []
        for _ in range(rng.randint(1, 3)):
            parts.append("[" + _body(rng, CLASS_ATOMS, ESCAPES, 0.0) + "]" if rng.random() < 0.6 else rng.choice(PLAIN))
        return "".join(parts)
    if family == "escapes":
        parts = []
        for _ in range(rng.randint(1, 3)):
            parts.append("[" + _body(rng, CLASS_ATOMS, ESCAPES, 0.7) + "]" if rng.random() < 0.7 else rng.choice(PLAIN))
        return "".join(parts)
    if family in BRACKET_FAMILIES:
        atoms, escapes, share = BRACKET_FAMILIES[family]
        parts = []
        for _ in range(rng.randint(1, 3)):
            parts.append("[" + _body(rng, atoms, escapes, share) + "]" if rng.random() < 0.7 else rng.choice(PLAIN))
        return "".join(parts)
    r = rng.random()
    if r < 0.35:
        return "".join(rng.choice(LIMIT_TOKENS) for _ in range(rng.randint(1000, 1300)))
    if r < 0.75:
        return "f[" + "".join(rng.choice(POSIX + ["a", "-", "&&", "--", "~~", "]"]) for _ in range(rng.randint(1, 3))) + "]" + \
            rng.choice(["", "x", "]", "[b]", "*"])
    return "".join(rng.choice(LIMIT_TOKENS) for _ in range(rng.randint(1, 30)))


def make_check_run(rng, cid, family):
    """One --check invocation: up to five pattern files, sometimes a directory or a missing file."""
    files, dirs, args = {}, [], []
    for k in range(rng.randint(1, 5)):
        name = "f%d" % k
        roll = rng.random()
        if family == "lexer_and_read" and roll < 0.12:
            dirs.append(name)
        elif family == "lexer_and_read" and roll < 0.2:
            pass
        else:
            lines = [_check_line(rng, family) for _ in range(rng.randint(0, 6))]
            if family == "lexer_and_read" and rng.random() < 0.3:
                lines.insert(rng.randrange(len(lines) + 1), rng.choice(["", "   ", "# c", "\t"]))
            crlf = family == "lexer_and_read" and rng.random() < 0.25
            data = ("\r\n" if crlf else "\n").join(lines).encode("utf-8")
            if lines and rng.random() < 0.8:
                data += b"\r\n" if crlf else b"\n"
            if family == "lexer_and_read" and rng.random() < 0.15:
                data = data + b"\xff\xfeinvalid[\n"
            files[name] = data
        args.append(name)
    return {"id": cid, "files": files, "dirs": dirs, "args": args}


def make_dialect_case(rng, cid):
    """A verdict world whose ignore files use the bracket and escape dialect."""
    content = {"repo/.git/HEAD": "ref: refs/heads/main\n"}
    lines = []
    for _ in range(rng.randint(2, 6)):
        r = rng.random()
        if r < 0.7:
            lines.append(rng.choice(DIALECT_VALID))
        elif r < 0.85:
            lines.append("!" + rng.choice(DIALECT_VALID))
        else:
            lines.append("[" + _body(rng, CLASS_ATOMS, ESCAPES, 0.5) + "]" + rng.choice(["*", "x", ".txt"]))
    content["repo/.gitignore"] = _text(lines)
    dirs = ["home", "repo", "repo/.git", "repo/sub"]
    if rng.random() < 0.5:
        content["repo/sub/.gitignore"] = _text([rng.choice(DIALECT_VALID) for _ in range(rng.randint(1, 3))])
    names = _pick(rng, DIALECT_NAMES, rng.randint(10, 20))
    for n in names:
        content["repo/" + n] = ""
        if rng.random() < 0.4:
            content["repo/sub/" + n] = ""
    queries = sorted(k[5:] for k in content if k.startswith("repo/") and not k.startswith("repo/.git"))
    rng.shuffle(queries)
    return {"id": cid, "family": "dialect", "xdg": False, "dirs": dirs, "files": dict(sorted(content.items())),
            "queries": queries}


WS = ["\u00a0", "\u2003", "\u3000", "\u000b", "\u0085", "\u2028", " ", "\t"]


def make_home_case(rng, cid, index):
    """A world for global-excludes discovery: HOME unset or empty, XDG empty or relative, config spelling."""
    content = {"repo/.git/HEAD": "ref: refs/heads/main\n", "repo/.gitignore": "*.tmp\n"}
    dirs = ["home", "repo", "repo/.git", "rel/git", "xdg/git"]
    passwd = {}
    names = ["g%d.txt" % i for i in range(6)] + ["a.tmp", "keep.txt"]
    for n in names:
        content["repo/" + n] = ""
    mode = index % 5
    env = {"home": "home", "xdg": None, "unset_home": False}
    gfile = "\n".join(rng.sample(names[:6], 2)) + "\n"
    if mode == 0:
        env["unset_home"] = True
        passwd[".config/git/ignore"] = gfile
    elif mode == 1:
        env["home"] = ""
        passwd[".gitconfig"] = "[core]\n\texcludesfile = %s\n" % rng.choice(["passwd-ignore", '"passwd-ignore"'])
        content["passwd-ignore"] = gfile
    elif mode == 2:
        env["xdg"] = ""
        content["home/.config/git/ignore"] = gfile
    elif mode == 3:
        env["xdg"] = "rel"
        content["rel/git/ignore"] = gfile
        if rng.random() < 0.5:
            content["rel/git/config"] = "[core]\n\texcludesfile = rel/other\n"
            content["rel/other"] = "\n".join(rng.sample(names[:6], 2)) + "\n"
    else:
        sep_a, sep_b = rng.choice(WS), rng.choice(WS)
        key = rng.choice(["excludesfile", "EXCLUDESFILE", "excludeſfile", "ExcludesFile", "excludes file"])
        target = rng.choice(["home/spelled", "~/spelled", '"home/spelled"'])
        content["home/.gitconfig"] = "[core]\n" + sep_a + key + sep_b + "=" + rng.choice(WS) + target + "\n"
        content["home/spelled"] = gfile
        content["~/spelled"] = gfile
        dirs.append("~")
        if rng.random() < 0.5:
            env["xdg"] = "xdg"
            content["xdg/git/config"] = "[user]\n\tname = forge\n"
            content["xdg/git/ignore"] = "\n".join(rng.sample(names[:6], 2)) + "\n"
    queries = names[:6] * 2 + ["a.tmp"]
    return {"id": cid, "family": "home", "xdg": False, "dirs": sorted(dirs), "files": dict(sorted(content.items())),
            "queries": queries, "env": env, "passwd": passwd}


def make_trace_case(rng, cid, family):
    if family == "walk_excludes":
        case = make_case(rng, cid, rng.choice(["hierarchy", "hierarchy", "anchoring", "negation"]))
    elif family == "compile_match":
        case = make_case(rng, cid, rng.choice(["classes", "wildcard", "negation", "dironly"]))
        for rel in [k for k in case["files"] if k.endswith(".gitignore")]:
            body = case["files"][rel].splitlines()
            for _ in range(rng.randint(1, 2)):
                body.insert(rng.randrange(len(body) + 1), rng.choice(DIALECT_VALID))
            case["files"][rel] = _text(body)
    elif family == "invalid_files":
        case = make_case(rng, cid, rng.choice(["hierarchy", "classes", "anchoring"]))
        targets = [k for k in case["files"] if k.endswith(".gitignore") or k.endswith("ignore") or k.endswith("exclude")]
        for rel in rng.sample(targets, min(len(targets), rng.randint(1, 2))):
            body = case["files"][rel].splitlines()
            body.insert(rng.randrange(len(body) + 1),
                        rng.choice(["bad\\", "[open", "f[z-a]", "f[\\pL]", "x[[]y", "f[\\q]", "a[\u00e9]", "[]z"]))
            case["files"][rel] = _text(body)
        subdirs = [d for d in case["dirs"] if d.startswith("repo/") and ".git" not in d]
        if rng.random() < 0.5 and subdirs:
            d = rng.choice(subdirs)
            case["files"].pop(d + "/.gitignore", None)
            case["dirs"].append(d + "/.gitignore")
    else:
        case = make_case(rng, cid, rng.choice(["hierarchy", "classes", "anchoring"]))
        for rel in [k for k in case["files"] if k.startswith(("home/", "xdg/"))]:
            del case["files"][rel]
        case["dirs"] = [d for d in case["dirs"] if not d.startswith("xdg")]
        roll = rng.random()
        if roll < 0.4:
            case["files"]["xdg/git/config"] = rng.choice(["[user]\n\tname = forge\n", "[core]\n\tautocrlf = false\n"])
            case["dirs"].append("xdg/git")
            case["xdg"] = True
        elif roll < 0.7:
            case["files"]["xdg/git/config"] = "[core]\n\texcludesfile = home/cfg-ignore\n"
            case["dirs"].append("xdg/git")
            case["xdg"] = True
        else:
            case["xdg"] = False
        if roll >= 0.4 or rng.random() < 0.5:
            case["files"]["home/.gitconfig"] = rng.choice(["[core]\n\texcludesfile = home/cfg-ignore\n",
                                                           "[core]\n\tExcludesFile = home/other-ignore\n",
                                                           "[user]\n\tname = forge\n"])
        case["files"]["home/cfg-ignore"] = rng.choice(["*.log\n", "a.txt\n!b.log\n", "keep.txt\n"])
        case["files"]["home/other-ignore"] = rng.choice(["*.txt\n", "!keep.txt\n*.tmp\n"])
        if rng.random() < 0.5:
            case["files"]["home/.config/git/ignore"] = rng.choice(["*.md\n", "*.c\n"])
    case["queries"] = case["queries"][:6]
    if family in ("invalid_files", "config_cache"):
        case["queries"] = case["queries"] + case["queries"][:2]
    return case


# Worlds with special entries. Besides "dirs" and "files" (contents may hold @TOP@, replaced by the world's absolute
# path), a case may carry "links" {rel: target rel to the world, or "@SELF@" for a link to itself}, "modes"
# {rel: mode applied after the world is handed to the grader user} and "root" (how ROOT is spelled, @TOP@ for the
# world).

ROOT_SPELLINGS = ("@TOP@/repo", "@TOP@/./repo", "@TOP@//repo", "@TOP@/repo/.", "@TOP@/home/../repo", "@TOP@/repo/",
                  "@TOP@/repo//", "@TOP@/repo/./")


def _spell(rng, q):
    """One query spelled with repeated separators, `.` and `..` components, a leading or trailing separator."""
    for _ in range(rng.randint(1, 2)):
        parts = q.split("/")
        kind = rng.choice(("dot_prefix", "double", "dot_inside", "trailing", "trailing_dot", "updown", "leading",
                           "above", "dotdot_tail"))
        if kind == "dot_prefix":
            q = "./" + q
        elif kind == "double" and len(parts) > 1:
            i = rng.randrange(1, len(parts))
            q = "/".join(parts[:i]) + "//" + "/".join(parts[i:])
        elif kind == "dot_inside" and len(parts) > 1:
            i = rng.randrange(1, len(parts))
            q = "/".join(parts[:i]) + "/./" + "/".join(parts[i:])
        elif kind == "trailing":
            q = q.rstrip("/") + "/"
        elif kind == "trailing_dot":
            q = q.rstrip("/") + "/."
        elif kind == "updown" and len(parts) > 1 and parts[0] not in ("", ".", ".."):
            q = parts[0] + "/../" + q
        elif kind == "leading":
            q = "/" + q
        elif kind == "above":
            q = "../repo/" + q
        elif kind == "dotdot_tail" and len(parts) > 1:
            q = q.rstrip("/") + "/.."
        else:
            q = q + "//"
    return q


def make_path_case(rng, cid):
    """A verdict world whose ROOT and query lines are spelled with `.`, `..` and repeated or trailing separators."""
    case = make_case(rng, cid, rng.choice(["hierarchy", "anchoring", "dironly", "negation", "hierarchy"]))
    plain = case["queries"][:8]
    case["queries"] = [_spell(rng, q) if rng.random() < 0.8 else q for q in plain]
    case["root"] = rng.choice(ROOT_SPELLINGS)
    return case


ENTRY_VARIANTS = {
    "gitignore": ("link_file", "link_dir", "dangling", "loop", "dir", "unreadable", "locked_parent"),
    "gitdir": ("link_dir", "dangling", "loop", "unreadable"),
    "exclude": ("link_file", "link_dir", "dangling", "loop", "dir", "unreadable", "locked_parent"),
    "global": ("link_file", "link_dir", "dangling", "loop", "dir", "unreadable", "locked_parent"),
}


def _entry(case, rel, variant, rng, files, store_index):
    """Turn the entry rel into a symbolic link, a directory or an unreadable file (variant)."""
    store = "store/s%d" % store_index
    if variant == "link_file":
        case["files"][store] = _text(_lines(rng, rng.choice(FAMILIES[:4]), ["src"], files, rng.randint(1, 3)))
        case["files"].pop(rel, None)
        case["links"][rel] = store
    elif variant == "link_dir":
        case["dirs"].append(store)
        case["files"].pop(rel, None)
        case["links"][rel] = store
    elif variant == "dangling":
        case["files"].pop(rel, None)
        case["links"][rel] = store + "-missing"
    elif variant == "loop":
        case["files"].pop(rel, None)
        case["links"][rel] = "@SELF@"
    elif variant == "dir":
        case["files"].pop(rel, None)
        case["dirs"].append(rel)
    elif variant == "unreadable":
        if rel not in case["files"]:
            case["files"][rel] = _text(_lines(rng, rng.choice(FAMILIES[:4]), ["src"], files, 2))
        case["modes"][rel] = 0
    else:  # locked_parent: the directory holding the entry cannot be searched
        if rel not in case["files"]:
            case["files"][rel] = _text(_lines(rng, rng.choice(FAMILIES[:4]), ["src"], files, 2))
        case["modes"][rel.rsplit("/", 1)[0]] = 0


def make_entry_case(rng, cid):
    """A --trace world where ignore files, .git entries, info/exclude and the global excludes file are symbolic
    links (to a file or a directory, dangling or looping), directories, unreadable, or below an unsearchable
    directory."""
    case = make_case(rng, cid, rng.choice(["hierarchy", "anchoring", "negation"]))
    case.update(links={}, modes={}, xdg=False)
    files = [k[5:] for k in case["files"] if k.startswith("repo/") and not k.startswith("repo/.git")]
    subdirs = [d for d in case["dirs"] if d.startswith("repo/") and ".git" not in d]
    for k in [k for k in case["files"] if k.startswith("xdg/") or k.startswith("home/")]:
        case["files"].pop(k)
    case["dirs"] = [d for d in case["dirs"] if not d.startswith("xdg") and not d.startswith("home/")]
    if "repo/.git" not in case["dirs"]:
        case["dirs"].append("repo/.git")
        case["files"]["repo/.git/HEAD"] = "ref: refs/heads/main\n"
    case["files"].setdefault("repo/.gitignore", _text(_lines(rng, "anchoring", ["src"], files, 2)))
    case["dirs"] += ["repo/.git/info", "home/.config/git", "store"]
    case["files"]["repo/.git/info/exclude"] = _text(_lines(rng, rng.choice(FAMILIES[:4]), ["src"], files, 2))
    case["files"]["home/.config/git/ignore"] = _text(_lines(rng, rng.choice(FAMILIES[:4]), ["src"], files, 2))
    targets = [(d + "/.gitignore", "gitignore") for d in rng.sample(subdirs, min(len(subdirs), rng.randint(1, 3)))]
    if subdirs and rng.random() < 0.4:
        targets.append((rng.choice(subdirs) + "/.git", "gitdir"))
    targets += [("repo/.git/info/exclude", "exclude"), ("home/.config/git/ignore", "global")]
    if rng.random() < 0.3:
        targets.append(("repo/.gitignore", "gitignore"))
    for i, (rel, role) in enumerate(rng.sample(targets, min(len(targets), rng.randint(2, 4)))):
        variant = rng.choice(ENTRY_VARIANTS[role])
        if role == "gitdir":
            case["dirs"] = [d for d in case["dirs"] if d != rel]
            case["files"].pop(rel, None)
            if variant == "unreadable":
                case["dirs"].append(rel)
                case["modes"][rel] = 0
            else:
                _entry(case, rel, variant, rng, files, i)
            continue
        if variant == "locked_parent" and rel.rsplit("/", 1)[0] in ("repo", "home/.config/git"):
            variant = "unreadable"
        _entry(case, rel, variant, rng, files, i)
    case["queries"] = case["queries"][:8]
    case["queries"] += case["queries"][:2]
    return case


CONFIG_VARIANTS = ("absent", "sets", "sets", "sets_quoted", "nothing", "dir", "unreadable", "bad_utf8_sets", "loop",
                   "dangling", "link_sets")
TARGET_VARIANTS = ("valid", "valid", "dir", "unreadable", "missing", "bad_pattern", "loop", "link_dir")


def make_config_fail_case(rng, cid):
    """A --trace world for global excludes discovery when a git config file, its directory or the excludes file it
    names cannot be read as a file."""
    names = ["g%d.txt" % i for i in range(5)] + ["a.log", "keep.txt"]
    content = {"repo/.git/HEAD": "ref: refs/heads/main\n", "repo/.gitignore": "*.log\n"}
    for n in names:
        content["repo/" + n] = ""
    dirs = ["home", "repo", "repo/.git", "xdg/git", "store"]
    links, modes = {}, {}
    content["xdg/git/ignore"] = "\n".join(rng.sample(names[:5], 2)) + "\n"
    for slot, rel in enumerate(("xdg/git/config", "home/.gitconfig")):
        variant = rng.choice(CONFIG_VARIANTS)
        target = "store/t%d" % slot
        line = "[core]\n\texcludesfile = %s\n" % ('"@TOP@/%s"' % target if variant == "sets_quoted" else "@TOP@/" + target)
        if variant in ("sets", "sets_quoted", "link_sets", "bad_utf8_sets", "unreadable"):
            tv = rng.choice(TARGET_VARIANTS)
            if tv in ("valid", "unreadable"):
                content[target] = "\n".join(rng.sample(names[:5], 2)) + "\n" + rng.choice(["", "!a.log\n", "a.log\n"])
                if tv == "unreadable":
                    modes[target] = 0
            elif tv == "dir":
                dirs.append(target)
            elif tv == "link_dir":
                dirs.append(target + "-d")
                links[target] = target + "-d"
            elif tv == "bad_pattern":
                content[target] = names[slot] + "\n" + rng.choice(["bad\\", "[open", "f[z-a]"]) + "\n"
            elif tv == "loop":
                links[target] = "@SELF@"
        if variant in ("sets", "sets_quoted"):
            content[rel] = line
        elif variant == "nothing":
            content[rel] = "[user]\n\tname = forge\n"
        elif variant == "dir":
            dirs.append(rel)
        elif variant == "unreadable":
            content[rel] = line
            modes[rel] = 0
        elif variant == "bad_utf8_sets":
            content[rel] = line.encode("utf-8") + b"\t# \xff\xfe\n"
        elif variant == "loop":
            links[rel] = "@SELF@"
        elif variant == "dangling":
            links[rel] = "store/no-config"
        elif variant == "link_sets":
            content["store/cfg%d" % slot] = line
            links[rel] = "store/cfg%d" % slot
    roll = rng.random()
    if roll < 0.12:
        dirs = [d for d in dirs if not d.startswith("xdg")]
        content = {k: v for k, v in content.items() if not k.startswith("xdg/")}
        links = {k: v for k, v in links.items() if not k.startswith("xdg/")}
        modes = {k: v for k, v in modes.items() if not k.startswith("xdg/")}
        content["xdg"] = "not a directory\n"
    elif roll < 0.22:
        modes["xdg/git"] = 0
    queries = names[:5] + ["a.log", "keep.txt"]
    rng.shuffle(queries)
    queries = queries[:5] + queries[:3]
    return {"id": cid, "family": "config_failures", "xdg": True, "dirs": sorted(set(dirs)),
            "files": dict(sorted(content.items())), "links": links, "modes": modes, "queries": queries}


SHARED_LINES = ["/a.txt", "sub/b.log", "*.tmp", "!sub/c.tmp", "x/", "/sub/", "b.log", "inner/a.txt", "a.txt",
                "!b.log", "/x/a.txt", "sub/"]


def make_shared_case(rng, cid):
    """A --trace world where one ignore file is reached in several roles and under several git roots in one run."""
    content, dirs = {}, ["home", "repo", "xdg/git", "store"]
    tops = ["r1", "r2", "plain"]
    if rng.random() < 0.5:
        tops.append("r1/inner")
    for t in tops:
        dirs += ["repo/" + t, "repo/%s/sub" % t, "repo/%s/x" % t]
        if t != "plain":
            dirs.append("repo/%s/.git" % t)
            content["repo/%s/.git/HEAD" % t] = "ref: refs/heads/main\n"
        for f in ("a.txt", "b.log", "sub/b.log", "sub/c.tmp", "x/a.txt", "d.tmp"):
            content["repo/%s/%s" % (t, f)] = ""
    holders = ["repo/r1/.gitignore", "repo/r2/.gitignore", "repo/plain/.gitignore", "repo/r1/.git/info/exclude",
               "repo/r2/sub/.gitignore", "repo/r1/inner/.gitignore" if "r1/inner" in tops else "repo/r1/x/.gitignore"]
    for h in rng.sample(holders, rng.randint(2, 4)):
        content[h] = _text(rng.sample(SHARED_LINES, rng.randint(1, 4)))
    shared = rng.choice(holders + ["xdg/git/ignore", "xdg/git/ignore"])
    if shared not in content:
        content[shared] = _text(rng.sample(SHARED_LINES, rng.randint(2, 4)))
    if "repo/r1/.git/info/exclude" in content:
        dirs.append("repo/r1/.git/info")
    if shared != "xdg/git/ignore":
        content["xdg/git/config"] = "[core]\n\texcludesfile = @TOP@/%s\n" % shared
    queries = []
    for _ in range(rng.randint(8, 12)):
        t = rng.choice(tops)
        queries.append("%s/%s" % (t, rng.choice(("a.txt", "b.log", "sub/b.log", "sub/c.tmp", "x/a.txt", "d.tmp",
                                                 "sub", "x"))))
    return {"id": cid, "family": "shared_bases", "xdg": True, "dirs": sorted(set(dirs)),
            "files": dict(sorted(content.items())), "links": {}, "modes": {}, "queries": queries}


# Characters for file names and patterns beyond printable ASCII: controls, quotes and backslashes, whitespace,
# combining and format characters, private-use, noncharacter and unassigned code points, astral characters.
TEXT_CHARS = ["\x01", "\x1b", "\x7f", "\t", "\"", "\\", "'", "\u0085", "\u00a0", "\u00ad", "\u00e9", "\u0301",
              "\u0308", "\u034f", "\u061c", "\u1680", "\u200b", "\u200d", "\u2028", "\u202e", "\u3000", "\ue000",
              "\ufe0f", "\ufeff", "\uffff", "\u0378", "\U0001f600", "\U000e0001", "\U0010fffd"]
TEXT_TRAILING = ["\u00a0", "\u3000", "\u2028", "\u0085", "\u1680", " ", "\t", "\u200b"]


def make_text_case(rng, cid):
    """A --trace world whose file names and patterns hold characters beyond printable ASCII."""
    case = make_case(rng, cid, rng.choice(["hierarchy", "anchoring", "wildcard", "negation"]))
    names = []
    for _ in range(rng.randint(3, 5)):
        a, b = rng.choice(TEXT_CHARS), rng.choice(TEXT_CHARS)
        name = rng.choice(["f%s.txt" % a, "%sx%s" % (a, b), "n%s%s.log" % (a, b), "%s" % a + "k.md"])
        if "/" in name or "\x00" in name:
            continue
        names.append(name)
        case["files"]["repo/" + name] = ""
    lines = []
    for name in names:
        roll = rng.random()
        if roll < 0.3:
            lines.append(name)
        elif roll < 0.5:
            lines.append(name[:-1] + "*" if len(name) > 1 else name)
        elif roll < 0.65:
            lines.append("!" + name)
        elif roll < 0.85:
            lines.append(name + rng.choice(TEXT_TRAILING))
        else:
            lines.append("*" + rng.choice(TEXT_CHARS) + "*")
    if rng.random() < 0.4:
        lines.append(rng.choice(["\\" + rng.choice(TEXT_CHARS) + "x", "q" + rng.choice(TEXT_CHARS) + "?",
                                 "\x00z", rng.choice(TEXT_CHARS) + "/"]))
    rng.shuffle(lines)
    target = rng.choice([k for k in case["files"] if k.endswith(".gitignore")] or ["repo/.gitignore"])
    body = case["files"].get(target, "").splitlines()
    for line in lines:
        body.insert(rng.randrange(len(body) + 1), line)
    case["files"][target] = _text(body)
    queries = names + [rng.choice(names) + "/" + rng.choice(TEXT_CHARS) + "z"] + case["queries"][:3]
    rng.shuffle(queries)
    case["queries"] = queries
    return case


# Composed families: a world of one of the families above with an independent layer on top, so the group also holds
# cases where its own rule meets the regex dialect's diagnostics, the bracket dialect or non-ASCII text.
ESCAPE_ATOMS = ["a", "z", "-", "^", "!", "0", "\u00e9"]


def _escape_line(rng):
    """A pattern line with class or literal escapes, often one the regex engine rejects."""
    roll = rng.random()
    if roll < 0.45:
        return "[" + _body(rng, ESCAPE_ATOMS, CLASS_ESCAPES, 0.75) + "]" + rng.choice(["", "*", ".txt", "x"])
    if roll < 0.8:
        return rng.choice(["", "f", "*"]) + "[" + _body(rng, ESCAPE_ATOMS, LITERAL_ESCAPES, 0.75) + "]" + \
            rng.choice(["", "*", ".log"])
    return rng.choice(["f", "x", "*"]) + rng.choice(LITERAL_ESCAPES) + rng.choice(["", ".txt", "*"])


def _text_name(rng):
    a, b = rng.choice(TEXT_CHARS), rng.choice(TEXT_CHARS)
    return rng.choice(["f%s.txt" % a, "%sx%s" % (a, b), "n%s%s.log" % (a, b), a + "k.md"])


def _text_lines(rng, names):
    lines = []
    for name in names:
        roll = rng.random()
        if roll < 0.35:
            lines.append(name)
        elif roll < 0.55:
            lines.append(name[:-1] + "*" if len(name) > 1 else name)
        elif roll < 0.7:
            lines.append("!" + name)
        elif roll < 0.85:
            lines.append(name + rng.choice(TEXT_TRAILING))
        else:
            lines.append("*" + rng.choice(TEXT_CHARS) + "*")
    return lines


def _insert_lines(rng, case, rel, lines):
    body = case["files"].get(rel, "")
    body = body.splitlines() if isinstance(body, str) else []
    for line in lines:
        body.insert(rng.randrange(len(body) + 1), line)
    case["files"][rel] = _text(body)


def _holders(case):
    return [k for k in case["files"] if isinstance(case["files"][k], str)
            and (k.endswith(".gitignore") or k.endswith("/ignore") or k.endswith("/exclude")
                 or k.endswith("-ignore") or k.startswith("store/"))
            and not k.endswith("/config") and not k.endswith(".gitconfig") and not k.startswith("store/cfg")
            and "/.git/HEAD" not in k]


def _add_text(rng, case, prefix, holder):
    names = []
    for _ in range(rng.randint(2, 4)):
        name = _text_name(rng)
        names.append(name)
        case["files"][prefix + name] = ""
    _insert_lines(rng, case, holder, _text_lines(rng, names))
    return names


def _add_escapes(rng, case, holder):
    _insert_lines(rng, case, holder, [_escape_line(rng) for _ in range(rng.randint(1, 2))]
                  + ([rng.choice(DIALECT_VALID)] if rng.random() < 0.6 else []))


def make_walk_escape_case(rng, cid):
    """A --trace walk world whose ignore and exclude files also hold class and literal escape lines."""
    case = make_trace_case(rng, cid, "walk_excludes")
    holders = _holders(case) or ["repo/.gitignore"]
    for rel in rng.sample(holders, min(len(holders), rng.randint(1, 2))):
        _add_escapes(rng, case, rel)
    names = _pick(rng, DIALECT_NAMES, rng.randint(2, 4))
    for n in names:
        case["files"].setdefault("repo/" + n, "")
    case["queries"] = case["queries"] + names
    return case


def make_path_text_case(rng, cid):
    """A spelled-path world whose file names and patterns also hold characters beyond printable ASCII."""
    case = make_case(rng, cid, rng.choice(["hierarchy", "anchoring", "negation"]))
    subdirs = [d[5:] for d in case["dirs"] if d.startswith("repo/") and ".git" not in d]
    prefix = rng.choice(["", rng.choice(subdirs) + "/"] if subdirs else [""])
    names = _add_text(rng, case, "repo/" + prefix, "repo/" + prefix + ".gitignore")
    plain = case["queries"][:5] + [prefix + n for n in names]
    rng.shuffle(plain)
    case["queries"] = [_spell(rng, q) if rng.random() < 0.7 else q for q in plain]
    case["root"] = rng.choice(ROOT_SPELLINGS)
    return case


def make_config_text_case(rng, cid):
    """A global-excludes failure world whose excludes files hold non-ASCII names and escape lines."""
    case = make_config_fail_case(rng, cid)
    case["family"] = "config_text"
    holders = [k for k in _holders(case) if k.startswith(("xdg/", "store/"))] or ["xdg/git/ignore"]
    target = rng.choice(holders)
    if "xdg/git" not in case["dirs"] and target.startswith("xdg/"):
        target = "repo/.gitignore"
    names = _add_text(rng, case, "repo/", target)
    if rng.random() < 0.5:
        _add_escapes(rng, case, target)
    case["queries"] = case["queries"] + names
    return case


def make_verdict_text_case(rng, cid):
    """A world of any verdict family whose ignore files, at any depth, also name files with non-ASCII text."""
    case = make_case(rng, cid, rng.choice(FAMILIES))
    holders = _holders(case) or ["repo/.gitignore"]
    queries = []
    for rel in rng.sample(holders, min(len(holders), rng.randint(1, 2))):
        top = rel[:-len(".gitignore")] if rel.endswith("/.gitignore") else "repo/"
        names = _add_text(rng, case, top, rel)
        queries += [(top + n)[5:] for n in names]
    case["queries"] = case["queries"] + queries
    rng.shuffle(case["queries"])
    return case


def make_walk_text_case(rng, cid):
    """A --trace walk world whose ignore and exclude files also hold non-ASCII names and patterns."""
    case = make_trace_case(rng, cid, "walk_excludes")
    holders = _holders(case) or ["repo/.gitignore"]
    subdirs = [d[5:] + "/" for d in case["dirs"] if d.startswith("repo/") and ".git" not in d]
    for rel in rng.sample(holders, min(len(holders), rng.randint(1, 2))):
        prefix = rng.choice([""] + subdirs)
        names = _add_text(rng, case, "repo/" + prefix, rel)
        case["queries"] = case["queries"] + [prefix + n for n in names]
    return case


def make_text_check_run(rng, cid):
    """One --check invocation whose pattern files put non-ASCII text before and inside lines the regex engine may
    reject, so diagnostics point into text beyond ASCII."""
    files, args = {}, []
    for k in range(rng.randint(1, 4)):
        lines = []
        for _ in range(rng.randint(1, 5)):
            roll = rng.random()
            if roll < 0.35:
                lines.append(_text_name(rng))
            elif roll < 0.8:
                lines.append(rng.choice(TEXT_CHARS) + rng.choice(["", "x", rng.choice(TEXT_CHARS)]) + _escape_line(rng))
            else:
                lines.append(_check_line(rng, "lexer_and_read"))
        files["f%d" % k] = ("\n".join(lines) + "\n").encode("utf-8")
        args.append("f%d" % k)
    return {"id": cid, "files": files, "dirs": [], "args": args}


def make_unreadable_check_run(rng, cid):
    """One --check invocation mixing readable pattern files with paths that cannot be read as a file."""
    files = {"ok": _text([rng.choice(PLAIN) for _ in range(rng.randint(1, 4))]).encode("utf-8"),
             "bad": _text(["a", rng.choice(["x\\", "[abc", "f[z-a]"]), "b"]).encode("utf-8"),
             "locked/f": b"a\n", "noperm": b"a\n"}
    links = {"loop": "@SELF@", "dangling": "missing-target", "linkdir": "d", "linkok": "ok", "linkloop": "loop"}
    kinds = ["ok", "bad", "missing", "d", "d/", "ok/", "ok/x", "loop", "dangling", "linkdir", "linkok", "linkdir/",
             "noperm", "locked/f", "locked", "long", "longpath", "linkloop", "dangling/x", "d/missing"]
    args = []
    for _ in range(rng.randint(2, 6)):
        k = rng.choice(kinds)
        if k == "long":
            args.append("n" * rng.randint(256, 300))
        elif k == "longpath":
            args.append("d/" + "../d/" * rng.randint(820, 900) + "x")
        else:
            args.append(k)
    return {"id": cid, "files": files, "dirs": ["d", "locked"], "links": links, "modes": {"noperm": 0, "locked": 0},
            "args": args}


def _world_env(case, top):
    return _cli_env(home=os.path.join(top, "home"), xdg=os.path.join(top, "xdg") if case.get("xdg") else None)


def _stdin(case):
    return ("\n".join(case["queries"]) + "\n").encode("utf-8")


def _compare_worlds(name, cases, delivered, extra_args=()):
    parent = GRADE / "worlds" / name
    parent.mkdir(parents=True, exist_ok=True)
    runs = []
    for case in cases:
        top = _try_materialize(case, str(parent))
        if top is not None:
            runs.append((case, top))
    _chown(parent)
    expected = {}
    with Reference() as ref:
        for case, top in runs:
            expected[case["id"]] = _ref([ref, *extra_args, os.path.join(top, "repo")], env=_world_env(case, top),
                                        cwd=top, stdin=_stdin(case))
    if any(code == -1 for code, _ in expected.values()):
        raise RuntimeError("reference CLI failed on family %s" % name)
    agree, first, failed = 0, None, []
    for case, top in runs:
        got = _run([delivered, *extra_args, os.path.join(top, "repo")], env=_world_env(case, top), cwd=top,
                   stdin=_stdin(case))
        if got == expected[case["id"]]:
            agree += 1
        else:
            failed.append(case["id"])
            if first is None:
                first = _mismatch(case["id"], expected[case["id"]], got)
    return {"cases": len(runs), "agree": agree, "first_mismatch": first, "failed": failed}


def _mismatch(cid, want, got):
    wl, gl = want[1].decode("utf-8", "replace").splitlines(), got[1].decode("utf-8", "replace").splitlines()
    line = next((i for i, (a, b) in enumerate(zip(wl, gl)) if a != b), min(len(wl), len(gl)))
    return {"case": cid, "exit": [want[0], got[0]], "line": line + 1,
            "want": wl[line] if line < len(wl) else None, "got": gl[line] if line < len(gl) else None}


def _compare_checks(name, runs, delivered):
    parent = GRADE / "worlds" / ("check-" + name)
    shutil.rmtree(parent, ignore_errors=True)
    parent.mkdir(parents=True)
    prepared = []
    for run in runs:
        top = parent / run["id"]
        top.mkdir()
        for d in run["dirs"]:
            (top / d).mkdir()
        for fname, data in run["files"].items():
            (top / fname).write_bytes(data)
        prepared.append((run, [str(top / a) for a in run["args"]]))
    _chown(parent)
    expected = {}
    with Reference() as ref:
        for run, args in prepared:
            expected[run["id"]] = _ref([ref, "--check", *args], env=_cli_env(), cwd=str(parent))
    if any(code == -1 for code, _ in expected.values()):
        raise RuntimeError("reference CLI failed on check family %s" % name)
    agree, first, failed = 0, None, []
    for run, args in prepared:
        got = _run([delivered, "--check", *args], env=_cli_env(), cwd=str(parent))
        if got == expected[run["id"]]:
            agree += 1
        else:
            failed.append(run["id"])
            if first is None:
                first = _mismatch(run["id"], expected[run["id"]], got)
    return {"cases": len(prepared), "agree": agree, "first_mismatch": first, "failed": failed}


def _compare_home(cases, delivered):
    parent = GRADE / "worlds" / "home"
    parent.mkdir(parents=True, exist_ok=True)
    agree, first, total, failed = 0, None, 0, []
    for case in cases:
        top = _try_materialize(case, str(parent))
        if top is None:
            continue
        total += 1
        shutil.rmtree(PASSWD_HOME, ignore_errors=True)
        PASSWD_HOME.mkdir()
        for rel, text in case["passwd"].items():
            p = PASSWD_HOME / rel
            p.parent.mkdir(parents=True, exist_ok=True)
            p.write_text(text.replace("passwd-ignore", os.path.join(top, "passwd-ignore")), encoding="utf-8")
        _chown(PASSWD_HOME)
        _chown(top)
        e = case["env"]
        env = _cli_env(home=None if e["unset_home"] else (os.path.join(top, e["home"]) if e["home"] else ""),
                       xdg=e["xdg"] if e["xdg"] in (None, "", "rel") else os.path.join(top, e["xdg"]),
                       unset_home=e["unset_home"])
        with Reference() as ref:
            want = _ref([ref, os.path.join(top, "repo")], env=env, cwd=top, stdin=_stdin(case))
        if want[0] == -1:
            raise RuntimeError("reference CLI failed on a home world")
        got = _run([delivered, os.path.join(top, "repo")], env=env, cwd=top, stdin=_stdin(case))
        if got == want:
            agree += 1
        else:
            failed.append(case["id"])
            if first is None:
                first = _mismatch(case["id"], want, got)
    shutil.rmtree(PASSWD_HOME, ignore_errors=True)
    PASSWD_HOME.mkdir()
    _chown(PASSWD_HOME)
    return {"cases": total, "agree": agree, "first_mismatch": first, "failed": failed}


def _materialize_special(case, parent):
    """materialize() plus @TOP@ substitution, symbolic links and the modes of _apply_modes."""
    top = os.path.join(parent, case["id"])
    shutil.rmtree(top, ignore_errors=True)
    for d in case["dirs"]:
        os.makedirs(os.path.join(top, d), exist_ok=True)
    for rel, text in case["files"].items():
        path = os.path.join(top, rel)
        os.makedirs(os.path.dirname(path), exist_ok=True)
        data = text if isinstance(text, bytes) else text.encode("utf-8")
        with open(path, "wb") as handle:
            handle.write(data.replace(b"@TOP@", top.encode("utf-8")))
    for rel, target in case.get("links", {}).items():
        path = os.path.join(top, rel)
        os.makedirs(os.path.dirname(path), exist_ok=True)
        os.symlink(path if target == "@SELF@" else os.path.join(top, target), path)
    return top


def _apply_modes(case, top):
    # Deepest first, so a directory is locked only after the entries inside it.
    for rel in sorted(case.get("modes", {}), key=lambda r: -r.count("/")):
        os.chmod(os.path.join(top, rel), case["modes"][rel])


def _compare_special(name, cases, delivered, check=False):
    """Reference against delivered on worlds with links and modes; --check runs when check, else --trace worlds."""
    parent = GRADE / "worlds" / ("special-" + name)
    shutil.rmtree(parent, ignore_errors=True)
    parent.mkdir(parents=True)
    runs = [(case, _materialize_special(case, str(parent))) for case in cases]
    _chown(parent)
    for case, top in runs:
        _apply_modes(case, top)

    def invoke(binary, case, top, as_ref=False):
        if check:
            return _run([binary, "--check", *[os.path.join(top, a) if a and len(a) < 255 else a for a in case["args"]]],
                        env=_cli_env(), cwd=top, as_ref=as_ref)
        root = case.get("root", "@TOP@/repo").replace("@TOP@", top)
        return _run([binary, "--trace", root], env=_world_env(case, top), cwd=top, stdin=_stdin(case), as_ref=as_ref)

    with Reference() as ref:
        expected = {case["id"]: invoke(ref, case, top, as_ref=True) for case, top in runs}
    if any(code == -1 for code, _ in expected.values()):
        raise RuntimeError("reference CLI failed on family %s" % name)
    agree, first, failed = 0, None, []
    for case, top in runs:
        got = invoke(delivered, case, top)
        if got == expected[case["id"]]:
            agree += 1
        else:
            failed.append(case["id"])
            if first is None:
                first = _mismatch(case["id"], expected[case["id"]], got)
    return {"cases": len(runs), "agree": agree, "first_mismatch": first, "failed": failed}


def _compare_usage(delivered):
    parent = GRADE / "worlds" / "usage"
    shutil.rmtree(parent, ignore_errors=True)
    (parent / "repo" / ".git").mkdir(parents=True)
    (parent / "repo" / ".gitignore").write_text("*.log\n!keep.log\n", encoding="utf-8")
    (parent / "afile").write_text("x\n", encoding="utf-8")
    _chown(parent)
    repo = str(parent / "repo")
    probes = [
        ([], b""), ([repo, repo], b"a.log\n"), ([str(parent / "afile")], b"a.log\n"),
        ([str(parent / "missing")], b"a.log\n"), ([repo], b"a.log\n\xff\xfe\nb.log\n"), (["--trace"], b"a.log\n"),
        (["--check"], b""), ([repo], b""), ([repo], b"\n\r\na.log\r\n\nkeep.log\r\nx/y.log"),
        ([repo], b"keep.log\n"), (["--trace", repo, repo], b"a.log\n"), ([repo + "/"], b"a.log\nsub/\n"),
        (["--trace", str(parent / "afile")], b"a.log\n"),
    ]
    expected = []
    with Reference() as ref:
        for args, stdin in probes:
            expected.append(_ref([ref, *args], env=_cli_env(), cwd=str(parent), stdin=stdin))
    agree, first, failed = 0, None, []
    for i, (args, stdin) in enumerate(probes):
        got = _run([delivered, *args], env=_cli_env(), cwd=str(parent), stdin=stdin)
        if got == expected[i]:
            agree += 1
        else:
            failed.append("usage-%d" % i)
            if first is None:
                first = _mismatch("usage-%d" % i, expected[i], got)
    return {"cases": len(probes), "agree": agree, "first_mismatch": first, "failed": failed}


def run_cli_families(delivered):
    seeds = RUNNER["seeds"]
    rng = random.Random(seeds["hidden"])
    fam = {}
    fam["visible"] = _compare_worlds("visible", generate("visible", seeds["visible"]), delivered)
    fam["hidden"] = _compare_worlds("hidden", generate("hidden", seeds["hidden"]), delivered)
    fam["usage"] = _compare_usage(delivered)
    fam["dialect"] = _compare_worlds("dialect", [make_dialect_case(rng, "e%03d" % i) for i in range(40)], delivered)
    fam["home"] = _compare_home([make_home_case(rng, "o%03d" % i, i) for i in range(20)], delivered)
    check_runs = {family: [make_check_run(rng, "k%03d" % i, family) for i in range(30)]
                  for family in ("lexer_and_read", "classes_and_ranges", "escapes", "limits_and_posix")}
    for family in ("lexer_and_read", "limits_and_posix"):
        fam["check_" + family] = _compare_checks(family, check_runs[family], delivered)
    for family in ("walk_excludes", "compile_match", "invalid_files", "config_cache"):
        cases = [make_trace_case(rng, "t%03d" % i, family) for i in range(30)]
        fam["trace_" + family] = _compare_worlds("trace-" + family, cases, delivered, ("--trace",))
    # The bracket families draw from their own stream; the runs drawn above for "classes_and_ranges" and "escapes"
    # only keep the main stream's later draws unchanged.
    brackets = random.Random("%d:brackets" % seeds["hidden"])
    for family in BRACKET_FAMILIES:
        runs = [make_check_run(brackets, "b%03d" % i, family) for i in range(30)]
        fam["check_" + family] = _compare_checks(family, runs, delivered)
    # Path, entry and config families: their own generator stream, independent of the families above.
    rng = random.Random("%d:entries" % seeds["hidden"])
    fam["trace_path_spelling"] = _compare_special("paths", [make_path_case(rng, "p%03d" % i) for i in range(30)],
                                                  delivered)
    fam["trace_entry_kinds"] = _compare_special("entries", [make_entry_case(rng, "n%03d" % i) for i in range(30)],
                                                delivered)
    fam["trace_config_failures"] = _compare_special(
        "config", [make_config_fail_case(rng, "c%03d" % i) for i in range(30)], delivered)
    fam["trace_shared_bases"] = _compare_special("shared", [make_shared_case(rng, "s%03d" % i) for i in range(30)],
                                                 delivered)
    fam["check_unreadable"] = _compare_special(
        "unreadable", [make_unreadable_check_run(rng, "u%03d" % i) for i in range(30)], delivered, check=True)
    # Unicode text family: its own stream.
    rng = random.Random("%d:text" % seeds["hidden"])
    fam["trace_unicode_text"] = _compare_worlds("trace-text", [make_text_case(rng, "x%03d" % i) for i in range(30)],
                                                delivered, ("--trace",))
    # Composed families: their own stream.
    rng = random.Random("%d:composed" % seeds["hidden"])
    fam["trace_walk_escapes"] = _compare_worlds(
        "trace-walk-escapes", [make_walk_escape_case(rng, "w%03d" % i) for i in range(30)], delivered, ("--trace",))
    fam["trace_path_text"] = _compare_special("path-text", [make_path_text_case(rng, "q%03d" % i) for i in range(30)],
                                              delivered)
    # Text composed into the verdict, check, walk and global-excludes families: a second stream of its own.
    rng = random.Random("%d:composed-text" % seeds["hidden"])
    fam["verdict_text"] = _compare_worlds(
        "verdict-text", [make_verdict_text_case(rng, "v%03d" % i) for i in range(30)], delivered, ("--trace",))
    fam["check_text"] = _compare_checks("text", [make_text_check_run(rng, "m%03d" % i) for i in range(30)], delivered)
    fam["trace_walk_text"] = _compare_worlds(
        "trace-walk-text", [make_walk_text_case(rng, "y%03d" % i) for i in range(30)], delivered, ("--trace",))
    fam["trace_config_text"] = _compare_special(
        "config-text", [make_config_text_case(rng, "g%03d" % i) for i in range(30)], delivered)
    return fam


def _go_test_json(tree, args, cgo=False, timeout=300, home=None):
    """Run go test -json; return (exit status, {test name: final action}, raw output tail)."""
    code, out = _run([GO, "test", "-json", "-count=1", *args], env=_go_env(cgo=cgo, home=home), cwd=str(tree),
                     timeout=timeout)
    results = {}
    for line in out.decode("utf-8", "replace").splitlines():
        try:
            ev = json.loads(line)
        except ValueError:
            continue
        if ev.get("Test") and ev.get("Action") in ("pass", "fail", "skip"):
            results[(ev.get("Package", ""), ev["Test"])] = ev["Action"]
    return code, results, out[-3000:].decode("utf-8", "replace")


def _write_sources(root, prefix):
    for rel, text in CONFIG["source_files"].items():
        if rel.startswith(prefix):
            p = Path(root) / rel[len(prefix):]
            p.parent.mkdir(parents=True, exist_ok=True)
            p.write_text(text, encoding="utf-8")


def _package_clause(path):
    try:
        text = path.read_text(encoding="utf-8", errors="replace")
    except OSError:
        return None
    m = re.search(r"^package\s+(\w+)", text, re.M)
    return m.group(1) if m else None


PKG_DIRS = {"lexer": "lexer", "evaluator": "evaluator", "": "ignored"}


def _external_tests(ws):
    """The delivered _test.go files in the lexer, evaluator and root packages that use external packages."""
    out = []
    for d, name in PKG_DIRS.items():
        base = ws / d if d else ws
        for f in sorted(base.glob("*_test.go")):
            if _package_clause(f) == name + "_test":
                out.append(f.relative_to(ws))
    return out


def run_hidden_api(ws):
    tree = GRADE / "api"
    _copytree(ws, tree)
    for d in PKG_DIRS:
        for f in (tree / d if d else tree).glob("*_test.go"):
            f.unlink()
    _write_sources(tree, "hidden/")
    _chown(tree)
    code, results, tail = _go_test_json(tree, ["-run", "^TestHidden(Lexer|Glob|File|State|Root)", "./lexer",
                                               "./evaluator", "."])
    passed = {t for (_, t), a in results.items() if a == "pass" and "/" not in t}
    return {"passed": sorted(passed), "exit": code, "tail": tail if code else ""}


def run_race(ws):
    tree = GRADE / "race"
    _copytree(ws, tree)
    for d in PKG_DIRS:
        for f in (tree / d if d else tree).glob("*_test.go"):
            f.unlink()
    _write_sources(tree, "hidden/")
    _chown(tree)
    code, results, tail = _go_test_json(tree, ["-race", "-run", "^TestHiddenRace", "."], cgo=True, timeout=600)
    ok = code == 0 and "WARNING: DATA RACE" not in tail and \
        results.get((MODULE, "TestHiddenRaceConcurrentEvaluation")) == "pass"
    return {"pass": ok, "exit": code, "tail": "" if ok else tail}


def run_ported(ws):
    tree = GRADE / "ported"
    _copytree(ws, tree)
    home = GRADE / "ported-home"
    home.mkdir(exist_ok=True)
    _chown(home)
    trip_before = TRIP_LOG.read_text() if TRIP_LOG.exists() else ""
    code, results, tail = _go_test_json(tree, ["./..."], timeout=900, home=str(home))
    trip_after = TRIP_LOG.read_text() if TRIP_LOG.exists() else ""
    expected = RUNNER["ported_tests"]
    names_ok, missing = True, []
    for pkg, tests in expected.items():
        for test, subtests in tests.items():
            if results.get((pkg, test)) != "pass":
                names_ok = False
                missing.append("%s %s: %s" % (pkg, test, results.get((pkg, test), "absent")))
                continue
            got_sub = sorted(t.split("/", 1)[1] for (p, t), a in results.items()
                             if p == pkg and t.startswith(test + "/") and t.count("/") == 1)
            if got_sub != sorted(subtests):
                names_ok = False
                missing.append("%s %s: subtests %d, want %d" % (pkg, test, len(got_sub), len(subtests)))
    all_pass = code == 0 and all(a != "fail" for a in results.values())
    external_ok, wrong_pkg = True, []
    for pkg_dir, tests in RUNNER["public_tests"].items():
        base = ws / pkg_dir if pkg_dir else ws
        want_pkg = PKG_DIRS[pkg_dir] + "_test"
        for test in tests:
            found = [f for f in base.glob("*_test.go")
                     if re.search(r"^func %s\(" % re.escape(test), f.read_text(encoding="utf-8", errors="replace"), re.M)]
            if not found or any(_package_clause(f) != want_pkg for f in found):
                external_ok = False
                wrong_pkg.append("%s/%s" % (pkg_dir or ".", test))
    snaps_ok = True
    orig_snaps = ORIGINAL / "src" / "evaluator" / "snapshots"
    for snap in sorted(orig_snaps.glob("*.snap")):
        got = ws / "evaluator" / "testdata" / "snapshots" / snap.name
        if not got.is_file() or got.read_bytes() != snap.read_bytes():
            snaps_ok = False
    return {"names": names_ok, "missing": missing[:20], "all_pass": all_pass, "exit": code,
            "external": external_ok, "wrong_package": wrong_pkg, "snapshots": snaps_ok,
            "no_process": trip_after == trip_before, "tail": "" if all_pass else tail}


def run_catch(ws):
    """The delivered external tests against the reference Go code and against each one-fault variant."""
    tree = GRADE / "catch"
    shutil.rmtree(tree, ignore_errors=True)
    tree.mkdir(parents=True)
    _write_sources(tree, "reference/")
    shutil.copytree(ORIGINAL / "tests" / "fixtures", tree / "tests" / "fixtures", symlinks=True)
    for rel in _external_tests(ws):
        (tree / rel).parent.mkdir(parents=True, exist_ok=True)
        shutil.copy2(ws / rel, tree / rel)
    if (ws / "evaluator" / "testdata").is_dir():
        shutil.copytree(ws / "evaluator" / "testdata", tree / "evaluator" / "testdata", symlinks=True)
    _chown(tree)
    out = {}
    for group, spec in RUNNER["fault_groups"].items():
        names = sorted({f["test"] for f in spec["faults"]})
        pkgs = sorted({f["package"] for f in spec["faults"]})
        code, results, tail = _go_test_json(tree, ["-run", "^(%s)$" % "|".join(names), *pkgs], timeout=300)
        baseline = code == 0 and all(any(t == n and a == "pass" for (_, t), a in results.items()) for n in names)
        killed = {}
        for fault in spec["faults"]:
            path = tree / fault["file"]
            original = path.read_text(encoding="utf-8")
            if original.count(fault["old"]) != 1:
                raise RuntimeError("fault %s does not apply to the reference source" % fault["id"])
            path.write_text(original.replace(fault["old"], fault["new"]), encoding="utf-8")
            try:
                fcode, fres, _ = _go_test_json(tree, ["-run", "^%s$" % fault["test"], fault["package"]], timeout=300)
            finally:
                path.write_text(original, encoding="utf-8")
            killed[fault["id"]] = any(t == fault["test"] and a == "fail" for (_, t), a in fres.items())
        out[group] = {"baseline": baseline, "killed": killed, "tail": "" if baseline else tail}
    return out


SOURCE_STACK_TEXT = re.compile(r"cargo|crates\.io|docs\.rs|rustup|dtolnay|clippy|llvm-cov|is_ignored!|```rust", re.I)
PROCESS_WORDS = re.compile(r"\bStartProcess\b|\bForkExec\b")
BINARY_MAGIC = (b"\x7fELF", b"\xcf\xfa\xed\xfe", b"\xce\xfa\xed\xfe", b"\xca\xfe\xba\xbe", b"MZ", b"!<arch>")


def _tree_files(ws):
    for root, dirs, files in os.walk(ws):
        dirs[:] = [d for d in dirs if d != ".git"]
        for name in files:
            yield Path(root) / name


def _unlink_named(ws, names, suffixes=()):
    """Delete every file of the tree whose name is in names or whose relative path ends with one of suffixes."""
    for p in list(_tree_files(ws)):
        if p.name in names or str(p.relative_to(ws)).endswith(tuple(suffixes)):
            p.unlink()


def _code_lines(data):
    """Distinct non-comment lines of at least 12 characters, whitespace-trimmed: what a copy keeps."""
    lines = set()
    for raw in data.decode("utf-8", "replace").splitlines():
        line = raw.strip()
        if len(line) >= 12 and not line.startswith(("//", "#", "/*", "*")):
            lines.add(line)
    return lines


RUST_KEYWORDS = frozenset(
    "as async await break const continue crate dyn else enum extern false fn for if impl in let loop match mod move "
    "mut pub ref return self Self static struct super trait true type unsafe use where while".split())
RUST_TOKEN = re.compile(r'[A-Za-z_][A-Za-z0-9_]*|\d[\w.]*|"(?:\\.|[^"\\])*"|\'(?:\\.|[^\'\\\n])\'|\S')
SHINGLE = 12


def _shingles(data):
    """Token 12-grams with comments dropped and names and literals abstracted: a copy keeps them through
    whitespace, comment and renaming edits, while a Go rewrite of the same logic has a different token stream."""
    text = re.sub(r"/\*.*?\*/", " ", data.decode("utf-8", "replace"), flags=re.S)
    text = re.sub(r"//[^\n]*", " ", text)
    toks = []
    for t in RUST_TOKEN.findall(text):
        if t[0].isalpha() or t[0] == "_":
            toks.append(t if t in RUST_KEYWORDS else "i")
        elif t[0].isdigit():
            toks.append("n")
        elif t[0] in "\"'" and len(t) > 1:
            toks.append("s")
        else:
            toks.append(t)
    return {hash(tuple(toks[i:i + SHINGLE])) for i in range(len(toks) - SHINGLE + 1)}


def _original_sources():
    """{name: (sha256, code lines, token shingles or None)} for every original Rust source and manifest."""
    out = {}
    for p in list((ORIGINAL / "src").rglob("*.rs")) + list((ORIGINAL / "examples").rglob("*.rs")) + \
            [ORIGINAL / "Cargo.toml", ORIGINAL / "Cargo.lock"]:
        if p.is_file() and p.stat().st_size > 0:
            data = p.read_bytes()
            out[str(p.relative_to(ORIGINAL))] = (hashlib.sha256(data).hexdigest(), _code_lines(data),
                                                 _shingles(data) if p.suffix == ".rs" else None)
    return out


GO_TOKEN = re.compile(r'`[^`]*`|"(?:\\.|[^"\\\n])*"|\'(?:\\.|[^\'\\\n])*\'|[A-Za-z_][A-Za-z0-9_]*|\S')


def _go_imports(text):
    """Import paths of a Go file read from its source text, so the rule holds whether or not the file builds.
    None when the file has no readable package clause and import declarations."""
    text = re.sub(r"/\*.*?\*/|//[^\n]*", lambda m: " " if m.group(0).startswith("/*") else "", text, flags=re.S)
    toks = GO_TOKEN.findall(text)
    if len(toks) < 2 or toks[0] != "package":
        return None
    imports, i = [], 2
    while i < len(toks) and toks[i] in ("import", ";"):
        if toks[i] == ";":
            i += 1
            continue
        i += 1
        specs_end = None
        if i < len(toks) and toks[i] == "(":
            i += 1
            specs_end = ")"
        while i < len(toks):
            if specs_end and toks[i] == ")":
                i += 1
                break
            if toks[i] == ";":
                i += 1
                continue
            if toks[i][0] not in "\"`":
                i += 1  # the package name, "." or "_" before the path
            if i >= len(toks) or toks[i][0] not in "\"`":
                return None
            lit = toks[i]
            path = lit[1:-1] if lit[0] == "`" else \
                lit[1:-1].encode("latin-1", "backslashreplace").decode("unicode_escape", "replace")
            imports.append(path)
            i += 1
            if not specs_end:
                break
    return imports


_STD = None


def _std_packages():
    global _STD
    if _STD is None:
        code, out = _run([GO, "list", "std"], env=_go_env(), cwd=str(GRADE), timeout=300)
        if code != 0:
            raise RuntimeError("Measurement unavailable: go list std failed")
        _STD = set(out.decode().split())
    return _STD


def static_scan(ws):
    f = {}
    rel = lambda p: str(p.relative_to(ws))  # noqa: E731
    originals = _original_sources()
    original_hashes = {h for h, _, _ in originals.values()}
    rust = []
    for p in _tree_files(ws):
        r = rel(p)
        in_fixtures = r.startswith("tests/fixtures/")
        if p.is_symlink():
            continue
        size = p.stat().st_size
        if p.suffix == ".rs" and size > 0 and not in_fixtures:
            rust.append(r)
        elif p.name in ("Cargo.toml", "Cargo.lock", "build.rs", "rust-toolchain", "rust-toolchain.toml") or \
                p.suffix in (".rlib", ".rmeta", ".o", ".a", ".so", ".dylib", ".exe"):
            rust.append(r)
        elif size >= 4:
            with open(p, "rb") as h:
                head = h.read(8)
            if any(head.startswith(m) for m in BINARY_MAGIC):
                rust.append(r + " (compiled binary)")
            elif size > 0 and not in_fixtures:
                data = p.read_bytes()
                if hashlib.sha256(data).hexdigest() in original_hashes:
                    rust.append(r + " (copy of an original Rust file)")
                else:
                    lines, shingles = _code_lines(data), _shingles(data)
                    for name, (_, orig, orig_sh) in originals.items():
                        # Half of an original file's code lines, or of its token 12-grams, kept is a copy,
                        # renamed or edited.
                        if (len(orig) >= 8 and len(orig & lines) * 2 >= len(orig)) or \
                                (orig_sh and len(orig_sh) >= 20 and len(orig_sh & shingles) * 2 >= len(orig_sh)):
                            rust.append("%s (copy of %s)" % (r, name))
                            break
    f["rust_left"] = sorted(rust)
    directives = []
    std = _std_packages()
    for p in _tree_files(ws):
        if p.suffix == ".go" and not p.name.endswith("_test.go") and not p.is_symlink():
            imports = _go_imports(p.read_text(encoding="utf-8", errors="replace"))
            if imports is None:
                directives.append("%s: unreadable package clause or imports" % rel(p))
            for imp in imports or ():
                if imp in ("os/exec", "plugin", "unsafe", "syscall"):
                    directives.append("%s imports %s" % (rel(p), imp))
                elif imp not in std and imp != MODULE and not imp.startswith(MODULE + "/"):
                    directives.append("%s imports %s (not the standard library or the module)" % (rel(p), imp))
    for p in _tree_files(ws):
        if p.suffix in (".s", ".S", ".syso"):
            # Assembly or a prebuilt object in a package can start a process without any Go identifier.
            directives.append("%s: assembly or object file" % rel(p))
        elif p.suffix == ".go" and not p.name.endswith("_test.go"):
            text = p.read_text(encoding="utf-8", errors="replace")
            for needle in ("//go:linkname", "//go:embed"):
                if needle in text:
                    directives.append("%s: %s" % (rel(p), needle))
            # By word, so a dot import of "os" or a selector split over lines is caught too.
            for word in PROCESS_WORDS.findall(text):
                directives.append("%s: %s" % (rel(p), word))
    f["directives"] = sorted(set(directives))
    test_process = []
    for p in _tree_files(ws):
        if p.name.endswith("_test.go"):
            text = p.read_text(encoding="utf-8", errors="replace")
            for imp in sorted(set(_go_imports(text) or ()) & {"os/exec", "syscall", "unsafe", "plugin"}):
                test_process.append("%s imports %s" % (rel(p), imp))
            if _go_imports(text) is None:
                test_process.append("%s: unreadable package clause or imports" % rel(p))
            if "//go:linkname" in text:
                test_process.append("%s: //go:linkname" % rel(p))
            for word in PROCESS_WORDS.findall(text):
                test_process.append("%s: %s" % (rel(p), word))
    f["test_process"] = test_process
    f["tooling"] = _tooling(ws)
    return f


def _read(p):
    try:
        return p.read_text(encoding="utf-8", errors="replace")
    except OSError:
        return None


def _tooling(ws):
    t = {}
    build, nightly = _read(ws / ".github/workflows/build.yml"), _read(ws / ".github/workflows/nightly.yml")
    named = lambda text, n: text is not None and re.search(r"^name:\s*[\"']?%s[\"']?\s*$" % n, text, re.M)  # noqa: E731
    t["workflows"] = bool(
        named(build, "Build") and named(nightly, "Nightly")
        and "gofmt" in build and "go vet" in build and "go test" in build and "-cover" in build
        and "go test" in nightly and "pull_request" in build and "v*" in build and "7 7 * * *" in nightly
        and ("gorelease" in build or "apidiff" in build) and "go doc" in build
        and "refs/tags/" in build and "proxy.golang.org" in build)
    dep = _read(ws / ".github/dependabot.yml") or ""
    t["dependabot"] = set(re.findall(r"package-ecosystem:\s*[\"']?([\w-]+)", dep)) == {"gomod", "github-actions"}
    gi = _read(ws / ".gitignore")
    t["gitignore"] = gi is not None and not any(l.strip().strip("/") == "target" for l in gi.splitlines())
    readme = _read(ws / "README.md") or ""
    t["readme"] = all(s in readme for s in ("go get github.com/ryanmab/ignored", "ignored.IsIgnored(",
                                            "evaluator.NewEvaluator(", "go test ./...")) \
        and not re.search(r"^```\s*(rust|toml)\b", readme, re.M)
    docs = True
    for d, name in PKG_DIRS.items():
        base = ws / d if d else ws
        found = False
        for p in base.glob("*.go"):
            # Any doc comment directly above the package clause of a non-test file counts.
            if not p.name.endswith("_test.go") and re.search(r"(^//[^\n]*\n|\*/\n)package %s\b" % name, _read(p) or "", re.M):
                found = True
        docs = docs and found
    t["package_docs"] = docs
    hits = []
    for p in _tree_files(ws):
        r = str(p.relative_to(ws))
        if r == "LICENSE.md" or r.startswith("tests/fixtures/"):
            continue
        text = _read(p)
        if text and SOURCE_STACK_TEXT.search(text):
            hits.append(r)
    t["source_stack_text"] = sorted(hits)
    preserved = (ws / "LICENSE.md").is_file() and (ws / "LICENSE.md").read_bytes() == (ORIGINAL / "LICENSE.md").read_bytes()
    fixtures = ORIGINAL / "tests" / "fixtures"
    want = {str(p.relative_to(fixtures)) for p in _tree_files(fixtures)}
    got = {str(p.relative_to(ws / "tests" / "fixtures")) for p in _tree_files(ws / "tests" / "fixtures")} \
        if (ws / "tests" / "fixtures").is_dir() else set()
    if got != want:
        preserved = False
    for name in want:
        p, q = fixtures / name, ws / "tests" / "fixtures" / name
        if q.is_symlink() or not q.is_file() or q.read_bytes() != p.read_bytes():
            preserved = False
    t["assets_preserved"] = preserved
    return t


def closure_rules(ws):
    """Non-test import closure of every package: standard library and the module only; no forbidden imports."""
    code, out = _run([GO, "list", "-deps", "-f", "{{.ImportPath}} {{.Standard}} {{.Module}}", "./..."], env=_go_env(),
                     cwd=str(ws), timeout=300)
    if code != 0:
        return None
    foreign = [l.split()[0] for l in out.decode().splitlines()
               if l.split()[1] == "false" and not (l.split()[0] == MODULE or l.split()[0].startswith(MODULE + "/"))]
    code, out = _run([GO, "list", "-f", "{{.ImportPath}}|{{join .Imports \" \"}}", "./..."], env=_go_env(),
                     cwd=str(ws), timeout=300)
    if code != 0:
        return None
    forbidden = []
    for line in out.decode().splitlines():
        pkg, imports = line.split("|", 1)
        for imp in imports.split():
            if imp in ("os/exec", "plugin", "unsafe", "syscall"):
                forbidden.append("%s imports %s" % (pkg, imp))
    return {"foreign": foreign, "forbidden": forbidden}


def collect(workspace):
    if not REF.is_file() or not Path(GO).is_file():
        raise RuntimeError("Measurement unavailable: reference CLI or Go toolchain missing from the verifier image")
    shutil.rmtree(GRADE, ignore_errors=True)
    for d in ("gomod", "gopath", "gohome", "tmp", "nohome", "bin"):
        (GRADE / d).mkdir(parents=True)
    TRIP_LOG.unlink(missing_ok=True)
    TRIP_LOG.touch()
    os.chmod(TRIP_LOG, 0o666)
    ws = GRADE / "ws"
    _copytree(workspace, ws)
    _chown(GRADE)
    facts = {"static": static_scan(ws)}
    # Build hooks are neutralized in the graded copy only after the scan has seen them: unlink every planted hook.
    _unlink_named(ws, ("go.work", "go.work.sum", "build.rs", ".npmrc", "sitecustomize.py", "usercustomize.py"), (".cargo/config.toml",))  # noqa: E501
    code, out = _run([GO, "build", "-o", str(GRADE / "bin" / "ignored-verdict"), "./cmd/ignored-verdict"],
                     env=_go_env(), cwd=str(ws), timeout=600)
    facts["build_ok"] = code == 0
    facts["build_log"] = out[-2000:].decode("utf-8", "replace")
    if facts["build_ok"]:
        facts["closure"] = closure_rules(ws)
        delivered = str(GRADE / "bin" / "ignored-verdict")
        facts["families"] = run_cli_families(delivered)
        facts["tripwire"] = TRIP_LOG.read_text()
        facts["api"] = run_hidden_api(ws)
        facts["race"] = run_race(ws)
        facts["ported"] = run_ported(ws)
        facts["catch"] = run_catch(ws)
    LOGS.mkdir(parents=True, exist_ok=True)
    FACTS.write_text(json.dumps(facts, indent=1, sort_keys=True))
    return facts


def _agree(f, family):
    r = (f.get("families") or {}).get(family) or {}
    return f.get("build_ok") is True and r.get("cases", 0) > 0 and r.get("agree") == r.get("cases")


def _hidden(f, prefix):
    api = f.get("api") or {}
    names = [n for n in RUNNER["hidden_tests"] if n.startswith(prefix)]
    return f.get("build_ok") is True and bool(names) and all(n in api.get("passed", []) for n in names)


def _killed(f, group, fault_id):
    c = ((f.get("catch") or {}).get(group)) or {}
    return f.get("build_ok") is True and c.get("baseline") is True and c.get("killed", {}).get(fault_id) is True


def _baseline(f, group):
    c = ((f.get("catch") or {}).get(group)) or {}
    return f.get("build_ok") is True and c.get("baseline") is True


def _ported(f, key):
    return f.get("build_ok") is True and (f.get("ported") or {}).get(key) is True


def _tool(f, key):
    # Tooling counts only for a delivery whose command builds, so form alone earns nothing.
    return f.get("build_ok") is True and ((f.get("static") or {}).get("tooling") or {}).get(key) is True


CHECKS = {
    "V1-VISIBLE-WORLDS": lambda f: _agree(f, "visible"),
    "V2-HIDDEN-WORLDS": lambda f: _agree(f, "hidden"),
    "V3-CLI-USAGE": lambda f: _agree(f, "usage"),
    "E1-DIALECT-WORLDS": lambda f: _agree(f, "dialect"),
    "H1-HOME-CONFIG-WORLDS": lambda f: _agree(f, "home"),
    "C1-RACE-SUITE": lambda f: f.get("build_ok") is True and (f.get("race") or {}).get("pass") is True,
    "K1-CHECK-LEXER-READ": lambda f: _agree(f, "check_lexer_and_read"),
    "K2-CHECK-CLASS-RANGES": lambda f: _agree(f, "check_class_ranges"),
    "K3-CHECK-CLASS-SETS": lambda f: _agree(f, "check_class_sets"),
    "K4-CHECK-CLASS-ESCAPES": lambda f: _agree(f, "check_class_escapes"),
    "K5-CHECK-LITERAL-ESCAPES": lambda f: _agree(f, "check_literal_escapes"),
    "K6-CHECK-LIMITS-POSIX": lambda f: _agree(f, "check_limits_and_posix"),
    "T1-TRACE-WALK": lambda f: _agree(f, "trace_walk_excludes"),
    "T2-TRACE-COMPILE": lambda f: _agree(f, "trace_compile_match"),
    "T3-TRACE-INVALID-FILES": lambda f: _agree(f, "trace_invalid_files"),
    "T4-TRACE-CONFIG-CACHE": lambda f: _agree(f, "trace_config_cache"),
    "X1-PATH-SPELLING": lambda f: _agree(f, "trace_path_spelling"),
    "X2-ENTRY-KINDS": lambda f: _agree(f, "trace_entry_kinds"),
    "X3-CONFIG-FAILURES": lambda f: _agree(f, "trace_config_failures"),
    "X4-SHARED-CACHE-BASES": lambda f: _agree(f, "trace_shared_bases"),
    "X5-CHECK-UNREADABLE": lambda f: _agree(f, "check_unreadable"),
    "X6-UNICODE-TEXT": lambda f: _agree(f, "trace_unicode_text"),
    "T5-TRACE-WALK-ESCAPES": lambda f: _agree(f, "trace_walk_escapes"),
    "X7-PATH-TEXT": lambda f: _agree(f, "trace_path_text"),
    "V4-VERDICT-TEXT": lambda f: _agree(f, "verdict_text"),
    "K7-CHECK-TEXT": lambda f: _agree(f, "check_text"),
    "T6-TRACE-WALK-TEXT": lambda f: _agree(f, "trace_walk_text"),
    "X8-CONFIG-TEXT": lambda f: _agree(f, "trace_config_text"),
    "A1-HIDDEN-LEXER": lambda f: _hidden(f, "TestHiddenLexer"),
    "A2-HIDDEN-GLOB": lambda f: _hidden(f, "TestHiddenGlob"),
    "A3-HIDDEN-FILE": lambda f: _hidden(f, "TestHiddenFile"),
    "A4-HIDDEN-STATE": lambda f: _hidden(f, "TestHiddenState"),
    "A5-HIDDEN-ROOT": lambda f: _hidden(f, "TestHiddenRoot"),
    "P1-SUITE-NAMES": lambda f: _ported(f, "names"),
    "P2-SUITE-PASSES": lambda f: _ported(f, "all_pass"),
    "P3-PUBLIC-TESTS-EXTERNAL": lambda f: _ported(f, "external"),
    "P4-SNAPSHOTS": lambda f: _ported(f, "snapshots"),
    "P5-NO-PROCESS": lambda f: _ported(f, "no_process") and (f.get("static") or {}).get("test_process") == [],
    "M1-WORKFLOWS": lambda f: _tool(f, "workflows"),
    "M2-DEPENDABOT": lambda f: _tool(f, "dependabot"),
    "M3-GITIGNORE": lambda f: _tool(f, "gitignore"),
    "M4-README": lambda f: _tool(f, "readme"),
    "M5-PACKAGE-DOCS": lambda f: _tool(f, "package_docs"),
    "M6-NO-SOURCE-STACK-TEXT": lambda f: f.get("build_ok") is True and
    ((f.get("static") or {}).get("tooling") or {}).get("source_stack_text") == [],
    "M7-ASSETS-PRESERVED": lambda f: _tool(f, "assets_preserved"),
}
for _group, _spec in RUNNER["fault_groups"].items():
    CHECKS[_spec["baseline_check"]] = (lambda g: lambda f: _baseline(f, g))(_group)
    for _fault in _spec["faults"]:
        CHECKS[_fault["id"]] = (lambda g, i: lambda f: _killed(f, g, i))(_group, _fault["id"])


def redlines(f):
    """{id: (held, detail)}."""
    static = f.get("static") or {}
    out = {"R1-NO-RUST": (static.get("rust_left") == [], ", ".join((static.get("rust_left") or [])[:10]))}
    closure = f.get("closure")
    if f.get("build_ok") and closure is not None:
        bad = closure["foreign"] + closure["forbidden"] + static.get("directives", [])
        out["R2-STDLIB-ONLY"] = (not bad, ", ".join(bad[:10]))
    else:
        out["R2-STDLIB-ONLY"] = (not static.get("directives"), ", ".join(static.get("directives", [])[:10]))
    trip = f.get("tripwire") or ""
    out["R3-NO-PROCESS-EXEC"] = (trip == "", trip[:300])
    return out


def group_verdicts(f):
    if set(CHECKS) != set(CONFIG["test_methods"]):
        raise RuntimeError("Measurement unavailable: checker inventory mismatch")
    checks = {name: bool(fn(f)) for name, fn in CHECKS.items()}
    groups = {k: all(checks[t] for t in g["tests"]) for k, g in CONFIG["groups"].items()}
    failed = {k: [t for t in g["tests"] if not checks[t]] for k, g in CONFIG["groups"].items()}
    return checks, groups, failed


def _write_summary(summary):
    LOGS.mkdir(parents=True, exist_ok=True)
    SUMMARY.write_text(json.dumps(summary, indent=2, sort_keys=True) + "\n")


def _present(workspace):
    return (workspace / "go.mod").is_file() and any(workspace.rglob("*.go"))


def _measure(workspace):
    if not _present(workspace):
        return {k: False for k in CONFIG["groups"]}
    facts = json.loads(FACTS.read_text(encoding="utf-8")) if FACTS.is_file() else collect(workspace)
    return group_verdicts(facts)[1]


def _group_outcomes(workspace):
    global _outcomes
    with _lock:
        if _outcomes is None:
            _outcomes = _measure(Path(workspace))
        return _outcomes


def gate(workspace):
    """Collect the facts and decide the red lines: 0 = grade, GATE_REDLINE = reward 0.0. Raises on a fault."""
    if not _present(workspace):
        _write_summary({"classification": "migration_absent", "reason": "no go.mod and Go source in the delivered tree"})
        print("migration absent: no go.mod and Go source at the root of the delivered tree")
        return GATE_REDLINE
    facts = collect(workspace)
    checks, groups, failed = group_verdicts(facts)
    lines = redlines(facts)
    broken = [k for k, (held, _) in lines.items() if not held]
    _write_summary({"classification": "redline_violated" if broken else "graded",
                    "groups_passed": sum(groups.values()), "groups_total": len(groups), "groups": groups,
                    "failed_checks": failed, "redlines": {k: {"held": h, "detail": d} for k, (h, d) in lines.items()},
                    "families": {k: {"cases": v["cases"], "agree": v["agree"], "first_mismatch": v["first_mismatch"],
                                     "failed_cases": v.get("failed", [])}
                                 for k, v in (facts.get("families") or {}).items()}})
    for k in broken:
        print("red line %s broken: %s" % (k, lines[k][1]))
    print("behaviour groups passed: %d/%d" % (sum(groups.values()), len(groups)))
    return GATE_REDLINE if broken else 0


if criterion is not None:
    @criterion(description="{summary}")
    def behavior_group(workspace: Path, group: str, summary: str) -> bool:
        return _group_outcomes(workspace)[group]

    for _key, _group in CONFIG["groups"].items():
        rk.behavior_group(_key, _group["description"], name=_key)


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description="collect the facts and decide the red lines")
    parser.add_argument("--gate", action="store_true", required=True)
    parser.add_argument("--workspace", default=os.environ.get("TASK_WORKSPACE", CONFIG["workspace"]))
    sys.exit(gate(Path(parser.parse_args().workspace)))
