#!/usr/bin/env python3
# -*- coding: utf-8 -*-
r"""
Development helper: generate task lines for `internal/devcheck` and
`tools/devcheck_ref.py`.  Usage:

    python3 tools/gen_cases.py walker  > /tmp/cases.txt
    python3 tools/gen_cases.py text    > /tmp/cases.txt
    python3 tools/gen_cases.py encode  > /tmp/cases.txt
"""

import base64
import itertools
import random
import sys


def b64(s):
    return base64.b64encode(s.encode('utf-8')).decode('ascii')


def case(cmd, fields, payload):
    return '%s|%s|%s' % (cmd, '|'.join(str(f) for f in fields), b64(payload))


SNIPPETS = [
    r'',
    r'Hello world',
    r'\textbf{Hi there!} Here is \emph{a list}:',
    '\\begin{enumerate}[label=(i)]\n\\item One\n\\item Two\n\\end{enumerate}\n',
    r'and $x$ is a variable.',
    r'$\alpha + \beta = \gamma$',
    r'$$ \int_0^1 f(x)\,dx $$',
    r'\[ a = b \]',
    r'\( a = b \)',
    r'a $b$$c$ d',
    r'$a$$b$',
    r'\begin{equation}a=b\end{equation}',
    r'\begin{align}a&=b\\c&=d\end{align}',
    r'\begin{align} A=0 \\ [C,D]=0 \end{align}',
    '% a comment\nnext line',
    '% comment\n\nnew paragraph',
    'text % comment at end',
    r'{nested {groups} here}',
    r'{one} {two}',
    r'\verb+hello world+',
    r'\verb|a|b',
    '\\begin{verbatim}\n  raw $text$ \\here\n\\end{verbatim}',
    r'\textbf {spaced arg}',
    r'\emph x',
    r'\&\%\$\#\_\{\}',
    r'a~b',
    r"``quoted'' --- dash -- en !` ?`",
    r'\"{o}\`e\^{\i}\c c\k a\H o',
    r'\'{e}\.a\d b\r c\u d\v e\=f\b g',
    r'caf\'e',
    r'\ss{} \aa \AA \o \O \L \l \i \j',
    r'\alpha\beta\Gamma\Delta\varepsilon\vartheta',
    r'\frac{1}{2} \nicefrac{3}{4}',
    r'\sqrt{2} \sqrt[3]{8}',
    r'\section{Title Here}',
    r'\section*{Starred}',
    r'\subsection{Sub}\subsubsection{Subsub}',
    r'\chapter{Chap}\part{Part}',
    r'\paragraph{Par}\subparagraph{Subpar}',
    r'\ref{eq:1} \eqref{eq:2} \cite{abc} \cite[p.~3]{abc}',
    r'\href{http://example.com}{Example}',
    r'\url{http://example.com}',
    r'\footnote{a note}',
    r'\footnote[2]{a note}',
    '\\begin{itemize}\n\\item a\n\\item b\n\\end{itemize}',
    '\\begin{enumerate}\n\\item[x] a\n\\item b\n\\end{enumerate}',
    r'\begin{center}centered\end{center}',
    r'\begin{figure}[h]\includegraphics{x.png}\end{figure}',
    r'\begin{tabular}{ccc}a&b&c\\d&e&f\end{tabular}',
    r'\begin{pmatrix}a&b\\c&d\end{pmatrix}',
    r'\begin{bmatrix}1&2&3\\4&5&6\end{bmatrix}',
    r'$\mathbf{A}\mathit{b}\mathbb{C}\mathcal{D}\mathfrak{E}\mathtt{f}\mathsf{g}$',
    r'\textcolor{red}{red text}',
    r'\colorbox{yellow}{box}\fcolorbox{a}{b}{c}',
    r'\title{T}\author{A}\date{D}\maketitle',
    r'\hspace{1cm}x\vspace{2mm}y',
    r'a\\b\\*c',
    r'\\[2mm]',
    r'\ket{0}\bra{1}\braket{a}{b}\ketbra{c}{d}',
    r'\texorpdfstring{math}{text}',
    r'\mbox{in box}\text{in text}',
    r'\ensuremath{\alpha}',
    r'\not=',
    r'\input{file}\include{other}',
    r'unknown \foobar macro',
    r'\begin{unknownenv}body\end{unknownenv}',
    r'x_1^2',
    r'a & b & c',
    r'\today',
    r'\hint{do it} \hinweis{so}',
    r'\exercise{Name}[opt]',
    r'\uebung{Name}',
    r'\id \Ident',
    r'\textasciitilde\textasciicircum\textdegree',
    r'\CYRA\cyra\textschwa',
    r'\overline{x}\underline{y}\widehat{z}',
    r'\xleftarrow{a}\xrightarrow[b]{c}',
    r'\newcommand{\x}[2][d]{#1#2}',
    r'\DeclareMathOperator*{\argmin}{arg\,min}',
    'line one\nline two\n\nparagraph two\n',
    '   leading space',
    'trailing space   ',
    'tab\there',
    'unicode: é à ü ñ 中文 α β',
    r'100\% of \$5 \& more',
    r'\begin{abstract}An abstract.\end{abstract}',
    r'\begin{theorem}[Name]Statement\end{theorem}',
    r'\begin{proof}Proof.\end{proof}',
    r'\label{x}\autoref{x}\cref{x}\Cref{x}',
    r'\citet{a}\citep[see][p.1]{b}\citeauthor*{c}',
]

MALFORMED = [
    r'{unclosed',
    r'unexpected }',
    r'\begin{env}no end',
    r'\end{env}',
    r'\begin{a}\end{b}',
    r'$unclosed math',
    r'\( unclosed',
    r'\[ unclosed',
    r'closing \) alone',
    r'closing \] alone',
    r'$a\)',
    r'\[a$',
    r'\verb',
    r'\verb+unterminated',
    r'\begin{verbatim}unterminated',
    r'\textbf',
    r'\textbf{',
    r'\frac{1}',
    r'\begin',
    r'\end',
    r'\begin{',
    r'\begin{}',
    r'\end{',
    '\\',
    r'\begin{equation}',
    r'{[}',
    r'[}',
    r'\section',
    r'\sqrt[',
    r'a{b{c',
]

ENCODE_STRINGS = [
    '',
    'simple ascii text',
    'À votre santé',
    'The length of samples #3 & #4 is 3μm',
    'maître',
    'é → α',
    'À votre santé: 乾杯',
    '100% of $5 & more',
    'a_b^c {d} \\e',
    'ärger über Ärger',
    'Ωμέγα',
    'ЯБЛОКО',
    'naïve coöperate',
    'x\u0301 combining',
    '\u2014 em dash \u2013 en dash',
    '\u00a0nbsp\u00a0',
    'tab\there\nnewline',
    '\u210f\u2113\u2200\u2203',
    '\u0152\u0153\u00c6\u00e6',
    '\u4e7e\u676f',
    '\U0001D400\U0001D41A',
    'a\u0000b',
    '\u001b escape',
    'Ĳĳŋ',
    '\u2212\u00b1\u2213',
    "\\'e already encoded",
    r'$x^2$ and \textbf{bold}',
    r'\^{\i}',
    'mixed \\alpha and α',
]


def walker_cases(out):
    for s in SNIPPETS + MALFORMED:
        for tolerant in (0, 1):
            out.append(case('nodes', [tolerant, 0, 0, '', '', '', 0, 0, ''], s))
        out.append(case('nodes', [1, 1, 0, '', '', '', 0, 0, ''], s))
        out.append(case('nodes', [0, 1, 0, '', '', '', 0, 0, ''], s))
        for maxnodes in (1, 2, 3):
            out.append(case('nodes', [1, 0, 0, '', '', '', maxnodes, 0, ''], s))
            out.append(case('nodes', [0, 0, 0, '', '', '', maxnodes, 0, ''], s))
        out.append(case('nodes', [0, 0, 0, '', '', '', 0, 1, '$'], s))
        out.append(case('nodes', [1, 0, 0, '', '', '', 0, 1, '$$'], s))
        out.append(case('tolatex', [1, 0], s))
        out.append(case('tolatex', [0, 0], s))
        out.append(case('verbatim', [1, 0], s))
        for pos in range(0, min(len(s) + 2, 12)):
            for env in (0, 1):
                out.append(case('token', [1, 0, pos, '', env, 0, ''], s))
                out.append(case('token', [0, 0, pos, '[]', env, 0, ''], s))
            out.append(case('token', [1, 0, pos, '[]<>', 1, 1, '$'], s))
            out.append(case('expr', [1, 0, pos, 0, ''], s))
            out.append(case('expr', [0, 0, pos, 0, ''], s))
            out.append(case('expr', [0, 1, pos, 0, ''], s))
            out.append(case('optarg', [1, 0, pos, 0, ''], s))
            out.append(case('optarg', [0, 0, pos, 0, ''], s))
            out.append(case('bracedgroup', [1, 0, pos, '{', 0, ''], s))
            out.append(case('bracedgroup', [0, 0, pos, '{', 0, ''], s))
            out.append(case('bracedgroup', [0, 0, pos, '[', 0, ''], s))
            out.append(case('bracedgroup', [0, 0, pos, '<>', 0, ''], s))
            out.append(case('environment', [1, 0, pos, '', 0, ''], s))
            out.append(case('environment', [0, 0, pos, '', 0, ''], s))
            out.append(case('linecol', [pos], s))
        out.append(case('nodes', [0, 0, 0, '}', '', '', 0, 0, ''], s))
        out.append(case('nodes', [1, 0, 0, '}', '', '', 0, 0, ''], s))
        out.append(case('nodes', [0, 0, 0, ']', '', '', 0, 0, ''], s))
        out.append(case('nodes', [0, 0, 0, '', 'equation', '', 0, 0, ''], s))
        out.append(case('nodes', [1, 0, 0, '', 'itemize', '', 0, 0, ''], s))
        out.append(case('nodes', [0, 0, 0, '', '', '$', 0, 1, '$'], s))
        out.append(case('nodes', [1, 0, 0, '', '', '$$', 0, 1, '$$'], s))
    out.append(case('specs', [], ''))

    custom_snippets = [
        r'\mymacro*[a]{b}[c]{d}',
        r'\mymacro{b}{d}',
        r'\mymacro {b} {d}',
        r'\mymacro [a]{b}',
        r'\mymacro\n[a]{b}'.replace(r'\n', '\n'),
        r'\mymacro',
        r'$\mymacro{a}{b}$',
        r'\inmath{x}\intext{y}\inherit{z}',
        r'$\inmath{x}\intext{y}\inherit{z}$',
        r'\myverb|raw $x$|',
        r'\myverb',
        '\\begin{myverbatim}raw $x$\\end{myverbatim}',
        '\\begin{myverbatim}unterminated',
        r'a!!{x}b@c@@[d]{e}',
        r'\begin{myenv}[a]{b}{c}x=y\end{myenv}',
        r'\begin{mytextenv}{b}x\end{mytextenv}',
        r'\unknownmacro{a}',
        r'\begin{unknownenv}[o]x\end{unknownenv}',
        r'\textbf{a}{b}',
        r'a~b``c',
    ]
    for s in custom_snippets:
        for variant in range(12):
            out.append(case('custom', [1, 0, variant], s))
            out.append(case('custom', [0, 0, variant], s))
    for variant in range(12):
        out.append(case('ctx', [variant], ''))


def text_cases(out):
    mathmodes = ['text', 'with-delimiters', 'verbatim', 'remove']
    spaces = ['', 'none', 'true', 'false', 'macros', 'based-on-source',
              'except-in-equations', 'on', 'off',
              'd:between-macro-and-chars=true,after-comment=true',
              'd:in-equations=based-on-source,between-latex-constructs=true']
    for s in SNIPPETS:
        for mm in mathmodes:
            out.append(case('l2t', [1, mm, 0, '', 0, 2, 0], s))
        for sp in spaces:
            out.append(case('l2t', [1, 'text', 0, sp, 0, 2, 0], s))
        out.append(case('l2t', [1, 'text', 1, '', 0, 2, 0], s))
        out.append(case('l2t', [1, 'text', 1, 'true', 0, 2, 0], s))
        out.append(case('l2t', [1, 'text', 0, '', 1, 2, 0], s))
        out.append(case('l2t', [1, 'text', 0, '', 1, 0, 0], s))
        out.append(case('l2t', [1, 'text', 0, '', 1, 5, 0], s))
        for fill in (20, 40, 80):
            out.append(case('l2t', [1, 'text', 0, '', 0, 2, fill], s))
        out.append(case('l2t', [0, 'text', 0, '', 0, 2, 0], s))
    for s in MALFORMED:
        out.append(case('l2t', [1, 'text', 0, '', 0, 2, 0], s))
        out.append(case('l2t', [0, 'text', 0, '', 0, 2, 0], s))
    out.append(case('l2tspecs', [], ''))


def encode_cases(out):
    protections = ['braces', 'braces-all', 'braces-almost-all',
                   'braces-after-macro', 'none']
    policies = ['keep', 'replace', 'ignore', 'fail', 'unihex']
    for s in ENCODE_STRINGS + SNIPPETS:
        for prot in protections:
            out.append(case('enc', [0, prot, 'keep'], s))
            out.append(case('enc', [1, prot, 'keep'], s))
        for pol in policies:
            out.append(case('enc', [0, 'braces', pol], s))
        out.append(case('encxml', [0, 'braces', 'keep'], s))
        out.append(case('encxml', [1, 'none', 'keep'], s))
        for flags in itertools.product((0, 1), repeat=4):
            out.append(case('utf8tolatex', list(flags), s))
        out.append(case('partial', [''], s))
        out.append(case('partial', [r'\${}^_&%'], s))
        out.append(case('partial', [r'\$'], s))
    for cp in range(0, 0x3000):
        out.append(case('uni2latex', ['%04X' % cp], ''))
    for cp in range(0, 0x11000, 7):
        if 0xD800 <= cp < 0xE000:
            continue
        out.append(case('enc', [0, 'braces', 'keep'], chr(cp)))
        out.append(case('encxml', [0, 'braces', 'keep'], chr(cp)))


CUSTOM_TEXT_SNIPPETS = [
    r'\mymacro{x}',
    r'\mymacro{a b}',
    r'\mymacro',
    r'\mytwo{a}{b}',
    r'\mytwo{a}',
    r'\mynone',
    r'\mynone x',
    r'a!!b',
    r'\begin{myenv}{arg}body\end{myenv}',
    r'\begin{mytextenv}{arg}body\end{mytextenv}',
    r'\mymacro{\textbf{x}}',
    r'$\mymacro{x}$',
]

ENCRULE_STRINGS = [
    'a café & more',
    'ABC and DEF...',
    'x1 y2 z3',
    'a-b c-d',
    'ZZ top',
    'Hello, World!',
    'é à ü',
    '乾杯',
    '100% of $5',
    'MIXED Case ABC',
    '',
    'x',
]


def extra_cases(out):
    for s in CUSTOM_TEXT_SNIPPETS:
        for variant in range(18):
            out.append(case('customl2t', [variant], s))
    for s in ENCRULE_STRINGS:
        for variant in range(18):
            out.append(case('encrule', [variant], s))
    for s in SNIPPETS:
        out.append(case('pipeline', [], s))
    out.append(case('pipeline', [], '\n'.join(SNIPPETS)))
    for style in ('bold', 'italic', 'bold-italic', 'script', 'bold-script',
                  'fraktur', 'doublestruck', 'bold-fraktur', 'sans',
                  'sans-bold', 'sans-italic', 'sans-bold-italic', 'monospace',
                  'bogus'):
        out.append(case('mathstyle', [style],
                        'ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123é'))
    for width in (10, 20, 40, 72):
        for col in (0, 1, 5, 15):
            for text in ('hello world ' * 10, '  leading', 'trailing  ',
                         'a\n\nb', '\n\nx\n\n', 'short', '', '   ',
                         'one two three four five six seven eight nine ten'):
                out.append(case('fillcol', [width, col], text))


FUZZ_ATOMS = [
    'a', 'b', ' ', '  ', '\n', '\n\n', '\t', '{', '}', '[', ']', '$', '$$',
    '\\[', '\\]', '\\(', '\\)', '%', '%c\n', '&', '~', '``', "''", '--', '---',
    '!`', '?`', '\\', '\\\\', '\\textbf', '\\emph', '\\x', '\\X ', '\\begin',
    '\\end', '\\begin{a}', '\\end{a}', '\\begin{equation}', '\\end{equation}',
    '\\verb', '\\verb+x+', '\\begin{verbatim}', '\\end{verbatim}', '*', '_',
    '^', '\\&', '\\item', '\\section', '\\frac', '\\sqrt', 'é', 'α', '\\,',
    '\\"', '\\=',
]


def fuzz_cases(out):
    for i in range(6000):
        n = random.randint(1, 10)
        s = ''.join(random.choice(FUZZ_ATOMS) for _ in range(n))
        for tolerant in (0, 1):
            out.append(case('nodes', [tolerant, 0, 0, '', '', '', 0, 0, ''], s))
        out.append(case('nodes', [1, 1, 0, '', '', '', 0, 0, ''], s))
        out.append(case('tolatex', [1, 0], s))
        out.append(case('verbatim', [1, 0], s))
        pos = random.randint(0, max(0, len(s)))
        out.append(case('token', [1, 0, pos, '', 1, 0, ''], s))
        out.append(case('token', [0, 0, pos, '[]', 1, 0, ''], s))
        out.append(case('expr', [1, 0, pos, 0, ''], s))
        out.append(case('optarg', [1, 0, pos, 0, ''], s))
        out.append(case('bracedgroup', [1, 0, pos, '{', 0, ''], s))
        out.append(case('environment', [1, 0, pos, '', 0, ''], s))
        out.append(case('nodes', [0, 0, 0, '}', '', '', 0, 0, ''], s))
        out.append(case('l2t', [1, 'text', 0, '', 0, 2, 0], s))
        out.append(case('l2t', [1, 'verbatim', 1, 'true', 1, 2, 0], s))
        out.append(case('l2t', [1, 'with-delimiters', 0, 'macros', 0, 2, 40], s))
        out.append(case('enc', [0, 'braces', 'keep'], s))
        out.append(case('partial', [''], s))


def main():
    which = sys.argv[1] if len(sys.argv) > 1 else 'walker'
    random.seed(1234)
    out = []
    if which == 'walker':
        walker_cases(out)
    elif which == 'text':
        text_cases(out)
    elif which == 'encode':
        encode_cases(out)
    elif which == 'fuzz':
        fuzz_cases(out)
    elif which == 'extra':
        extra_cases(out)
    else:
        raise SystemExit('unknown case set: %s' % which)
    sys.stdout.write('\n'.join(out) + '\n')


if __name__ == '__main__':
    main()
