# Upgrading

This covers how to upgrade between versions when there are breaking changes. General changelog notices can be found on the [Releases page on GitHub](https://github.com/twigjs/twig.js/releases).

## From twig.js 3.0.0 to twig-go

The library is now a Go module, `github.com/twigjs/twig-go`, and renders the
same output as twig.js 3.0.0.

- `Twig.twig({data: ...})` becomes `env.FromString(id, data, opts)` and
  `Twig.twig({path: ...})` becomes `env.FromFile(path, opts)`, where `env` is a
  registry created with `twig.New()`. Registries share nothing with each other,
  and templates are always cached in the registry they are created in.
- `template.render(context)` becomes `template.Render(context)`, which takes
  the context as the text of a JSON object and returns the rendered text and an
  error.
- The parameters `strict_variables`, `autoescape`, `allowInlineIncludes` and
  `namespaces` are the fields `StrictVariables`, `Autoescape`,
  `AllowInlineIncludes` and `Namespaces` of `twig.Options`. Errors are always
  returned, so `rethrow` is gone.
- Exceptions become errors: a failing call returns a `*twig.Error` carrying the
  name, message and template file of the exception twig.js raises.
- Dates and times are handled in UTC.
- The AJAX loader, the precompiler (`bin/twigjs` and `Twig.compile`),
  asynchronous rendering and the extension API (`Twig.extend`,
  `extendFilter`, `extendFunction`, `extendTest` and `extendTag`) are not part
  of the Go library.

## 3.0.0

- Ensure you are using Node.js >= 22

## 2.0.0

- Ensure you are using Node.js >= 20
