Chameleon
=========

.. image:: https://img.shields.io/github/actions/workflow/status/malthe/chameleon/main.yml
   :alt: GitHub Actions Workflow Status

Chameleon is an HTML/XML template engine for `Go
<https://go.dev>`_. It uses the *page templates* language.

This is the Go port of the original Python package. Templates are
compiled in-process; the library implements the TAL, METAL and i18n
attribute languages, the TALES expression types (``python``,
``string``, ``not``, ``exists``, ``structure`` and ``load``),
``${...}`` interpolation and ``<?python ?>`` code blocks, along with
the Python 3.12 value and expression semantics that the template
language depends on.

Basic usage::

    package main

    import (
        "fmt"

        chameleon "github.com/malthe/chameleon"
    )

    func main() {
        tmpl, err := chameleon.NewPageTemplate(
            "<div>Hello, ${name}.</div>", chameleon.Options{})
        if err != nil {
            panic(err)
        }
        out, err := tmpl.Render(chameleon.Var{Name: "name", Value: chameleon.String("world")})
        fmt.Println(out, err)
    }

Visit the `documentation <https://chameleon.readthedocs.io/en/latest/>`_
for more information.

License and Copyright
---------------------

This software is made available as-is under a BSD-like license [1]_
(see included copyright notice).


Notes
-----

.. [1] This software is licensed under the `Repoze
       <http://repoze.org/license.html>`_ license.
