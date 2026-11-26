.. rst-class:: hide-header

Jinja
=====

.. image:: _static/jinja-name.svg
    :align: center
    :height: 200px

Jinja is a fast, expressive, extensible templating engine. Special
placeholders in the template allow writing code similar to Python
syntax. Then the template is passed data to render the final document.

.. note::

    This repository holds the Go implementation of Jinja, the module
    ``github.com/pallets/jinja``. The pages below describe the template
    language, which is unchanged, and the Python API they were written
    for; the Go API that replaces it is described in ``README.md`` and in
    the doc comments of the package.

.. toctree::
    :maxdepth: 2
    :caption: Contents:

    intro
    api
    sandbox
    nativetypes
    templates
    extensions
    integration
    switching
    tricks
    faq
    license
    changes
