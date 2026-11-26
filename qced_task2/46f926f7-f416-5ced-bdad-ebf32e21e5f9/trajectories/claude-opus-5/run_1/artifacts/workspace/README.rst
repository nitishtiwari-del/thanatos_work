pylatexenc
==========

Simple LaTeX parser providing latex-to-unicode and unicode-to-latex conversion,
as a Go module.

.. image:: https://img.shields.io/github/license/phfaist/pylatexenc.svg?style=flat
   :target: https://github.com/phfaist/pylatexenc/blob/master/LICENSE.txt

This repository holds the Go port of pylatexenc 2.11.  The module path is
``github.com/phfaist/pylatexenc`` and it has no dependencies outside the Go
standard library::

    go get github.com/phfaist/pylatexenc

The port follows the Python package closely: classes, methods and keyword
arguments map mechanically onto Go types, methods and options structs, every
exception becomes a returned ``error``, and positions and lengths count Unicode
code points exactly like indices into a Python string.


Unicode Text to LaTeX code
--------------------------

The ``latexencode`` package converts a unicode string into LaTeX text and escape
sequences.  It recognizes accented characters and most math symbols, and a
number of options let you alter how it behaves::

    import "github.com/phfaist/pylatexenc/latexencode"

    out, err := latexencode.UnicodeToLatex("À votre santé",
        latexencode.DefaultOptions())
    // out is `\`A votre sant\'e`

Use ``UnicodeToLatexEncoder`` if you convert many strings with the same options,
and ``PartialLatexToLatexEncoder`` to encode a string that already contains some
LaTeX constructs you want to keep.


Parsing LaTeX code & converting to plain text (unicode)
-------------------------------------------------------

The ``latexwalker`` package parses the LaTeX structure of given LaTeX code and
returns a logical structure of nodes, which can then be used to produce output
in another format such as plain text.  This is not a replacement for a full
(La)TeX engine; rather, it provides a way to parse a chunk of LaTeX code as
mark-up code.  The argument parsers and the macro, environment and "latex
specials" specifications live in the same package.

The ``latex2text`` package builds on top of ``latexwalker`` and converts given
LaTeX code to plain text with unicode characters::

    import (
        "github.com/phfaist/pylatexenc/latex2text"
        "github.com/phfaist/pylatexenc/latexwalker"
    )

    text, err := latex2text.LatexToText(`\textbf{caf\"e} $\alpha$`,
        latex2text.DefaultOptions(), latexwalker.DefaultOptions())
    // text is "cafë α"


Documentation
-------------

Every exported declaration carries a doc comment; use ``go doc`` to read it.
The documentation of the Python package that this module reproduces is available
at https://pylatexenc.readthedocs.io/.


Development
-----------

``tools/`` holds the generators that produce the data tables of the module
(``internal/pydata``, the default specification tables and the
Unicode-to-LaTeX maps) from the Python package, plus ``devcheck_ref.py``, the
Python reference of the ``internal/devcheck`` program.  The two accept the same
task lines and print the same rendering of the result, so that their outputs can
be diffed to check the port against the original.  None of this is needed at run
time: the module computes everything from its own code and tables.


License
-------

See LICENSE.txt (MIT License).

NOTE: See copyright notice and license information for file
``tools/unicode.xml`` provided in ``tools/unicode.xml.LICENSE``.  (The file
``tools/unicode.xml`` was downloaded from
https://www.w3.org/2003/entities/2007xml/unicode.xml as linked from
https://www.w3.org/TR/xml-entity-names/#source.)
