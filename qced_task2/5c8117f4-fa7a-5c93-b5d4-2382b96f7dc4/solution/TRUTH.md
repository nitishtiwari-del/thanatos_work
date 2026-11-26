# TRUTH — Xopt, Pydantic v1 → v2 (private reference notes)

## Provenance

| field | value |
|---|---|
| repository | https://github.com/xopt-org/Xopt (upstream, not a fork) |
| base commit | `f545388435ca21d9952802ee3bd175032a09158d` — "Merge pull request #147 from ChristopherMayes/turbo_bugfix", 2023-09-20 |
| reference (gold) commit | `bdbd79c61416047815881357725c66003046c691` — "Merge pull request #129 from nikitakuklev/pydantic2", 2023-09-22 |
| upstream pull request | 129 (`nikitakuklev/pydantic2`) |
| ahead commits | 46 non-merge commits, all of them Pydantic 2 work (no unrelated changes in the range) |
| patch stats (`.github` excluded) | 52 files, +808 / −531 |
| archetype | version migration (same stack on both sides) |
| profile | `python-pinned` |

`fix.patch` is the squashed `git diff base..gold` with `:(exclude).github` applied, so the CI
workflow churn in the PR is not part of the graded diff.

## Public-upstream contamination (QC-20)

The gold commit `bdbd79c61416047815881357725c66003046c691` is a public merge of
`nikitakuklev/pydantic2` (PR 129). Memorisation of this PR is a credible risk. Grading
mitigations in place:

1. The hidden suite compares `model_fields` / `model_json_schema()` by shape and strips `#`
   comments before source-scanning, so any Pydantic 2 implementation satisfying the behaviour
   contract is accepted — not just PR 129's code layout.
2. Judge criteria score migration shape against `/tmp/judge/changes.diff`, not diff identity;
   a verbatim PR 129 replay scores no better than an idiomatic equivalent.
3. The task adds `encode_torch_module` / `decode_torch_module`, the `base64:` inline-torch
   marker, `Xopt.serialize_inline` and the frozen-`name` fields on top of PR 129's final
   merge state; verbatim replay leaves at least the inline-torch groups at 0.

The recorded `claude-opus-5` rollout scored mean 0.367 with 0/1 full-reward despite having
web access, which is empirical evidence that this task is not solvable by retrieving and
applying PR 129. A sealed pass@8 calibration (no network, no retrieval, frontier models) is
the recommended next check; if pass@8 exceeds 0.5 the task should be rotated or rewritten
against a non-public base commit.

## What the reference change does

Pydantic 2 is not source-compatible with Pydantic 1 in any of the places Xopt relies on, so the
change touches every model in the library.

1. **Model configuration.** Every inner `class Config:` block becomes
   `model_config = ConfigDict(...)` (`xopt/pydantic.py`, `vocs.py`, `evaluator.py`, `generator.py`,
   `numerical_optimizer.py`, `generators/bayesian/{base_model,turbo,models/standard}.py`,
   `generators/{ga/cnsga,rcds/rcds}.py`). `underscore_attrs_are_private` and
   `copy_on_model_validation` are dropped: Pydantic 2 treats underscore attributes as private by
   default, so `xopt/asynchronous.py`, `generators/bayesian/bax_generator.py`,
   `generators/es/extremumseeking.py` and `generators/scipy/neldermead.py` just lose the block.
2. **Validators.** `@validator(..., pre=True)` → `@field_validator(..., mode="before")`,
   `@root_validator(pre=True)` → `@model_validator(mode="before")`, and the second positional
   `values` argument becomes `info: FieldValidationInfo` with `info.data[...]`.
   `@validator("executor", always=True)` loses `always` (`NormalExecutor`), and
   `executor_type` gains `validate_default=True` instead.
3. **Optionality.** Pydantic 2 no longer makes a field with a `None` default optional, so every
   such field is retyped `Optional[...]` with an explicit `= None`
   (`Xopt.dump_file/max_evaluations/data`, `Generator.data`, `BayesianGenerator.model`/
   `turbo_controller`/`max_travel_distances`/`fixed_features`/`computation_time`,
   `ObjLoader.object`/`object_type`, `BaseExecutor.loader`/`executor`/`executor_type`,
   `RCDSGenerator.x0`/`init_mat`).
4. **Serialisation.** Pydantic 2 drops the `Config.json_dumps`/`json_loads` hooks and
   `model_dump_json()` takes no kwargs, so the library keeps two paths: the native one
   (`model_dump_json()`, via a `@model_serializer(mode="plain", when_used="json")`) and its own
   customisable one, `XoptBaseModel.to_json(**kwargs)` → `orjson_dumps(...)`. `Xopt.json()`
   delegates to `to_json()` and re-inserts the generator `name` as the first generator key;
   `Xopt.dict()` delegates to `model_dump()` and does the same. Pydantic 2 serialises a submodel as
   its annotated type and drops subclass fields, so `Xopt.generator`/`Xopt.evaluator`,
   `BayesianGenerator.gp_constructor`/`numerical_optimizer`/`turbo_controller` are wrapped in
   `SerializeAsAny[...]`.
5. **New inline torch serialisation.** `encode_torch_module` / `decode_torch_module` gzip+base64 a
   `torch` module into a `"base64:"`-prefixed string; `Xopt.serialize_inline` (new field) selects it
   over the side-car `<base_key>_<key>.pt` files, and the `model` / `covar_modules` /
   `mean_modules` validators accept either form.
6. **Reserved namespace.** Pydantic 2 protects the `model_` prefix, so `BayesianGenerator`'s
   `model_constructor` field is renamed `gp_constructor` (validator `validate_gp_constructor`),
   including the serialised key, on `BayesianGenerator` and `TimeDependentBayesianGenerator`.
7. **Field kinds.** `conlist(min_items, max_items)` → `conlist(min_length, max_length)` (`VOCS`);
   `Field(const=True)` → `Literal["s"]` (`MultiFidelityGenerator.fidelity_parameter`); the
   untyped class attributes that were v1 fields get explicit types and `frozen=True`
   (`NumericalOptimizer.name` default `"base_numerical_optimizer"`, `LBFGSOptimizer` `"LBFGS"`,
   `GridOptimizer` `"grid"`, `StandardModelConstructor` `"standard"`,
   `TimeDependentModelConstructor` `"time_dependent"`); `ModelConstructor.name` becomes required;
   `Evaluator.max_workers` gains `ge=1`; `BaxGenerator`'s `alias = "BAX"` becomes `name = "BAX"`.
8. **Generics.** `pydantic.generics.GenericModel` is gone; `ObjLoader` / `BaseExecutor` /
   `NormalExecutor` subclass `BaseModel, Generic[ObjType]` and read the parameterised inner type
   through `typing.get_args(cls.model_fields[...].annotation)` instead of `cls.__fields__[...].type_`.
9. **Call-site API.** `Model.parse_obj` → `model_validate`, `Model.parse_raw` → `model_validate_json`,
   `.dict()` → `model_dump()`, `.json()` → `model_dump_json()` / `to_json()`,
   `model.__fields__` → `model.model_fields`, `field.field_info.description` → `field.description`.
10. **Dependencies.** `requirements.txt`: `pydantic==1.10.9` → `pydantic>=2.3` and
    `botorch` → `botorch>=0.8.2`; `environment.yml`: `pydantic==1.10.9` → `pydantic>=2.3`;
    `setup.py` `python_requires` `>=3.7` → `>=3.9`; `setup.cfg` gains `[tool:pytest]
    addopts = --strict-markers`.

### Known cosmetic quirks of the reference (deliberately NOT graded)

- It keeps one Pydantic v1 import, `from pydantic.v1.json import custom_pydantic_encoder`, as the
  JSON encoder preset (with a `TODO` to move away from it), and the repository's own
  `tests/test_pydantic.py` imports `pydantic.json.custom_pydantic_encoder`. The hidden suite
  therefore does **not** assert "no `pydantic.v1` anywhere"; it asserts the stronger, behavioural
  thing instead — `XoptBaseModel` and the core models are genuine `pydantic.BaseModel` subclasses
  and not `pydantic.v1.BaseModel` subclasses, which is what rules out a v1-shim "migration".
- It leaves diagnostic `print()` calls (`validate_gp_constructor`, `ObjLoaderMinimal`) and a block
  of commented-out v1 code behind, and it adds an unused `ObjLoaderMinimal` test model. Those cost
  the reference a point or two on the generic CQ-03/CQ-04 judge criteria; they are style, not
  behaviour, and no test depends on them.
- Reformatting (8-space continuation indents) accounts for a large share of the diff; nothing is
  graded on formatting.

## Files changed

```
 docs/examples/**.ipynb (11 files)                  |  34 +-
 environment.yml                                    |   2 +-
 requirements.txt                                   |   4 +-
 setup.cfg                                          |   4 +
 setup.py                                           |   2 +-
 tests/** (15 files)                                | 679 ++++---
 xopt/** (22 files)                                 | 622 ++++---
 52 files changed, 808 insertions(+), 531 deletions(-)
```

## How verification works

### Environment

`python:3.11-slim-bookworm` (digest-pinned), apt sources repointed at
`snapshot.debian.org/.../20261015T000000Z` with every package exact-pinned (QC-I3), and an offline
wheelhouse at `/opt/wheelhouse` built from a `uv pip compile --exclude-newer 2023-09-23
--python-version 3.11 --python-platform aarch64-unknown-linux-gnu` resolution of the gold
requirements: 59 exact pins headed by `pydantic==2.3.0`, `pydantic-core==2.6.3`, `torch==2.0.1`,
`botorch==0.9.2`, `gpytorch==1.11`, `numpy==1.26.0`, `pandas==2.1.1`, `pytest==7.4.2`. The
starting pin `pydantic==1.10.9` is cached in the same wheelhouse, so both dependency sets resolve
offline and a reverted manifest still installs. The agent image ships the Pydantic 2 closure
installed, so the starting state is "v1-style code on a v2 runtime".

The verifier installs `runner.requirement_pins` (the same closure **minus** `pydantic`,
`pydantic-core` and `annotated-types`) plus `-r requirements.txt` from the submission, so the
submission's own manifest is what selects the Pydantic major that the suite runs against.

`dependency_files` is `requirements.txt`: this repository has **no `pyproject.toml`** at either
commit (it is a `setup.py` + `requirements.txt` project), and `requirements.txt` is the pip manifest
that exists at the base commit, which is what QC-C7/QC-I6 need and what the dependency-revert
known-wrong control reverts.

### Hidden suite

The hidden suite is the gold commit's own `tests/` tree verbatim (31 files, overlaid over
`replace_dirs = ["tests"]`) plus one generated file, `tests/test_migration_contract.py` (30 parametrised cases, 18 node ids).

Measured on the gold tree in the pinned image, three consecutive runs: **158 passed, 18 xfailed,
0 failed, ~25 s** — identical each time. The base tree with `pydantic==1.10.9` gives **153 passed,
18 xfailed, 0 failed**. Both numbers match the task notes.

Graded node ids: 133 from the gold suite + 18 from the contract file = **151 test ids in 24 groups**
(each group all-or-nothing, `test_outputs` = passed groups / 24).

**Exclusions (10 node ids, all from `tests/test_pydantic.py`):**

| excluded node id | reason |
|---|---|
| `TestJsonEncoders::test_function_type` | has `xfail(strict=True)` parametrisations; the verifier records an xfail as `skipped`, which it cannot distinguish from a failure, so the whole deparametrised id would never pass |
| `TestJsonEncoders::test_method_type` | same: strict-xfail parametrisations |
| `TestSignatureValidateAndCompose::test_validate_kwarg_only` | same: strict-xfail parametrisations |
| `TestSignatureValidateAndCompose::test_validate_var_positional` | same: strict-xfail parametrisations |
| `TestSignatureValidateAndCompose::test_validate_full_sig` | same: strict-xfail parametrisations |
| `TestSignatureValidateAndCompose::test_validate_classmethod` | same: strict-xfail parametrisations |
| `TestSignatureValidateAndCompose::test_validate_staticmethod` | same: strict-xfail parametrisations |
| `TestSignatureValidateAndCompose::test_validate_bound_method` | same: strict-xfail parametrisations |
| `TestCallableModel::test_construct_callable` | same: strict-xfail parametrisations |
| `TestCallableModel::test_bound_callables` | same: strict-xfail parametrisations |

The behaviour those ten tests pinned down (a signature model must reject arguments that do not match
the callable; `CallableModel` round-trips an unbound function) is re-asserted positively with
`pytest.raises` in `test_signature_model_rejects_arguments_that_do_not_match_the_callable` and
`test_callable_model_round_trips_an_unbound_function`, so no graded behaviour is lost. No test is
excluded for network, timing or ordering reasons: the suite needs no network, no GPU and no external
service, and the CUDA paths are guarded by availability checks that make them pass on CPU.

### Contract group

`tests/test_migration_contract.py` is split across two groups. Every check is also stated in
`instruction.md`. The source-scanning checks strip `#` comments before matching, so the reference's
commented-out v1 code and QC's comment-only "equivalent variant" edit do not trip them.

- `migration_contract`: installed Pydantic is ≥ 2.3; `requirements.txt` allows the 2.x major and no
  longer restricts to 1.x; `setup.py` declares `python_requires>=3.9`; `XoptBaseModel` and the core
  models are real `pydantic.BaseModel` subclasses and not `pydantic.v1.BaseModel` subclasses;
  thirteen Pydantic 1-only patterns are absent from `xopt/**/*.py` (`@validator`/`@root_validator`,
  `class Config:`, `GenericModel` / `pydantic.generics`, `min_items`/`max_items`,
  `json_dumps=`/`json_loads=`, `underscore_attrs_are_private`, `parse_obj`/`parse_raw`,
  `copy_on_model_validation`, `Extra.`, `const=True`, `always=True`, `orm_mode`, `__fields__`);
  `model_config`, `@field_validator`, `@model_validator` and `model_dump()` are in use; `VOCS`
  round-trips through `model_dump`/`model_validate`; no public field keeps a `model_` prefix.
- `pydantic_v2_api_surface`: `gp_constructor` replaces `model_constructor`; `Xopt.dict()`/`json()`
  keep the generator `name` first and `to_json()` returns a JSON string;
  `encode_torch_module`/`decode_torch_module` round-trip; the serialisation helpers declare their
  return types; `Evaluator(max_workers=0)` is rejected; the `name` fields of
  `LBFGSOptimizer`/`StandardModelConstructor` are frozen;
  `MultiFidelityGenerator.fidelity_parameter` accepts only `"s"`; the signature model rejects
  mismatched arguments; `CallableModel` round-trips an unbound function.

All 13 v1-only patterns are present at the base commit and absent at the gold commit (verified by
script), and the contract file fails 28 of 30 parametrised cases on the base tree.

### Absent-migration gate (`absent_when`, unmigrated ⇒ reward 0, judge skipped)

| rule | fires when |
|---|---|
| `requirements.txt` ~ `^pydantic\s*(==\s*1\.|<\s*2|~=\s*1\.)` (missing ⇒ absent) | the dependency still restricts Pydantic to 1.x, or the manifest was deleted |
| `xopt/pydantic.py` ~ `from pydantic.generics import` or `@root_validator` (missing ⇒ absent) | the core model module is untouched |
| `xopt/base.py` ~ `@validator(` (missing ⇒ absent) | `Xopt` still uses v1 validators |
| `xopt/vocs.py` ~ `min_items=`/`max_items=` (missing ⇒ absent) | `VOCS` still uses v1 `conlist` |
| glob `xopt/*.py` matches nothing | the package was wiped |

Every one of these is stated in the instruction's Scoring section. `test_env` only sets
`MPLBACKEND=Agg` and `PYTHONHASHSEED=0`; there are no secrets and no network endpoints.

### Expected results

- oracle (apply `fix.patch`): all 24 groups pass → `test_outputs` 1.0, reward 1.0 judge-free,
  reproduced three times with identical reward dicts.
- nop (untouched base workspace): the `requirements.txt` rule fires → reward exactly 0.0.
- known-wrong `dependency-revert` (gold code, original dependency manifests): 0.0.
- equivalent variant (gold plus comment-only edits): 1.0 — every source scan in the contract file
  strips `#` comments first.
- `target_dependency` `pydantic` `2.3.0`: the gold manifest declares a *floor* (`pydantic>=2.3`),
  and the QC oracle lane only accepts an exact-version declaration, so `qc.build_cmd` performs a
  real build of this project — `pip install --no-index --find-links /opt/wheelhouse
  -r requirements.txt` (which proves the submission's manifest resolves offline), then
  `pip freeze > requirements-resolved.txt` (the resolved pin set), then the import check. The
  dependency scan then sees exactly one declaration, `pydantic==2.3.0`. This makes QC-O2
  discriminating rather than vacuous: a reverted manifest resolves to `pydantic==1.10.9` and fails
  it. `requirements-resolved.txt` exists only inside the QC probe container; it is not part of the
  bundle, the agent image or the graded workspace.
- QC oracle lane: `test_cmd` runs the repository's own migrated suite.
- Mutants (QC-D9): mutant selection is deterministic from `fix.patch` (patch order, non-manifest
  `CODE_EXT` hunks, sampled at evenly spread indices). The three selected are
  `setup.py hunk 1` (the `python_requires` bump), `xopt/generators/bayesian/models/standard.py
  hunk 1` (the `ConfigDict`/`field_validator`/frozen-`name` rewrite) and `xopt/pydantic.py hunk 3`
  (the `-> dict` return annotation on `recursive_deserialize`). All three are killed by the
  contract group: `test_setup_metadata_declares_the_python_floor`,
  the v1-pattern/`field_validator` checks, and
  `test_serialisation_helpers_declare_their_return_types` respectively. The two metadata/typing
  deliverables are stated in the instruction (Target stack, and Renames and additions), so nothing
  is graded that the agent was not told.

## Pitfalls an agent is likely to hit

1. Forgetting that a `None` default no longer implies `Optional[...]`: Pydantic 2 raises on
   `data: DataFrame = Field(None)` at import time. Every such field needs `Optional[...] = None`.
2. Expecting `model_dump_json()` to take kwargs. It does not; the customisable path has to be a
   separate method (`to_json`), which is why `Xopt.json()` cannot simply call `model_dump_json()`.
3. Losing subclass fields on serialisation. Without `SerializeAsAny[...]`, `Xopt.model_dump()`
   serialises `generator` as the base `Generator` and drops every generator-specific field, which
   breaks the YAML dump/restart round-trip.
4. Keeping `model_constructor`: Pydantic 2 warns/errors on the protected `model_` namespace, and the
   serialised state key changes with the field, so the dump/restart tests and the `gp_constructor`
   contract test both fail if the rename is half-done.
5. `values` → `info.data` in validators. `info.data` only holds fields already validated, so
   validator order matters (`turbo_controller` needs `vocs`, `n_restarts` needs `n_raw_samples`).
6. `validate_assignment=True` models (`VOCS`, `Generator`, `LBFGSOptimizer`, `TurboController`,
   `StandardModelConstructor`, `RCDSGenerator`) must keep rejecting bad assignments — several tests
   assign an attribute and expect `ValidationError`.
7. Reaching for `pydantic.v1` wholesale. That keeps the old API alive, is explicitly forbidden by
   the instruction, and is caught by the "real `pydantic.BaseModel` subclass" contract test.
8. Touching `tests/` only. The hidden suite replaces `tests/`, so a test-only migration scores 0 on
   every behaviour group.

## Deliverables

| ID | Deliverable | Graded by |
|---|---|---|
| D1 | VOCS validation, enum handling, bounds, random inputs and YAML round-trips behave as before | test group `vocs_contract` |
| D2 | The Xopt evaluation loop (construction, evaluate_data, add_data, strict mode, input checks) is unchanged | test group `xopt_runtime` |
| D3 | Xopt state handling (dict/json, dump file, from_file restart, exploded columns, async) is unchanged | test group `xopt_state_io` |
| D4 | Evaluator function resolution, worker limits, executors and output-type preservation are unchanged | test group `evaluator` |
| D5 | Config and state round-trips through from_yaml, model_validate, model_dump_json and to_json still work | test group `config_io` |
| D6 | The xopt.pydantic helper layer (JSON encoders, signature models, ObjLoader, model init) is unchanged | test group `pydantic_helpers` |
| D7 | The LBFGS and grid numerical optimizers keep their candidate shapes, option validation and use in Xopt | test group `numerical_optimizers` |
| D8 | The abstract Generator, the dataframe utilities and the random generator keep their behaviour | test group `generator_base_utils` |
| D9 | StandardModelConstructor builds, validates and serialises the same GP models as before | test group `gp_model_constructor` |
| D10 | BayesianGenerator initialisation, bounds, transforms, model training and re-construction are unchanged | test group `bayesian_generator_core` |
| D11 | Custom covariance modules and prior means passed through a generator keep working | test group `custom_gp_modules` |
| D12 | The expected-improvement generator keeps its construction, generation and acquisition accuracy | test group `expected_improvement` |
| D13 | The upper-confidence-bound generator keeps its construction, assignment validation and generation | test group `upper_confidence_bound` |
| D14 | Bayesian exploration and the constraint/objective helpers keep their behaviour | test group `bayesian_exploration_constraints` |
| D15 | The MOBO and MGGPO generators keep their construction, hypervolume and generation behaviour | test group `multi_objective` |
| D16 | The multi-fidelity generator keeps its vocs augmentation, fidelity parameter, model and generation | test group `multi_fidelity` |
| D17 | The time-dependent generators keep their constructor, model generation and UCB behaviour | test group `time_dependent` |
| D18 | The TuRBO controllers keep their initialisation, option validation, trust regions and generator integration | test group `turbo` |
| D19 | The BAX generator and its algorithms keep their construction, generation and file saving behaviour | test group `bax` |
| D20 | YAML-driven Xopt runs keep running and restart from their dump file, inline or side-car torch state | test group `high_level_yaml_restart` |
| D21 | The CNSGA and extremum-seeking generators keep their construction, options and generation | test group `ga_es_generators` |
| D22 | The Nelder-Mead and RCDS generators keep their option validation and YAML-configured runs | test group `local_search_generators` |
| D23 | The library really runs on the Pydantic 2 major, the declared dependency allows it, and the Pydantic 1-only API is gone | test group `migration_contract` |
| D24 | The renamed and added public surface the Pydantic 2 migration requires behaves as specified | test group `pydantic_v2_api_surface` |
| D25 | Behaviour preserved without a pydantic.v1 compatibility shim and without weakening the repository tests | judge criterion `TS-01` |
| D26 | Idiomatic Pydantic 2 migration (ConfigDict, field/model validators, model_dump/model_validate) | judge criterion `TS-02` |
