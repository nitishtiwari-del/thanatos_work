# WARN disposition - qcinprogress QC round

Every WARN raised across the 16 bundles, with a verdict on whether QC fixed it, and why.
Constraint applied throughout: **a fix was only applied if it changes no graded behaviour, needs no
image rebuild, and invalidates no existing trajectory.** Nothing was edited to make a check pass
while leaving the underlying defect in place.

Final state: 13 ACCEPT_WITH_WARNINGS in `qcinprogress/`, 3 REJECT in `qc_rejected/`.
Distinct lane/check WARN pairs across all 16: **113**.

---

## FIXED (applied by QC)

### QC-24 `repository_test_policy` outside `[verifier]` - 4 bundles
32128ff8, 80b9b7b5, ee82699a, 48922706.

The key was declared **twice**: the authoritative copy under `[verifier]` (which these authors
already had, with a comment citing `bundle.py`) plus a redundant duplicate under `[metadata]`
"for Harbor". QC-24 fired on the `[metadata]` copy.

Evidence the duplicate is dead weight:
- `thanatos-harness/src/thanatos_eval/bundle.py:706` reads `verifier.get("repository_test_policy", "frozen")`
  - the `[verifier]` copy is the one that counts, and it was already correct.
- The installed `harbor==0.24.0` package contains **zero** occurrences of `repository_test_policy`,
  `test_policy` or `pristine`. Harbor never reads it under any table.
- In the QC kit, only `qc_fairness.py:386` reads it - the check itself.

**Action**: deleted the `[metadata]` duplicate. For the three Arnav Goyal bundles the now-false
comment `# Also in [metadata] for Harbor.` was corrected to
`# Harbor 0.24 ignores this key entirely; thanatos-eval reads it HERE only`.

**Why no regrade**: nothing that grades reads the deleted line. Lane 1 re-ran on all four
(`static.pre-qc24fix.json.bak` preserved): QC-24 WARN cleared, **zero new findings**, no FAIL,
verdict unchanged. Agent-visible content untouched, so trajectories stay valid.

### QC-O1 / QC-O2 - 2 bundles (earlier in the round)
31962208 QC-O1 -> PASS by passing its own grader's build command
(`sh ./gradlew --offline --no-daemon --console=plain installDist`, copied verbatim from
`tests/test_outputs.py:587`). 80b9b7b5 QC-O2 -> PASS by supplying the legacy globs the bundle
omits. Both were gaps in the QC invocation, not bundle defects. Originals kept as
`oracle.pre-rerun.json.bak`.

---

## PROVEN FALSE POSITIVE (no edit - editing would hide nothing real)

### QC-23 tool cache not writable for uid 1000 - 31962208
The check reads `environment/Dockerfile:261` (`ENV GRADLE_USER_HOME=/home/agent/.gradle` with no
visible chown) and infers the agent cannot write it. Probed the **actual pinned image**
(`thanatos-envs@sha256:371b4e75...`) as `--user 1000`:

```
uid=1000(agent) gid=1000(agent)
drwxr-xr-x. 1 agent agent 20 Oct 27 17:40 /home/agent/.gradle
WRITABLE: yes
```

The directory is owned by `agent`. The defect does not exist in the image Harbor runs.

### QC-I6 image has `.git` but no git binary - 31962208
Same probe: `command -v git` -> `/usr/bin/git`. git is present.

### QC-19 foreign copyright in fix.patch - 3 bundles
- 80b9b7b5: the flagged names (Kirill Simonov, Ingy doet Net) **are** PyYAML's own copyright
  holders and `[metadata].repo` is `github.com/yaml/pyyaml`, so the line *is* attributable to the
  source repository. Stripping it would be a licensing regression.
- 32128ff8 / ee82699a: PSF credits for re-implemented CPython stdlib logic (`html.entities`,
  `json`, `pprint`, `listobject.c`) that each `[task].description` explicitly requires matching.
  Crediting the PSF is arguably correct; removing the credit is the riskier act. Owner's call, not QC's.

### QC-28 offline/permission defect - 1d16776f, 7419d616 (REJECT set)
Heuristic substring hits: `OFFLINE_RX` matches the bare phrase "offline mode" where the agent is
discussing Alembic's `--sql` offline mode (7419d616) or saying "point to /opt/m2 in offline mode,
so that's fine" (1d16776f, which graded 0.3414 on a clean build). Only f8c1e3d2's QC-28 is real
(a genuine Maven cache miss on `jboss-logging:3.4.1.Final`).

---

## NOT FIXABLE WITHOUT BREAKING SOMETHING (left as-is, deliberately)

| check | bundles | why QC did not touch it |
|---|---|---|
| QC-21 non-schema `task.toml` keys | 8 | `metadata.uuid_v5` is read by `bundle.py:463`; `harbor_version` appears in trinity's own tests. These are the platform's conventions, and `task.toml` carries a comment explaining `metadata.reward.graded_key` exists because `thanatos-eval`'s `score.py` aborts without it. Deleting keys to quiet the check would break their pipeline. Correct fix is extending `task.reference.toml` / `REFERENCE_TASK_SCHEMA` - a kit change, not a task change. Removing the `repository_test_policy` duplicate did drop one flagged key from each of the four fixed bundles. |
| QC-25 no per-test timeout | 32128ff8, 34ae17ff, 80b9b7b5, ee82699a | The stock remedy ("add a timeout to `test_cmd`") has nothing to attach to: `native.test_cmd` and `native.build_cmd` are both `None`. The real change is inside `tests/test_outputs.py`, i.e. grading behaviour -> forces a regrade. Raised with the author instead: `NOTE_QC25_per_test_timeout.md`. 31962208 is the in-corpus model (`runner.case_timeout_seconds = 60`). |
| QC-10 agent-plantable `go.work` not neutralised | 48922706 | Fix lives in the grading script -> regrade. Author's call. |
| QC-09 rewardkit not hash-locked | 31962208 | Fix is in `tests/Dockerfile` -> verifier image rebuild -> regrade. |
| QC-I3 unpinned apt | 31962208, 48922706, 7419d616, f8c1e3d2 | `[environment].docker_image` is a **pinned digest**, so editing `environment/Dockerfile` changes nothing at runtime. Editing it would silence the static check while the shipped image stays identical - precisely the kind of cosmetic fix that must not be made. Needs an image rebuild by the owner. |
| QC-26 / QC-27 reference-only symbols | 34ae17ff, 7419d616, f8c1e3d2 | The fix is to name the symbols in `instruction.md`, which changes what the agent reads and therefore invalidates every existing trajectory. Explicitly out of scope. |

---

## STRUCTURAL / HOST ARTIFACTS (nothing to fix)

| check | bundles | reason |
|---|---|---|
| QC-D1 judge never graded | 16 | No judge key on this host (only Bedrock creds), so Lane 3 ran judge-free per SKILL.md. Only the test-output half (0.8 of reward) is certified. **Clearing this needs a judge-key re-run - the single highest-value remaining action.** |
| QC-I5 prebuilt image vs built Dockerfile | 16 | QC builds `environment/Dockerfile`; Harbor runs the pinned digest. Equivalence is unproven by construction. |
| QC-11 trajectory is judge input | 15 | `tests/test.sh:62-66` copies `/logs/agent/trajectory.json` into `/tmp/judge/`. Corpus-wide platform design; needs a standing waiver. |
| QC-20 instruction names the upstream repo | 16 | Unavoidable for migration tasks. Standing waiver. |
| QC-D9 no revertible mutation hunks | 11 | Migration patches are almost entirely new files, so there is nothing to revert. |
| QC-C7 workspace identity unverified | 32128ff8, 80b9b7b5, ee82699a | The finding text itself says "expected for migration tasks whose required_manifests are post-solution targets". |
| QC-O2 legacy patterns absent | 32128ff8, ee82699a | A QC-supplied glob probe found only Sphinx docs (`docs/conf.py`, `docs/examples/*.py`, `docs/requirements.txt`) - documentation, not the retired runtime. Probe **not** promoted (`oracle.legacyglob-probe.json.bak`) because the globs were mine, not the bundle's; manufacturing a FAIL from my own heuristic would be invalid. |
| QC-D5 / QC-D6 | 1d16776f, 34ae17ff | QC-D5 is the transient harbor `network_mode='allowlist'` INVALID TRIAL seen under 4-way parallel load (already retired on 48922706 and f8c1e3d2 by a sequential re-run). QC-D6 is kit guard-suite plumbing; the trial still scored correctly. |

---

## Standing waivers needed before sign-off
QC-D1 (all 16, or re-run with a judge key), QC-11 (15), QC-20 (16), QC-I5 (16).
These four account for 59 of the 113 WARN pairs.

---

## Recheck round 2 (post QC-24 fix) - verified, not assumed

Re-ran Lane 1 from scratch on all 13 bundles in `qcinprogress`: **zero FAIL on every one**
(`/tmp/recheck-<uuid>.json`). The three QC-28 FAILs live only on the bundles now in `qc_rejected`.

### Additional fix applied: QC-O1 on 48922706
It still carried `2.5/QC-O1` because it sat in `qc_rejected` during the first Lane 2.5 re-run and
never got `--build-cmd`. Re-ran `qc_oracle.py --build-cmd 'go build ./...'`:
Lane 2.5 went **WARN -> PASS, 0 WARN**. QC-O1 PASS "repo builds on the target stack"; QC-O2 PASS
on the bundle's OWN declared `legacy_patterns` (`pom.xml`, `**/*.java`, `.circleci/**`) plus
"version migration certified: go pinned at 1.21 only". This is a QC invocation flag - no bundle
file was touched. Original parked as `oracle.pre-qco1fix.json.bak`.

### QC-23 on 48922706: REAL but does not bite under the shipped configuration
Probed the pinned image. `/opt/go` and `/opt/go/pkg/mod` are `root:root drwxr-xr-x`, and uid 1000
genuinely CANNOT write them (`mkdir: Permission denied`), unlike 31962208 where the dir was
already agent-owned. It still does not bite, for a different reason:
- `docker image inspect` -> `USER=` empty, no `HOME` in Config.Env, `WORKDIR=/workspace`.
- `harbor/environments/base.py:213` sets `self.default_user = None` and `_resolve_user` (`:437`)
  returns it unchanged, so no `--user` is passed and the container runs as the image's default: root.
- Under image defaults: `uid=0(root)`, `HOME=/root`, `GOCACHE=/root/.cache/go-build`, and a
  `go build` of a fresh module returns **BUILD OK**.
Latent risk only: if the orchestrator ever sets a non-root `default_user`, this image breaks
(`GOCACHE=/.cache/go-build` is uncreatable for uid 1000). Cannot be fixed from the bundle - the
`[environment].docker_image` digest is pinned, so editing `environment/Dockerfile` changes nothing.

### QC-21: confirmed unfixable on every affected bundle
Pulled the exact unknown-key list per bundle. **All six lists contain `metadata.uuid_v5`**
(31962208/34ae17ff: uuid_v5, evaluation_version, harbor_version; 32128ff8/80b9b7b5/ee82699a/48922706:
those plus fork, ahead_commits). uuid_v5 is identity provenance, so no bundle can clear QC-21
without deleting a load-bearing key. The fix belongs in `task.reference.toml` /
`REFERENCE_TASK_SCHEMA`, i.e. the kit.

### QC-O2 on 32128ff8 / ee82699a: refused again, now with the mechanism
Both declare `legacy_patterns: []`. Supplying patterns myself is not inert: `legacy_patterns` is
read by `qc_dynamic.py:882` to decide whether QC-D7 re-plants the original implementation as a
known-wrong control, so inventing them changes what Lane 3 tests - and it would be QC certifying
the bundle against a heuristic QC itself supplied. Declaring the retired surface is the author's
call. (Verified it is NOT read by the grader: no hits in `tests/*.py` or `tests/test.sh`.)

### Final state of the 13
89 distinct lane/check WARN pairs, zero FAIL, zero INCOMPLETE.
QC-D1 13, QC-20 13, QC-I5 13, QC-11 12, QC-D9 10, QC-21 6, QC-25 5, QC-C7 3, QC-19 3,
QC-I3 2, QC-23 2, QC-O2 2, QC-09 1, QC-I6 1, QC-26 1, QC-D6 1, QC-10 1.
Four checks (QC-D1, QC-20, QC-I5, QC-11) account for 51 of the 89 and are all
waiver-or-judge-key items, not task defects.
