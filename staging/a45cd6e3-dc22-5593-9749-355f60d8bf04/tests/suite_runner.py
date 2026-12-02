"""Language-dispatching runner for the preserved suite.

The verifier environment denies network egress, so every runtime, cache and
local repository the suite needs is warmed into the verifier image at build
time. The preserved suite is written in the source stack's language, which is
not always Python, so this runner dispatches on the suite's suffix instead of
importing every suite through the Python import machinery.

Invoked as: suite_runner.py <suite path> <workspace root> <target build tool>
"""

from __future__ import annotations

import importlib.util
import pathlib
import subprocess
import sys
import traceback


def run_python(path: pathlib.Path) -> int:
    spec = importlib.util.spec_from_file_location("preserved_suite", path)
    if spec is None or spec.loader is None:
        print(f"suite-unloadable: {path}")
        return 1
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    names = sorted(n for n in dir(module) if n.startswith("test_") and callable(getattr(module, n)))
    if not names:
        print("suite-empty")
        return 1
    failures = []
    for name in names:
        try:
            getattr(module, name)()
        except Exception:
            failures.append(f"{name}\n{traceback.format_exc()}")
    if failures:
        print(f"{len(failures)} of {len(names)} failed")
        for entry in failures:
            print(entry)
        return 1
    print(f"{len(names)} passed")
    return 0


def run_external(argv: list[str], workspace: pathlib.Path) -> int:
    printable = " ".join(argv)
    try:
        proc = subprocess.run(argv, capture_output=True, text=True, cwd=str(workspace))
    except FileNotFoundError:
        print(f"suite-runtime-missing: {argv[0]}")
        return 1
    body = (proc.stdout + proc.stderr).strip()
    if body:
        print(body)
    if proc.returncode != 0:
        print(f"suite-failed: {printable} exited {proc.returncode}")
        return 1
    print(f"suite-green: {printable}")
    return 0


def run_node(path: pathlib.Path, workspace: pathlib.Path) -> int:
    return run_external(["node", str(path)], workspace)


def run_sh(path: pathlib.Path, workspace: pathlib.Path) -> int:
    # Every batch-0002 slot ships a POSIX-shell preserved suite that drives the
    # tool only through the migrated entrypoint. Without this branch .sh fell
    # through to suite-language-unsupported and failed C6 batch-wide.
    return run_external(["sh", str(path)], workspace)


def run_go(path: pathlib.Path, workspace: pathlib.Path) -> int:
    try:
        relative = path.parent.relative_to(workspace).as_posix()
    except ValueError:
        print(f"suite-outside-workspace: {path}")
        return 1
    package = "./" if relative == "." else f"./{relative}/"
    # A vendored module tree resolves offline only in vendor mode, and the go
    # verifier image sets GOFLAGS=-mod=mod to serve its warmed module cache.
    # Left inherited, that flag makes go ignore vendor/ and reach for the
    # network the verifier denies.
    mode = "-mod=vendor" if (workspace / "vendor" / "modules.txt").exists() else "-mod=mod"
    return run_external(["go", "test", "-count=1", mode, package], workspace)


def run_jvm(path: pathlib.Path, workspace: pathlib.Path, build_tool: str) -> int:
    if build_tool == "gradle":
        return run_external(["gradle", "--offline", "--no-daemon", "--console=plain", "test"], workspace)
    if build_tool in ("mvn", "maven"):
        return run_external(["mvn", "-o", "-B", "-q", "test"], workspace)
    print(f"suite-tool-unsupported: {build_tool}")
    return 1


def main() -> int:
    path = pathlib.Path(sys.argv[1])
    workspace = pathlib.Path(sys.argv[2]) if len(sys.argv) > 2 else path.parent
    build_tool = sys.argv[3] if len(sys.argv) > 3 else ""
    suffix = path.suffix
    if suffix == ".py":
        return run_python(path)
    if suffix in (".js", ".cjs", ".mjs"):
        return run_node(path, workspace)
    if suffix == ".go":
        return run_go(path, workspace)
    if suffix == ".java":
        return run_jvm(path, workspace, build_tool)
    if suffix == ".sh":
        return run_sh(path, workspace)
    print(f"suite-language-unsupported: {suffix}")
    return 1


if __name__ == "__main__":
    raise SystemExit(main())
