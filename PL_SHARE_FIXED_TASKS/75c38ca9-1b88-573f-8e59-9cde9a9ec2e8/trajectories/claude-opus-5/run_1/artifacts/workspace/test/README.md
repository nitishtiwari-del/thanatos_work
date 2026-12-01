This directory holds test suite. There are a number of test sets, each in its own directory:

- **tm-cases**: Cases I wrote while writing markdown2. Many of these are
  very small bits of text testing a specific part of the Markdown syntax.
- **markdowntest-cases**: The test cases from the
  [MarkdownTest_1.0.zip package announce on the markdown-discuss list](http://six.pairlist.net/pipermail/markdown-discuss/2004-December/000909.html).
- **php-markdown-cases**: Test cases included in the MDTest package
  [announce on markdow-discuss in July 2007](http://six.pairlist.net/pipermail/markdown-discuss/2007-July/000674.html).
- **php-markdown-extra-cases**: Test cases included in the MDTest package
  (same as above) testing extra Markdown syntax that only PHP Markdown implements.


# Running the cases

The cases are run by `TestCases` in `cases_test.go` at the top of the
repository:

    go test ./...

To run one set, or one case, use the subtest names:

    go test -run 'TestCases/tm-cases' .
    go test -run 'TestCases/tm-cases/auto_link' .

Each case is a `.text` file (the input) with a matching `.html` file (the
expected output). These optional files sit next to them:

- `NAME.opts`: the conversion options, as a Python literal (the form the
  original test suite used).
- `NAME.tags`: whitespace separated tags. Cases tagged `knownfailure` are
  skipped -- for example the `php-markdown-extra-cases` mostly fail because
  markdown2 does not implement those additions to the Markdown syntax. Cases
  tagged `pygments`, `wavedrom`, `latex2mathml` or `emoji` are skipped too:
  they exercise behaviour the original only had when those optional Python
  packages were installed.
- `NAME.toc_html`: the expected table of contents of the "toc" extra.
- `NAME.metadata`: the expected metadata, as JSON.

`Markdown.pl` and `markdown.php` are the reference implementations the cases
came from; they are kept for comparison by hand.
