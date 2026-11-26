Chameleon
=========

.. image:: https://img.shields.io/github/actions/workflow/status/malthe/chameleon/main.yml
   :alt: GitHub Actions Workflow Status

Chameleon is an HTML/XML template engine for `Go
<https://go.dev>`_. It uses the *page templates* language.

This is a Go port of the original Python implementation; it renders the
same templates, with the same expression language, and computes
everything itself: no Python interpreter is involved.

Install it with::

  go get github.com/malthe/chameleon

Use it like this::

  package main

  import (
      "fmt"

      chameleon "github.com/malthe/chameleon"
  )

  func main() {
      template, err := chameleon.NewPageTemplate(
          "<div>Hello, ${name}.</div>", chameleon.Options{})
      if err != nil {
          panic(err)
      }

      output, err := template.Render(
          chameleon.Var{Name: "name", Value: chameleon.String("world")})
      if err != nil {
          panic(err)
      }

      fmt.Println(output)
  }

Template variables are Python values, built with the constructors of this
package (``None``, ``Bool``, ``Int``, ``BigInt``, ``Float``, ``String``,
``Bytes``, ``List``, ``Tuple``, ``Set``, ``NewDict``, ``Func`` and
``Object``). Expressions, ``${...}`` interpolation and ``<?python ?>``
code blocks are evaluated with Python 3.12 semantics.

Visit the `documentation <https://chameleon.readthedocs.io/en/latest/>`_
for the template language reference.

License and Copyright
---------------------

This software is made available as-is under a BSD-like license [1]_
(see included copyright notice).


Notes
-----

.. [1] This software is licensed under the `Repoze
       <http://repoze.org/license.html>`_ license.
