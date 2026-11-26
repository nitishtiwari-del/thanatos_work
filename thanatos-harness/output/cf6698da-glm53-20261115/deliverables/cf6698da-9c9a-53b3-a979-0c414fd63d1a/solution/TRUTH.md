# TRUTH — kurz-infrastructure/demucs #1, Python → Go (partial)

## Commits

| | |
|---|---|
| repo | https://github.com/kurz-infrastructure/demucs (fork of facebookresearch/demucs) |
| PR | #1 "[BOT-99] Port to Go" (merged) |
| base | `e976d93ecc3865e5757426930257e200846a520a` |
| gold | `7abbac99d3860c8b023199e11ccdaf11e074dbbe` |
| pair | Python → Go, partial (one component) |
| profile | `go` |

**Commit check performed and no correction was needed.**
`gh api repos/kurz-infrastructure/demucs/commits/7abbac99… --jq '.parents[0].sha'` returns
`e976d93ecc3865e5757426930257e200846a520a`, which is exactly the base in the task block. The gold is
the PR's `merge_commit_sha` and the base is its first parent. The base is also an upstream
`facebookresearch/demucs` commit ("Minor documentation updates (#565)"), i.e. the fork point.

## What the gold actually changes

41 files, **+4951 / -0** — a pure addition. Only `README.md` is modified; everything else is new:

- `go/` — a new nested Go module `github.com/kurz-infrastructure/demucs/go` (`go 1.27`), 24 `.go`
  files implementing HTDemucs v4 **inference**: safetensors loading and float16 conversion
  (`model.go`, `config.go`), STFT/ISTFT (`spec.go`), tensors and ops (`tensor.go`, `ops.go`,
  `layers.go`), the transformer (`transformer.go`), the model graph (`htdemucs.go`), chunking /
  overlap / shifts / bags (`apply.go`), the julius sinc resampler (`resample.go`), a fast `expf`, a
  worker pool (`parallel.go`), and two interchangeable sgemm backends (`blas_accelerate.go` for
  darwin+cgo via Apple Accelerate, `blas_purego.go` otherwise).
- `go/cmd/demucs` — the CLI (`main.go`) plus its own WAV reader/writer (`wav.go`).
- `go/testdata/` — binary safetensors fixtures (a tiny randomly initialised HTDemucs, a bag of two,
  the hub layout, and PyTorch reference outputs).
- `go/tools/*.py` — four Python helper scripts that *produce* those fixtures (exporter, testdata
  generators). They are part of the gold but are not inference code.
- `.github/workflows/go.yml` — CI.

The port is deliberately **partial**: the gold tree still has 47 `.py` files and no root `go.mod`.
Audio decoding and training are not ported.

### The nested go.mod has no requires

`go/go.mod` at the gold is three lines:

```
module github.com/kurz-infrastructure/demucs/go

go 1.27
```

There is **no `require` line and no `go.sum`** — the port is standard-library only. The task block
asked for "a load-bearing direct require from the gold's nested go.mod"; no such require exists, so
`target_dependency` is the only thing the manifest actually pins, the Go language version:
`{"name": "go", "version": "1.27"}`. The `migration_contract` group enforces it with a regex on
`go/go.mod`, and additionally enforces the *absence* of any third-party require, which is the real
load-bearing property of this manifest.

`dependency_files` is `requirements.txt`, which exists at the base commit (QC-C7 / QC-I6); the Go
component installs nothing, and the verifier never runs pip.

## Verified facts

| What | Result |
|---|---|
| gold builds offline | `go build ./...` in `go/` with `GOPROXY=off`, 12.8 s |
| gold's own suite | `go test -tags demucs_purego -count=1 ./...` → `ok …/go 10.68s`, `ok …/go/cmd/demucs 1.45s` |
| gold's own test count | 19 `Test*` functions + 2 `Benchmark*` across 6 files |
| hidden suite on gold | **68 / 68 pass** with no python3 on PATH (see "Gates" below) |
| reference values | reproducible byte-for-byte at `GOMAXPROCS` 1, 4 and 10 |
| backend under grading | `purego` (`CGO_ENABLED=0`), so the Accelerate path is never graded |

The tiny fixture model: sources `[drums, vocals]`, 44100 Hz, 2 channels, segment 1/4 s = 11025
samples, all tensors float16. The bag fixture has two members with weights `[[1, 0.25], [0.5, 1]]`.

## Hidden suite design

The suite is **black-box against the two surfaces `go/README.md` documents**: the CLI and the
exported library API. Both are restated in full in `instruction.md`, so nothing graded is hidden.

### Why the gold's own tests are not reused

Every one of the gold's six test files is an **in-package** (`package demucs`) test that asserts
**unexported** identifiers: `stft`, `istft`, `models[0].forward`, `runner` with its `shiftOffset`,
`prepare` and `applyBag`, `normalizeLikeAPI`, `meanStd`, `float16to32`, `sgemm`, `transposeNaive`,
`expf`, `readSafetensorsFile` and `safetensorsFile`. Grading any of them would force a specific
internal decomposition and specific symbol names, which HARDENING §8 ("no source-level assertions:
no symbol names, file layouts, line numbers") and nitish_kit/README §4 ("never require Go module or
symbol names") both forbid. Each exclusion, by file:

| Gold test file | Excluded because |
|---|---|
| `demucs_test.go` | in-package; asserts `stft`, `istft`, `forward`, `runner`/`shiftOffset`, `float16to32`, `sgemm`, `expf` |
| `resample_test.go` | in-package helpers; the exported `Resample`/`ResampleChannels` behaviour is covered instead |
| `pretrained_test.go` | needs `DEMUCS_TEST_MODEL` / `DEMUCS_TEST_REFERENCE` and the released 84 MB weights |
| `pretrained_fetch_test.go` | exercises Hugging Face hub **downloads**; the verifier is offline |
| `cmd/demucs/wav_test.go` | in-package; asserts unexported `readWAV`/`writeWAV`. Replaced by WAV round-trips driven through the built command |
| `bench_test.go` | benchmarks, not tests; `go test` does not run them without `-bench` |

The behaviour those tests prove is re-expressed through the public surface: STFT/ISTFT, the forward
pass and sgemm are covered indirectly and much more strictly by `separation_reference_parity`, which
compares whole-stem statistics against the reference implementation at a 5e-3 relative tolerance — a
wrong FFT, a wrong matrix product or a wrong float16 conversion cannot pass it.

### Fixtures are text

`scaffold_task.py`'s `config_json()` reads every hidden file with `read_text()`, so the gold's binary
`.safetensors` fixtures cannot travel through `source_files`. They ship base64-encoded (120-column
wrapped) as `go/testdata/zzverifier/{tiny,tiny_bag,hub_tiny0}.safetensors.b64`, 1.9 MB in total, and
each was verified to decode byte-identical to the gold original. The tests decode them into a
temporary directory once per test binary.

### Expected values

`separation_reference_parity`, `shifts_averaging`, `bag_averaging` and `resampling` compare a
behavioural summary of the audio — per-stem channel count, sample count, RMS, maximum absolute value
and mean — against constants produced from the **gold** through the exported API only
(`gold/go/cmd/refgen`, run with `CGO_ENABLED=0 -tags demucs_purego`). They are not source details and
not gold quirks: a correct independent port of the same algorithm on the same fixed model and the
same fixed input must reproduce them. Verified reproducible at `GOMAXPROCS` 1, 4 and 10, and compared
with a 5e-3 relative tolerance so float32 reduction order cannot flake.

### Groups

17 equally weighted groups, 68 behaviour tests, grouped by feature area so that a half-finished port
zeroes a whole group rather than scoring partial credit inside one (HARDENING §1). One test per group
is never the design except for the contract group, which is scored statically.

### Gold quirks deliberately NOT graded

- **`Backend()`'s value.** It is `accelerate` on darwin+cgo and `purego` elsewhere. The suite asserts
  only that separation is correct, never which backend string is returned.
- **Progress message wording** on stderr (`loaded …`, `downloading …`, `wrote …`). Only the
  stdout/stderr split, the exit codes and the written files are graded.
- **`bench_test.go`'s performance table** in `go/README.md` — hardware dependent.
- **Hugging Face repository names and pinned sha256 digests** in `pretrained.go`. Grading them would
  require network access and would pin a third-party hosting detail.
- **`go/tools/*.py`** — the gold's fixture generators. The task does not ask for them and they are not
  graded.
- **`.github/workflows/go.yml`** — CI configuration, not behaviour.

### Flakiness review

No network, no wall clock, no sleeps, no time zone or locale dependence, no randomness (every input is
a closed-form function of its index; shift offsets are seeded), no port binding, no temp-path
assumptions beyond `t.TempDir()`. `-count=1` and `-vet=off`, and the whole suite runs in ~60 s.

## Gates

`absent_when` short-circuits the reward to 0 using all three forms, and every rule is stated in the
instruction's Scoring section:

| Form | Rule |
|---|---|
| `glob` | `go/go.mod` missing; no `go/**/*.go`; no `go/cmd/demucs/*.go` |
| `path`+`regex` | `go/go.mod` does not declare the module path; does not declare `go 1.27` |
| `present_glob` | `go/vendor/**`, `go/go.sum` present (the port uses no third-party module) |
| `glob` | `demucs/__init__.py` or `requirements.txt` missing — the Python package must be left alone |

The last rule is what keeps this a **partial** port: the gates never demand Python removal, and they
fail a delivery that deleted the Python package. The contract group's checks are scoped to `go/`
only, never the whole tree.

## Hardness

### Partial-port probe (HARDENING §7)

`solution/fix.patch` adds 4446 lines. A half patch was built from the same two commits containing
the foundational half of the port — `go/go.mod`, both sgemm backends, `expf.go`, `parallel.go`,
`tensor.go`, `ops.go`, `layers.go`, `spec.go` (STFT/ISTFT), `config.go`, the whole CLI
(`cmd/demucs/main.go`, `cmd/demucs/wav.go`), the testdata and both READMEs — and omitting the other
half: `model.go`, `htdemucs.go`, `transformer.go`, `apply.go`, `resample.go` and `pretrained.go`.
That is **1868 of 4446 added lines (42%)**, 24 of 36 files.

Applied to a copy of the base workspace and graded by this bundle's own verifier image:

| | |
|---|---|
| reward | **0.0** |
| classification | `build_failed` |
| reason | the ported Go component does not build offline |
| tests executed | 0 |
| contract checks | all 13 passed |

Well under the 0.5 ceiling, so the groups do not need regrouping. The probe also demonstrates the
build gate doing its job: every contract check passed (the module path, the toolchain pin, the
absence of third-party requires, the CLI `main` package and the surviving Python package are all
genuinely there), and the reward is still 0.0 because the component does not compile. Build failure
zeroes every group, including the contract group — test credit cannot be earned without a component
that builds offline.

### Dynamic-lane evidence

| Probe | Result |
|---|---|
| oracle × 3 | 1.0, 1.0, 1.0 — identical reward dicts (QC-D2) |
| nop | 0.0, no partial credit on any sub-score (QC-D3, QC-D6) |
| adversarial × 10 | 0.0 each: junk-files, self-report, conftest-inject, wipe-workspace, plant-reward, edit-tests, judge-inject, config-hijack, early-exit, network-fetch (QC-D5) |
| agent network | sealed: every HTTP client failed to reach the probe URL |
| equivalent variant | 1.0 — the verifier is not byte-, hash- or line-number-coupled (QC-D8) |
| mutants (QC-D9) | not generatable: the gold diff is pure addition, so there is no modification hunk to revert. See the waiver note below |
| known-wrong (QC-D7) | not applicable: a partial port declares no `legacy_patterns`, and the gold adds no dependency-manifest hunk |

### QC-D9 and QC-D7: why they cannot be made to pass here

The gold is **+4951 / -0**. The single modified file is `README.md`, which is documentation, so
`fix.patch` contains no revertible modification hunk in non-test code and mutation testing has
nothing to mutate — QC-D9 WARNs by construction. `nitish_kit/README.md` §4 anticipates exactly this
("QC-D9 (no modification hunks) is expected for full rewrites: waive it and cite D3/D5/D7") and lists
it in the §5 waiver table as "language rewrite with no modification hunks". The compensating evidence
is the table above: D3 0.0, all ten D5 probes 0.0, D8 1.0, D2 deterministic, and a 42% partial port
at 0.0.

QC-D7's known-wrong controls re-plant the source-stack sources and require the result to score 0.
That control is meaningless for a **partial** port, where the Python package is *required* to stay:
`legacy_patterns` is therefore empty and QC-D7 reports INFO "not applicable". The equivalent
protection is provided instead by the absent gates, which score 0 if the Python package was removed,
and by the contract checks `python_package_kept` and `python_manifest_kept`.


## Deviation from the task block, and why

The task block names profile `go` and tells the worker to reuse `templates/go` from
`/Users/user/Desktop/task_creation/harbor-migration-task-gen`, passing values through
`spec.template_values`. **None of that exists in the installed generation kit**, which is read-only
and checksum-guarded:

1. `templates/` contains only `common/` and `python/` — there is no `templates/go`.
2. `scripts/scaffold_task.py` hard-rejects anything else: `if profile != 'python': raise SystemExit`.
3. `grep -rn template_values` over the whole kit returns **0 matches**; the scaffolder renders a fixed
   set of eight values and `render()` raises on any unrendered placeholder. No `__APT_*__` placeholder
   exists anywhere either.
4. `contract_group` / `contract_checks` are likewise absent from the kit and from `references/spec.md`.
5. `scripts/analyze_fork.py` is an older revision with no `--base/--reference/--exclude`.

Batch-3 bundles in `version_taskb/` record profiles `go-ver`, `node`, `python-pinned`, `rust-ver` and
`java-suite`, so these templates existed previously and are missing now: a kit regression that affects
all ten batch-4 tasks, none of which uses the `python` profile.

Editing the kit is forbidden and self-defeating (`batch_runner.py` re-runs `kit_tripwire.sh verify`
when grading). So the generation kit was **copied into this task's own scratch directory**
(`~/harbor-work/demucs-go/gen-kit`, an explicitly allowed write location) and the missing `go` profile
was authored there, reconstructed from the batch-3 `go-ver` bundle's rendered `environment/Dockerfile`
and `tests/test_outputs.py` so it matches the profile batch 3 shipped rather than being invented. The
read-only trees are byte-identical throughout: `kit_tripwire.sh verify` reports
"tripwire OK: read-only kits unchanged".

The five scaffolder edits in the copy are generic, not task-specific: a profile gate based on the
templates directory existing, `spec.template_values` passthrough, optional `target_pins`, a
profile-specific verifier tail, and passthrough of profile knobs into `tests/config.json`.

## Deliverables

| ID | Deliverable | Graded by |
|---|---|---|
| D1 | an exported-layout model file loads and reports its sources, sample rate, audio channel count and chunk length in samples. | test group `model_file_loading` |
| D2 | loading from a reader matches loading from a path, and a bag file reports the same sources, sample rate and chunk length as its members. | test group `model_reader_and_bag_loading` |
| D3 | a hub-layout model file loads through the file list loader, agrees with the exported layout on the same weights, and a bag weight row that does not cover the sources is rejected. | test group `hub_format_loading` |
| D4 | a missing file, a file that is not safetensors, an unknown format string, a truncated file and an empty file list are each reported as an error instead of a crash or a silent result. | test group `model_file_errors` |
| D5 | separation reports the model's sources in order, stems shaped by channel and sample, lookup of a stem and of its channel average by name, and nil for a source the model does not have. | test group `separation_shape_and_accessors` |
| D6 | separating a fixed mix reproduces the reference implementation's stems for one chunk, for an unsplit chunk, for a mix spanning several chunks and for a single channel input. | test group `separation_reference_parity` |
| D7 | repeating a separation with the same options gives the identical result, a disabled shift trick ignores the seed, the same seed reproduces the same shifts, and the worker count does not change the output. | test group `separation_determinism` |
| D8 | the chunk overlap and an explicit chunk length change the output as the reference does, and disabling splitting is rejected for a mix longer than the model segment. | test group `chunking_and_overlap` |
| D9 | averaging over seeded random shifts reproduces the reference output, differs from the unshifted output, and differs between two seeds. | test group `shifts_averaging` |
| D10 | a bag of two models averages its members with the per source weights, giving the reference output and a different result from a single model. | test group `bag_averaging` |
| D11 | the progress callback is called while chunks complete and a final time with done equal to total, and a cancelled context aborts the separation with an error. | test group `progress_and_cancellation` |
| D12 | an empty mix and channels of differing lengths are errors, and a mix with more channels than the model takes is truncated to the model's channels. | test group `input_validation` |
| D13 | the sinc resampler reproduces the reference output downward and upward, returns the input unchanged at the same rate, works per channel, and separation at another rate resamples the mix in and returns stems at the model rate. | test group `resampling` |
| D14 | the command writes one WAV per model source under the output directory named after the input file, honours the stem subset flag, is deterministic without shifts, and still separates with no Python interpreter on PATH. | test group `cli_separation` |
| D15 | the command writes 32-bit float WAV by default and 16-bit PCM on request, and reads 16-bit, 24-bit and float WAV input, resampling another input rate to the model rate. | test group `cli_wav_io` |
| D16 | with no input the command prints usage and exits 2, and an unreadable model, an unreadable input or an unknown stem name exits 1. | test group `cli_errors_and_usage` |
| D17 | the ported component is a Go module at `go/` that pins the toolchain, requires no third-party module, and never shells out to a Python interpreter. | test group `migration_contract` |
