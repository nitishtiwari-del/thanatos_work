# Migrate Xopt from Pydantic v1 to Pydantic v2

`/workspace` holds **Xopt**, a Python library for optimisation and machine-learning-driven control
(`xopt/`), together with its own test suite (`tests/`). Every configuration object in the library —
`Xopt`, `VOCS`, `Evaluator`, `Generator` and every generator, model constructor and numerical
optimizer — is a Pydantic model, and the code is written against **Pydantic 1.10**. The environment
now ships **Pydantic 2.3**. Your job is to make the library run correctly on Pydantic 2 while keeping
its observable behaviour unchanged.

Everything an automated check can observe is described below. Nothing else is graded, and nothing is
hidden: if a behaviour is not written here, it is not required.

## Offline environment

- Work offline: the Python environment is already installed and a wheel cache lives at
  `/opt/wheelhouse` with `PIP_NO_INDEX=1` and `PIP_FIND_LINKS=/opt/wheelhouse` set, so never download
  a package or fetch code from the internet.
- Do not add, remove or upgrade any dependency other than the Pydantic requirement itself; every
  other package must stay at the version already installed.
- The toolchain is Python 3.11 with `pydantic==2.3.0`, `pydantic-core==2.6.3`, `torch==2.0.1`,
  `botorch==0.9.2`, `gpytorch==1.11`, `numpy==1.26.0`, `pandas==2.1.1`, `orjson==3.9.7`,
  `pyyaml==6.0.1`, `deap==1.4.1` and `pytest==7.4.2`.
- There is no GPU and no network in this environment, so keep every CUDA path guarded by an
  availability check exactly as the current code does.

## Target stack and dependencies

- `requirements.txt` must declare `pydantic>=2.3` instead of the current `pydantic==1.10.9`, and must
  keep every other requirement it already lists.
- `requirements.txt` must also relax `botorch` to `botorch>=0.8.2`, because the Pydantic 2 model API
  needs the newer BoTorch.
- `environment.yml` must declare the same `pydantic>=2.3` requirement as `requirements.txt`, so the
  conda environment description and the pip requirements agree.
- `setup.py` must raise `python_requires` from `>=3.7` to `>=3.9`, the Python floor the migrated
  dependency set needs.
- Remove every Pydantic 1-only import from the `xopt` package: `pydantic.generics.GenericModel`,
  `pydantic.Extra`, `root_validator` and `validator` must all be gone.
- Do not keep a Pydantic 1 compatibility layer alive: the `xopt` model classes must be genuine
  Pydantic 2 `pydantic.BaseModel` subclasses and must not be built on the `pydantic.v1` shim.
- The `xopt` package must contain no `@validator(...)` or `@root_validator(...)` decorator, no inner
  `class Config:` block, no `json_dumps=` or `json_loads=` configuration hook, no
  `underscore_attrs_are_private`, no `copy_on_model_validation`, no `orm_mode`, no `Extra.` enum
  reference, no `conlist(min_items=..., max_items=...)`, no `Field(const=True)`, no
  `validator(always=True)`, no `Model.parse_obj(...)`/`Model.parse_raw(...)` call and no
  `Model.__fields__` access.
- Replace it with the Pydantic 2 API: you must declare configuration with
  `model_config = ConfigDict(...)`, write validators with `@field_validator` and
  `@model_validator`, and convert models with `model_dump()`, `model_dump_json()`,
  `model_validate()` and `model_validate_json()`.
- Never let a public model field start with the reserved `model_` prefix that Pydantic 2 protects.

## Module layout and public interfaces

Keep every module path, class name and function name the library exports today. In particular these
must stay importable and keep working with the same meaning:

- `xopt`: `Xopt`, `VOCS`, `Generator`, `Evaluator`, `AsynchronousXopt`, `__version__`.
- `xopt.base.Xopt`, `xopt.vocs.VOCS`, `xopt.vocs.ObjectiveEnum`, `xopt.evaluator.Evaluator`,
  `xopt.generator.Generator`, `xopt.asynchronous.AsynchronousXopt`, `xopt.errors.XoptError`.
- `xopt.pydantic`: `XoptBaseModel`, `CallableModel`, `ObjLoader`, `BaseExecutor`, `NormalExecutor`,
  `SignatureModel`, `JSON_ENCODERS`, `recursive_serialize`, `recursive_deserialize`, `orjson_dumps`,
  `orjson_loads`, `process_torch_module`, `get_callable_from_string`,
  `validate_and_compose_signature`, `get_descriptions_defaults`.
- `xopt.numerical_optimizer`: `NumericalOptimizer`, `LBFGSOptimizer`, `GridOptimizer`.
- `xopt.utils`: `explode_all_columns`, `copy_generator`, `add_constraint_information`,
  `get_constraint_info`, `has_device_field`, `recursive_move_data_gpu_to_cpu`.
- `xopt.generators`: `get_generator`, `generators`, and the registered generator classes
  `RandomGenerator`, `ExtremumSeekingGenerator`, `RCDSGenerator`, `CNSGAGenerator`,
  `NelderMeadGenerator`, `ExpectedImprovementGenerator`, `UpperConfidenceBoundGenerator`,
  `TDUpperConfidenceBoundGenerator`, `MOBOGenerator`, `MGGPOGenerator`,
  `BayesianExplorationGenerator`, `MultiFidelityGenerator`.
- `xopt.generators.bayesian`: `bayesian_generator.BayesianGenerator`,
  `base_model.ModelConstructor`, `models.standard.StandardModelConstructor`,
  `models.time_dependent.TimeDependentModelConstructor`, `bax_generator.BaxGenerator`,
  `bax.algorithms.Algorithm`/`GridScanAlgorithm`/`GridMinimize`,
  `time_dependent.TimeDependentBayesianGenerator`, `turbo.TurboController`,
  `turbo.OptimizeTurboController`, `turbo.SafetyTurboController`,
  `objectives.create_mobo_objective`, `objectives.create_constraint_callables`,
  `objectives.feasibility`, `utils.get_input_transform`, `utils.get_training_data`,
  `custom_botorch.heteroskedastic.XoptHeteroskedasticSingleTaskGP`.
- `xopt.resources.testing` must keep exporting `TEST_VOCS_BASE`, `TEST_VOCS_DATA`, `TEST_YAML` and
  `xtest_callable`, and `xopt.resources.test_functions` must keep `tnk.evaluate_TNK`, `tnk.tnk_vocs`,
  `sinusoid_1d.evaluate_sinusoid`, `sinusoid_1d.sinusoid_vocs` and `rosenbrock.rosenbrock`.

### Renames and additions the migration requires

- The Bayesian generator field `model_constructor` must be renamed to `gp_constructor` on
  `BayesianGenerator` and `TimeDependentBayesianGenerator`, including the serialised key, because
  Pydantic 2 reserves the `model_` namespace; the matching validator becomes `validate_gp_constructor`.
- `BaxGenerator` must set its generator `name` to `"BAX"` rather than carrying a separate `alias`
  class attribute.
- `xopt.pydantic` must additionally export `encode_torch_module(module) -> str` and
  `decode_torch_module(text) -> module`, which gzip-and-base64 a `torch` module into a string and
  read it back, and `XoptBaseModel` must expose `to_json(**kwargs) -> str` returning the library's
  own orjson-encoded JSON string.
- `Xopt` must gain a boolean field `serialize_inline` (default `False`) that, together with
  `serialize_torch`, embeds torch modules in the state document instead of writing side-car files.
- The serialisation helpers in `xopt.pydantic` must declare their return types: `recursive_serialize`
  and `recursive_deserialize` return `dict`, `orjson_dumps` and `XoptBaseModel.to_json` return `str`,
  and `orjson_loads` returns `dict`.

### Discriminator immutability, inline serialisation, and differential model-surface grading

These rules fix the observable Pydantic 2 behaviour that the renamed and added surface above relies
on. They are checked through the public API as observable state; no rule depends on any particular
test input, and the expected values are taken from the reference implementation rather than stated
here.

- A discriminator field that identifies which numerical optimizer or model constructor a document
  describes must be immutable once the object is constructed: reading it returns the type's
  registered constant, and attempting to reassign it on a built instance must be rejected by the
  model rather than silently changing the discriminator. Scope: every numerical optimizer and every
  model constructor that carries such a discriminator.
- When a model is serialised with torch modules embedded inline rather than written to side-car
  files, each embedded module must be stored as a single self-describing string that a reader can
  tell apart from a file-path reference, so that the inline form round-trips back to an equivalent
  module on reload. Scope: this holds everywhere inline torch serialisation is observable — the
  low-level serialisation helpers, the model `to_json` entry points, `Xopt`'s JSON and state-dump
  output and the dump file it writes, and the inline serialisation of every generator that carries a
  trained torch model, including those using a custom covariance kernel.
- The public model surface is graded by differential comparison against the reference
  implementation across a broad recorded corpus. For every public model — `Xopt`, `VOCS`,
  `Evaluator`, the `xopt.pydantic` helper models, every numerical optimizer, every model constructor
  and every generator, together with their nested models — the following must match the reference
  exactly: the set of fields and each field's metadata (its type annotation, default, whether it is
  required, whether it is frozen, its alias and its description); the model's JSON Schema and its
  model configuration; the exact validation-error surface (error types, locations, messages and
  counts) produced for invalid input; and the coercion and serialisation round-trips the model
  performs. A faithful Pydantic 2 migration that preserves each model's field definitions,
  configuration and validators reproduces this surface; an inexact one drifts from it. Reproduce the
  reference behaviour for the whole surface, not a sampled subset.

## Behaviour contract

Keep every observable behaviour below identical to the current library. Describe-by-behaviour, not by
source shape: any clean Pydantic 2 implementation that satisfies these is accepted.

- `VOCS` must keep validating that each variable and each constraint is a two-element list, must keep
  `validate_assignment` and `use_enum_values` enabled, and must keep `from_yaml`, `as_yaml`,
  `bounds`, `variable_names`, `output_names`, `all_names`, `random_inputs`,
  `convert_dataframe_to_inputs`, `validate_input_data`, duplicate-output rejection and
  empty-objective handling working exactly as before.
- `Xopt` must keep its evaluation loop intact: construction from generator/evaluator/vocs objects,
  `evaluate_data`, `add_data`, `step`, `random_evaluate`, rejection of inputs outside the declared
  variables, and `strict` mode that stops on an evaluation exception while non-strict mode records
  the error.
- `Xopt` state handling must keep working: `dict()` returns the state with the generator's `name` as
  the first generator key, `json()` returns the same document as a JSON string, `dump_state` writes
  the YAML dump file honouring `serialize_torch` and `serialize_inline`, `from_file` restores a run
  from that file, exploded output columns survive a dump, `__str__` keeps its summary, and
  `AsynchronousXopt` keeps its asynchronous submit/collect behaviour.
- `Evaluator` must keep accepting a plain callable or a dotted import path, keep `function_kwargs`,
  `vectorized` and `max_workers` (which must reject a value below 1), keep excluding its `executor`
  from serialisation, keep working with `ThreadPoolExecutor` and `ProcessPoolExecutor`, and keep
  preserving the output types its function returns.
- Configuration round-trips must keep working: `Xopt.from_yaml` builds a run from the YAML config,
  `Xopt.model_validate` rebuilds one from a state dict, and both `model_dump_json()` and
  `to_json(base_key=...)` produce a document for the same run.
- The `xopt.pydantic` helpers must keep their behaviour: `JSON_ENCODERS` encodes functions, methods
  and types to importable strings, `get_callable_from_string` resolves them back,
  `validate_and_compose_signature` builds a signature model whose `build()` returns the original
  args and kwargs, `CallableModel` wraps a callable, and `ObjLoader` loads, serialises and
  re-validates a parameterised object.
- The numerical optimizers must keep their behaviour: a bare `NumericalOptimizer` is constructible,
  `LBFGSOptimizer` and `GridOptimizer` return candidate tensors of shape `(n_candidates, n_dim)`,
  `n_restarts` must not exceed `n_raw_samples`, and a `GridOptimizer` plugged into a generator still
  drives `Xopt` to the optimum.
- The generator base class and data utilities must keep their behaviour: an abstract `Generator`
  accepts a `vocs`, its `data` field accepts a dataframe or a dict, `copy_generator` keeps torch
  fields off the GPU, `explode_all_columns`, `get_constraint_info` and `has_device_field` keep their
  results, and `RandomGenerator` keeps sampling inside the variable bounds.
- `StandardModelConstructor` must keep building the same GP models: standard and heteroskedastic
  single-task GPs, custom `covar_modules` and `mean_modules` dictionaries, `trainable_mean_keys`
  validation against the mean modules, duplicate-key rejection, NaN and repeated-data handling,
  torch serialisation through `to_json(serialize_torch=True)`, and models numerically equal to the
  equivalent hand-built BoTorch model.
- `BayesianGenerator` must keep its core behaviour: initialisation from a `vocs`, `model_dump()` of a
  constructed generator, bounds and transform computation, model training with and without custom
  kernels, fixed-feature handling, and re-construction from its own `model_dump()`.
- Custom GP modules must keep working when passed through a generator: per-output `covar_modules`,
  uniform and non-uniform module dictionaries, custom prior means and trainable prior means.
- `ExpectedImprovementGenerator` must keep its behaviour: construction, `model_dump_json()`,
  candidate generation, overlapping objectives and constraints, acquisition-value accuracy against a
  hand-built BoTorch acquisition, and use inside `Xopt`.
- `UpperConfidenceBoundGenerator` must keep its behaviour: construction, `model_dump_json()`,
  candidate generation, assignment of `beta` and `n_monte_carlo_samples` under
  `validate_assignment`, overlapping objectives and constraints, positivity handling, fixed features
  and use inside `Xopt`.
- `BayesianExplorationGenerator` and the constraint helpers must keep their behaviour: construction,
  candidate generation, use inside `Xopt`, `create_constraint_callables`, `feasibility` against a
  trained model and `create_mobo_objective`.
- The multi-objective generators must keep their behaviour: `MOBOGenerator` construction,
  `model_dump()` round-trip into a new generator, hypervolume computation, a full YAML-driven run,
  and `MGGPOGenerator` construction with serial and batched generation.
- `MultiFidelityGenerator` must keep its behaviour: it adds the fidelity variable and objective to
  the `vocs`, its `fidelity_parameter` only accepts `"s"`, and its model creation, acquisition,
  `add_data` and candidate generation stay as they are.
- The time-dependent generators must keep their behaviour: `TimeDependentBayesianGenerator`
  construction with a `TimeDependentModelConstructor`, time-dependent model generation, and
  `TDUpperConfidenceBoundGenerator` generation with and without CUDA available.
- The TuRBO controllers must keep their behaviour: `OptimizeTurboController` and
  `SafetyTurboController` initialisation, validation of their options under `validate_assignment`,
  best-point tracking, trust-region computation, batch behaviour, constraint handling and use inside
  a generator.
- `BaxGenerator` must keep its behaviour: construction, `model_dump()`, the abstract `Algorithm`
  contract, `GridScanAlgorithm` and `GridMinimize`, candidate generation, torch file saving, use
  inside `Xopt` and the CUDA-availability path.
- High-level YAML runs must keep working: an `Xopt` built from a YAML string runs UCB and MOBO
  generators, writes its dump file, and restarts from that dump with the same data and the same
  model state both when torch modules are written to side-car `.pt` files and when they are embedded
  inline.
- `CNSGAGenerator` and `ExtremumSeekingGenerator` must keep their behaviour: construction from
  objects and from YAML, population handling and output files for CNSGA, and option validation,
  multi-point generation and numerical agreement for extremum seeking.
- `NelderMeadGenerator` and `RCDSGenerator` must keep their behaviour: option validation that
  rejects a non-positive `tol`, rejection of multi-point generation, numerical agreement of the
  simplex algorithm, and an RCDS run configured from a YAML string with `x0` and `init_mat` left
  null.

## Repository tests

- Port the repository's own tests in `tests/` to the Pydantic 2 API and keep them meaningful: do not
  delete, skip or weaken a test except where the new API forces a change that still checks the same
  behaviour.
- Your test edits are not what is graded: grading replaces `tests/` with its own copy of the suite,
  so the library code in `xopt/` is what has to pass.

## Working rules

- Do the migration through the target stack named above; never copy old framework source into the repository or hand re-implement what the target already provides.
- Keep the repository's existing tests meaningful; never delete, skip or loosen a test except where the new API forces a change that still checks the same behaviour.
- Implement general behaviour; never special-case particular inputs, test names, expected strings or identifiers.
- Remove every import of the old stack from application code.
- Remove the old stack from every dependency and requirements file.
- Do not add a compatibility shim or adapter that keeps the old stack's API alive on top of the new one.
- Pin the target dependencies at exactly the versions given above.
- Update build, container and deployment files so they start the application on the new stack.
- Keep the public interfaces listed above working with the same names and behaviour.
- Never swallow an exception with an empty catch or a catch-all that discards it without logging or a stated reason.
- Release every resource you open (connections, sessions, files, locks, timers, subscriptions).
- Leave no debug output such as print or console statements in production code.
- Leave no commented-out code behind.
- Leave no unfinished-work markers, stubs or not-implemented bodies in production code.
- Follow the repository's existing style for naming, layout and typing.
- Never block on asynchronous work or bridge event loops in request paths.
- Never hard-code secrets, credentials or environment-specific values.
- Silence a warning only at the line that triggers it, never project-wide.
- Do not duplicate logic that already exists elsewhere in the code.

## Scoring

- 24 equally weighted behaviour groups are run against your `xopt/` package. A group passes only if
  every test in it passes, so `test_outputs` = passed groups / 24.
- An LLM judge reads the diff of your work against the original repository and scores the rules in
  this instruction.
- `reward = 0.8 x test_outputs + 0.2 x judge`.
- A workspace that still restricts `requirements.txt` to the Pydantic 1.x major, still uses
  `pydantic.generics` or `@root_validator` in `xopt/pydantic.py`, still declares a `@validator`
  decorator in `xopt/base.py`, still uses `conlist(min_items=..., max_items=...)` in `xopt/vocs.py`,
  or has no `xopt` package at all counts as an unmigrated submission and scores exactly `0`.
