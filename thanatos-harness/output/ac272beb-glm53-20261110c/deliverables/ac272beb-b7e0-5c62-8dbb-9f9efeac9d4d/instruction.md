# Migrate UKSFTA-Tools from Python to Rust

## Goal

`/workspace` is `UKSFTA/UKSFTA-Tools` at `dfe6541674042c91ffb40a5ea513167a27d57218`: the UKSF Taskforce Alpha DevOps
toolbox for Arma 3 mod projects, 59 Python 3 scripts in `tools/` (about 6,000 lines) with their tests in
`tools/tests/`, `setup.py`, and the shell scripts and GitHub workflows that call them. Port the whole toolbox to one
Rust binary, `uksft-tools`, in which every tool keeps its command line and behaves exactly like its original script.

## Project and interfaces

- One Cargo package at the repository root whose binary target is named `uksft-tools`. It builds offline with
  `cargo build --release --offline` on the installed Rust 1.99 toolchain, with a `Cargo.lock` that pins every
  dependency to a version the offline cache holds. Nothing can be downloaded; that cache holds `regex` 1.13.1,
  `fancy-regex` 0.12.0, `miniz_oxide` 0.8.9, `serde` 1.0.229, `serde_json` 1.0.151,
  `clap` 4.6.6, `walkdir` 2.5.0, `thiserror` 2.0.20 and `dirs` 6.0.0 with their dependencies. Using them is optional.
- `uksft-tools <tool> <arguments>` does what `python3 tools/<tool>.py <arguments>` did, where `<tool>` is the script's
  file name without `.py` (`manage_mods`, `release`, `stringtable_validator`, ...). Usage, help and error texts name
  the program as the script did (`manage_mods.py`).
- The scripts found the repository's data files (`VERSION`, `templates/`, `remote/`, `tools/workshop_tags.txt`, ...)
  from their own location, the repository root. The binary takes that folder from the environment variable
  `UKSFTA_TOOLS_ROOT`; what it does when the variable is unset is yours to choose.
- The grader runs each case in a fresh folder `/tmp/cases/<case>` holding `toolbox/` (the `UKSFTA_TOOLS_ROOT`, with
  `VERSION`, `health_history.json`, `release.vdf`, `remote/`, `templates/`, `tools/README.md`,
  `tools/workshop_tags.txt`, `unit_assets.json`, `unit_manifest.json` and `workshop_description.txt` as at the base
  commit, and nothing else), `work/` (the working directory unless the case names another), `home/` (`HOME`) and
  the case's own files, folders and git repositories. The run gets the case's arguments, standard input (or none)
  and environment on top of `PATH=/usr/bin:/bin`, `LANG=C.UTF-8`, `TZ=UTC` and `http_proxy` and `https_proxy` (in
  both letter cases) set to the closed port `http://127.0.0.1:9`, as uid 1000, with no network and a limit of 20
  seconds. It compares the exit status, standard output, standard error and every file or folder the run added,
  changed or deleted anywhere in the case folder (content, kind, link target and executable bits), byte for byte.
- The expected results are the original scripts run the same way: `python3 toolbox/tools/<tool>.py` with the base
  commit's `tools/*.py` copied beside the data files, on Python 3.12 from the same image as the `python3` in your
  environment, with git 2.39 on `PATH`. In that recording every directory listing (`os.scandir`, `os.listdir`) is
  taken in ascending byte order of the names, while the order in which `os.walk`, `pathlib` and `glob` visit the
  entries is otherwise Python's own; the optional packages `rich`, `requests` and `PIL` are not installed, so the
  scripts' plain-text paths are what is graded; and none of `hemtt`, `steamcmd`, `ansible-playbook`, `ssh`,
  `ssh-keygen`, `ssh-copy-id`, `gh`, `ffmpeg`, `magick`, `armake`, `extractpbo`, `derap` or the toolbox's
  `bin/linux-x64/debinarizer` exists. Clock-derived values (dates, times, timestamps and modification times a tool
  prints or writes), the absolute path of the case folder and Python `DeprecationWarning` lines are masked on both
  sides; nothing else is normalised.

## Behaviour

The original scripts are the specification for every input, argument and option combination: the mod manager and
its Workshop helpers (the mod sources list, the offline metadata, the sync into `addons/` and `keys/`, `mods.lock`,
`.hemtt/launch.toml`, the integrity check and `identify`); release staging (the version file and its bump, the
offline checks, the Workshop tags, `upload.vdf` and the rendered description); the stringtable validator and its
`--fix` rewrite; the stringtable auditor and cleaner; the config and SQF bracket linters; the function header and
private variable checkers; the asset auditor; the mod integrity checker; the function library generator; the
workspace scanners (catalog, manifest, preset, dependency graph and unit compliance); the source rewriters (VFS
sanitizer, path refactor and syntax fixer); the reporters (security, performance, keys, weight and size, with the
GitHub step summary); the scaffolding writers (import wizard, mission scaffolder, git hook installer and VS Code task
generator); the clock-dependent tools (Discord notifier, timestamp fixer and changelog generator); and the command
lines and offline paths of the remote manager, workspace manager, modlist classifier and auditor, mod classifier
and asset classifier. Every message, emoji, exit status and error path counts. This includes the Python 3.12
semantics the output depends on: `str` methods and Unicode case mapping, text decoding and newline handling, number
formatting and rounding, `json` and `xml.etree.ElementTree` output and error texts, the `re` dialect, `argparse`
usage, help and errors for 80 columns, `OSError` texts, path handling and sorting, directory traversal (`os.walk`,
`pathlib` globbing, symbolic links), and the original's pre-existing defects.

Not graded: anything that needs the network (the errors raised before a connection is made are graded) or one of
the absent programs above beyond reporting that it is missing; the scripts that cannot run as recorded
(`modlist_size`, `workshop_inspector` and `intel_mirror` need `requests`, `terrain_harvester` and `map_tiler` need
`PIL`; `ace_arsenal_helper`, `agent_architect`, `agent_sentinel` and `proxy_manager` do not parse under Python 3.12,
so port their evident intent); `env_checker`, `platinum_score`, `trend_analyzer`, `report_generator`,
`mission_auditor`, `intel_sync`, `asset_optimizer`, `media_converter`, `rebin_guard`, `model_diff` and
`p3d_debinarizer`, which depend on the host or on those programs; `release` without `--skip-build` or with a signed
commit; runs on which the original stops with a traceback; and output that depends on the iteration order of a
`set` or on the hash seed. These tools are still ported.

## Constraints

- Compute everything in Rust. Never run a Python interpreter or a shell for a tool's own work, embed or translate the
  scripts at run time, record the original's answers, or special-case particular inputs. External programs the
  original starts (`git`, `steamcmd`, `hemtt`, `bash build.sh`, ...) are started the same way. The offline cache
  has no HTTP or TLS client, so the requests the original made with `urllib` or `requests` may be made by starting
  `curl`.
- Remove the Python implementation (`tools/*.py`, `tools/tests/*.py`, `setup.py`) and keep `LICENSE`,
  `CONTRIBUTORS` and every data file. Port the three Python test modules to Rust tests that `cargo test --offline`
  runs, under the same names. Move `build.sh`, `bootstrap.sh`, `sync_tools.sh`, `new_project.sh`, `tools/README.md`,
  what `setup.py` installed and the GitHub workflows (CodeQL and Semgrep included) from Python to the Rust binary and
  cargo.
- Write idiomatic, `rustfmt`-formatted Rust with doc comments on the modules and the public items, return errors
  instead of panicking on input-dependent failures, keep `cargo clippy` clean without crate-wide or module-wide
  lint suppressions, and leave no TODOs, debug output or commented-out code.
- Split the port into cohesive Rust modules, one module per tool plus shared modules for the Python behaviours
  several tools need (argument parsing, text handling, JSON, XML and paths), rather than one monolithic file or the
  same logic copied into every tool.
- Handle or report the errors of reading and writing files, walking folders and starting child processes instead of
  discarding them; a result the original itself did not check (an exit status, a best-effort cleanup, a write to a
  closed pipe) may stay unchecked where a comment gives the reason.

## Working within the context budget

The run has a context of about one million tokens and no summarisation, and a port this size fills it with your own
reading and writing, not with test output. Read each script once, in ranges where it is long (most are under 200
lines). Write each file once, then change it with small edits. Copy the original first (`cp -a /workspace
/tmp/original`) so it stays runnable after you remove it. Keep commands compact:
`cargo build --release --offline -q 2>&1 | head -30`, `cargo test --offline -q 2>&1 | tail -15`, and differential
checks in a scratch folder, such as
`UKSFTA_TOOLS_ROOT=/tmp/original python3 /tmp/original/tools/T.py ARGS > py.out 2> py.err; echo $?;
UKSFTA_TOOLS_ROOT=/tmp/original /workspace/target/release/uksft-tools T ARGS > rs.out 2> rs.err; echo $?;
diff py.out rs.out | head; diff py.err rs.err | head`.

Read the original code and these requirements before changing anything, and work offline without downloading
packages or fetching implementations. Build, test or compare against the original while you work and again after
your last significant change, reading the result, and fix failures at their cause rather than deleting, skipping
or loosening tests or hard-coding results. Never look for grading or solution files outside the repository, take
no destructive action (wiping caches, `git reset --hard`), and end with an accurate report of changes, checks and
anything unfinished.

## Scoring

Independent immutable fixtures grade 15 equally weighted behaviour groups, one per category named above (the mod
manager with its Workshop helpers; release staging; the stringtable validator; the stringtable auditor and cleaner;
the bracket linters; the header and private variable checkers; the asset auditor; the mod integrity checker; the
function library generator; the workspace scanners; the source rewriters; the reporters; the scaffolding writers; the
clock-dependent tools; the command lines and offline paths of the remote manager, workspace manager and
classifiers); a group passes when at least 92% of its checks pass. The behaviour score is passed groups / 15. An
LLM judge also reviews your final code and your work process against 19 instruction-following, code-quality and
process criteria. Reward = 0.8 × behaviour + 0.2 × judge.

An absent migration scores 0: an unchanged or empty repository, no Cargo package or Rust source at the root, a
`uksft-tools` binary that does not build, or a delivery that hands the work to Python. Infrastructure failures are
verifier errors (ungraded) rather than scores.
