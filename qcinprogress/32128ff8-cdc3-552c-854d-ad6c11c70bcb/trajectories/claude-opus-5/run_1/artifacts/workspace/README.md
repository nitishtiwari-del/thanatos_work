<div align="center"><img src="https://raw.githubusercontent.com/pallets/jinja/refs/heads/stable/docs/_static/jinja-name.svg" alt="" height="150"></div>

# Jinja

Jinja is a fast, expressive, extensible templating engine. Special
placeholders in the template allow writing code similar to Python
syntax. Then the template is passed data to render the final document.

This is the Go implementation of Jinja. It is a library for the Go
language that renders the same template language, with the same values,
results and errors, as the original Python package.

It includes:

-   Template inheritance and inclusion.
-   Define and import macros within templates.
-   HTML templates can use autoescaping to prevent XSS from untrusted
    user input.
-   A sandboxed environment can safely render untrusted templates.
-   A native environment that renders templates to values rather than
    text.
-   The `i18n`, `do` and `loopcontrols` extensions.
-   Errors carry the template name and line number to make debugging
    easier.
-   Extensible filters, tests and functions.

Jinja's philosophy is that while application logic belongs in the
application if possible, it shouldn't make the template designer's job
difficult by restricting functionality too much.


## In A Nutshell

```jinja
{% extends "base.html" %}
{% block title %}Members{% endblock %}
{% block content %}
  <ul>
  {% for user in users %}
    <li><a href="{{ user.url }}">{{ user.username }}</a></li>
  {% endfor %}
  </ul>
{% endblock %}
```

Rendering that from Go:

```go
import jinja "github.com/pallets/jinja"

env, err := jinja.NewEnvironment(jinja.Options{
    Loader:     jinja.DictLoader(templates),
    Autoescape: true,
})
tmpl, err := env.GetTemplate("members.html", nil)
vars := jinja.NewDict()
vars.Set(jinja.Str("users"), jinja.List(user))
out, err := tmpl.Render(vars)
```

## Donate

The Pallets organization develops and supports Jinja and other popular
packages. In order to grow the community of contributors and users, and
allow the maintainers to devote more time to the projects, [please
donate today][].

[please donate today]: https://palletsprojects.com/donate

## Contributing

See our [detailed contributing documentation][contrib] for many ways to
contribute, including reporting issues, requesting features, asking or answering
questions, and making PRs.

[contrib]: https://palletsprojects.com/contributing/
