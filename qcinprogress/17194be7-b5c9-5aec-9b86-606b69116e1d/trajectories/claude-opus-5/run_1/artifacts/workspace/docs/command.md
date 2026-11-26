# The `yup` command

`java -jar target/yup.jar` reads standard input as UTF-8 text and splits it at every `"\n"`.
Every line that is not empty is one request, a JSON value. For each request, in order, it writes
one line to standard output: the JSON of the response. Nothing is written to standard error. The
exit status is 0 when every request succeeded, 1 when at least one response was an error
response, and 2, with the usage text on standard error, when the command is given arguments.

The command exists so that the behaviour of this port can be compared with the behaviour of the
JavaScript library request by request.

## Requests

A request is a JSON object. Its members are read in this order, and a member that is absent
reads as `undefined`:

| Member      | What it carries |
| ----------- | --------------- |
| `op`        | the operation, one of the names below |
| `functions` | named functions of the catalog, which `{"$fn":"use","name":N}` reaches |
| `defs`      | named schema expressions, which `{"$def":NAME}` reaches |
| `locale`    | messages for `setLocale`, which hold for this request only |
| `methods`   | `[{"type":T,"name":N,"fn":F}, ...]` to install with `addMethod` for this request |

and then the members of the operation:

| Operation | Members | Response |
| --------- | ------- | -------- |
| `cast` | `schema`, `value`, `options` | `{"value":V}` |
| `validate`, `validateSync` | `schema`, `value`, `options` | `{"value":V}` or `{"invalid":E}` |
| `validateAt`, `validateSyncAt` | `schema`, `path`, `value`, `options` | `{"value":V}` or `{"invalid":E}` |
| `isValid`, `isValidSync` | `schema`, `value`, `options` | `{"result":B}` |
| `isType` | `schema`, `value` | `{"result":B}` |
| `describe`, `resolve` | `schema`, `options` | `{"description":D}` |
| `getDefault` | `schema`, `options` | `{"value":V}` |
| `default`, `meta` | `schema` | `{"value":V}` |
| `reach` | `schema`, `path`, `value`, `context` | `{"description":D}` |
| `getIn` | `schema`, `path`, `value`, `context` | `{"parentPath":P,"parent":V,"description":D}` |
| `printValue` | `value`, `quoteStrings` | `{"result":S}` |
| `isSchema`, `isError` | `value` | `{"result":B}` |
| `validationError` | `errors`, `value`, `path`, `type`, `disableStack` | `{"error":E}` |
| `formatError` | `message`, `params` | `{"result":V}` |
| `standardValidate` | `schema`, `value` | `{"vendor":S,"version":N,"result":V}` |
| `locale` | | `{"locale":V}` |
| `ref` | `key`, `map`, `value`, `parent`, `context` | the members of the reference |

`options` keeps only the members `strict`, `abortEarly`, `stripUnknown`, `recursive`,
`disableStackTrace`, `context`, `assert`, `path`, `parent` and `value`.

A request that fails gets `{"error":{"name":NAME,"message":MESSAGE}}` with the name and the
message of the error that was thrown. A validation error of the validation operations is not an
error response: those answer `{"invalid":ERROR}` instead.

## Schema expressions

A schema is a non-empty array whose first element is a factory name, or an array of a factory
name and its arguments, followed by method calls:

```json
["string", ["min", 2], ["required"]]
[["object", {"a": {"$schema": ["number"]}}], ["noUnknown"]]
[["array", {"$schema": ["string"]}]]
[["tuple", [{"$schema": ["string"]}, {"$schema": ["number"]}]]]
[["lazy", {"$fn": "byType", "cases": {"string": {"$schema": ["string"]}}}]]
```

The factories are `mixed`, `string`, `number`, `boolean`, `bool`, `date`, `object`, `array`,
`tuple` and `lazy`. The callable methods are the builder methods of the public API that the
schema has, plus the methods the request installed.

## Values

Request values are JSON with tags for what JSON cannot carry. An object with no member whose
name starts with `$` is a plain object; an object with exactly one such member is a tagged
value:

| Tag | Value |
| --- | ----- |
| `{"$undefined":X}` | `undefined` |
| `{"$number":"NaN"｜"Infinity"｜"-Infinity"｜"-0"}` | the number that JSON cannot write |
| `{"$date":N｜S}` | a date, from a time value or a string |
| `{"$regex":S,"flags":F}` | a regular expression; the `u` and `v` flags are refused |
| `{"$ref":K,"map":F}` | a reference |
| `{"$schema":S}` | the schema of an expression |
| `{"$def":NAME}` | the schema of `defs[NAME]`, built once per request |
| `{"$fn":NAME,...}` | a function of the catalog |
| `{"$object":O}` | an object whose member names are taken literally |
| `{"$hole":X}` | an empty slot of an array |
| `{"$symbol":S}`, `{"$bigint":S}` | a symbol, a bigint |
| `{"$error":S,"name":N}` | an error |
| `{"$validationError":{...}}` | a validation error |
| `{"$arg":N}` | the N-th argument of the calls of a `method` function |

Responses encode values the same way, and add `{"$function":NAME}` for a function,
`{"$schema":TYPE}` for a schema, `{"$ref":KEY}` for a reference, `{"$error":M,"name":N}` for an
error and `{"$validationError":{...}}` for a validation error. A validation error is written as
`{"name","message","path","type","value","errors","params","inner","native"}`.

## The function catalog

Where yup takes a callback, a request names one of the functions of the catalog:

`const`, `truthy`, `not`, `equals`, `typeof`, `isArray`, `and`, `or`, `argAt`, `matches`,
`compare`, `compareRef`, `createError`, `inspect`, `throw`, `async`, `pick`, `join`, `chain`,
`when`, `select`, `byType`, `schema`, `def`, `contextKey`, `original`, `toNumber`, `toString`,
`double`, `nullToUndefined`, `emptyToNull`, `wrap`, `split`, `merge`, `length`, `upper`, `lower`,
`prefix`, `evenIndex`, `use` and `method`.

For example, `{"$fn":"async","ticks":2,"fn":{"$fn":"truthy"}}` is a test that answers after two
promise jobs, and `{"$fn":"method","calls":[["min",{"$arg":0}]]}` is a method for `addMethod`
that applies `min` with the argument it was called with.

`Catalog` in `org.yup.cli` holds them, one per name, with the parameters each reads.
