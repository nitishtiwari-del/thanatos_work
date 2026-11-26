[Python-Markdown][]
===================

[![Build Status][build-button]][build]
[![Latest Version][mdversion-button]][md-crates]
[![BSD License][bsdlicense-button]][bsdlicense]
[![Code of Conduct][codeofconduct-button]][Code of Conduct]

[build-button]: https://github.com/Python-Markdown/markdown/actions/workflows/ci.yml/badge.svg
[build]: https://github.com/Python-Markdown/markdown/actions/workflows/ci.yml
[mdversion-button]: https://img.shields.io/crates/v/markdown.svg
[md-crates]: https://crates.io/crates/markdown
[bsdlicense-button]: https://img.shields.io/badge/license-BSD-yellow.svg
[bsdlicense]: https://opensource.org/licenses/BSD-3-Clause
[codeofconduct-button]: https://img.shields.io/badge/code%20of%20conduct-contributor%20covenant-green.svg?style=flat-square
[Code of Conduct]: https://github.com/Python-Markdown/markdown/blob/master/CODE_OF_CONDUCT.md

This is a Rust implementation of John Gruber's [Markdown][], ported from
Python-Markdown and behaving exactly like it. It is almost completely compliant
with the reference implementation, though there are a few known issues. See
[Features][] for information on what exactly is supported and what is not.
Additional features are supported by the [Available Extensions][].

[Python-Markdown]: https://Python-Markdown.github.io/
[Markdown]: https://daringfireball.net/projects/markdown/
[Features]: https://Python-Markdown.github.io#Features
[Available Extensions]: https://Python-Markdown.github.io/extensions

Documentation
-------------

Install the command line program:

```bash
cargo install markdown
markdown --help
```

Or use the library:

```rust
use markdown::core::Options;

let html = markdown::markdown("*hello*", &Options::default()).unwrap();
```

For more advanced [installation] and [usage] documentation, see the `docs/`
directory of the distribution or the project website at
<https://Python-Markdown.github.io/>.

The `docs/` directory describes the Python library, whose behaviour this port
reproduces; the names it uses map onto the modules under `src/`.

[installation]: https://python-markdown.github.io/install/
[usage]: https://python-markdown.github.io/reference/

See the change log at <https://python-markdown.github.io/changelog/>.

Support
-------

You may report bugs, ask for help, and discuss various other issues on the [bug tracker][].

[bug tracker]: https://github.com/Python-Markdown/markdown/issues

Code of Conduct
---------------

Everyone interacting in the Python-Markdown project's code bases, issue trackers,
and mailing lists is expected to follow the [Code of Conduct].
