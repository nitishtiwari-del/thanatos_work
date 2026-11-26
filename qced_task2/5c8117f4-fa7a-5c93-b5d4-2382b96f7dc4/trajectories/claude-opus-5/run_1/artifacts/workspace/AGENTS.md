# Xopt repository notes

## Layout
- `xopt/` library code, `tests/` test suite mirroring the package layout.
- `xopt/pydantic.py` holds the shared model base class (`XoptBaseModel`), the
  serialization helpers (`recursive_serialize`, `orjson_dumps`, torch module
  encoding) and the executor/callable helper models used by `Evaluator`.
- Generators live in `xopt/generators/<family>/` and are registered in
  `xopt/generators/__init__.py` under their class attribute `name`.

## Model conventions (pydantic 2)
- Every configuration object is a `pydantic.BaseModel`; configuration is declared
  with `model_config = ConfigDict(...)` and is merged with the parent config.
- `XoptBaseModel` forbids extra fields, allows arbitrary types and loads torch
  modules given as file paths or inline strings for every field.
- Validators use `@field_validator` / `@model_validator`; previously validated
  fields are available through `info.data`.
- Post construction logic belongs in `model_post_init` so that it runs for both
  `Model(...)` and `Model.model_validate(...)`; subclasses must call
  `super().model_post_init(__context)`.
- Fields annotated with a base model class use `SerializeAsAny[...]` so that
  subclass fields (generators, model constructors, optimizers) are serialized.
- Fields holding a type discriminator (`name` of numerical optimizers and model
  constructors) are declared with `Field(<constant>, frozen=True)`.
- Public fields must not start with `model_` (reserved by pydantic 2), hence
  `gp_constructor` and `observable_names_ordered`.
- Objects that cannot be handled by the pydantic json serializer (dataframes,
  callables, torch modules) are serialized through `XoptBaseModel.to_json`,
  which uses the orjson based helpers in `xopt/pydantic.py`, or through explicit
  `@field_serializer(..., when_used="json")` methods.

## Torch serialization
- `serialize_torch` enables dumping of torch modules, `serialize_inline`
  embeds them in the document as `base64:` prefixed strings instead of writing
  side-car `.pt` files named after the keys leading to the module.

## Environment
- Offline: install only from the local wheel cache, no network access, no GPU
  (cuda paths must stay behind `torch.cuda.is_available()` checks).
- Run the tests with `python -m pytest tests`.
