#!/usr/bin/env python3
# -*- coding: utf-8 -*-
r"""
Development helper: the Python reference for the `internal/devcheck` Go
program.  Both read the same task lines from standard input and print the same
rendering of the result, so that the two outputs can be diffed to check the Go
port against the original package.

A task line is `command|field|field|...|base64-payload`; see the `handle`
function below for the fields of each command.
"""

import base64
import re
import sys

from pylatexenc import latexwalker, latex2text, latexencode
from pylatexenc import macrospec


# ---------------------------------------------------------------- rendering


def ps_fields(node):
    ps = node.parsing_state
    if ps is None:
        return "mm=False,mmd=''"
    return 'mm=%s,mmd=%s' % (ps.in_math_mode, repr(ps.math_mode_delimiter or ''))


def render_delims(d):
    return '(%s,%s)' % (repr(d[0] or ''), repr(d[1] or ''))


def render_argd(argd):
    if argd is None:
        return 'None'
    verbatim = 'None'
    if isinstance(argd, macrospec.ParsedVerbatimArgs):
        verbatim = 'Verbatim(text=%s,delims=%s)' % (
            repr(argd.verbatim_text),
            render_delims(argd.verbatim_delimiters or ('', '')),
        )
    return 'Argd(argspec=%s,argnlist=%s,verbatim=%s)' % (
        repr(argd.argspec if argd.argspec is not None else ''),
        render_nodelist(argd.argnlist),
        verbatim,
    )


def render_nodelist(nodelist):
    if nodelist is None:
        return 'nil'
    return '[' + ','.join(render_node(n) for n in nodelist) + ']'


def render_node(n):
    if n is None:
        return 'None'
    common = 'pos=%d,len=%d,%s' % (n.pos, n.len, ps_fields(n))
    if n.isNodeType(latexwalker.LatexCharsNode):
        return 'Chars(%s,chars=%s)' % (common, repr(n.chars))
    if n.isNodeType(latexwalker.LatexGroupNode):
        return 'Group(%s,delims=%s,nodelist=%s)' % (
            common, render_delims(n.delimiters), render_nodelist(n.nodelist))
    if n.isNodeType(latexwalker.LatexCommentNode):
        return 'Comment(%s,comment=%s,postspace=%s)' % (
            common, repr(n.comment), repr(n.comment_post_space))
    if n.isNodeType(latexwalker.LatexMacroNode):
        return 'Macro(%s,name=%s,postspace=%s,argd=%s,optarg=%s,args=%s)' % (
            common, repr(n.macroname), repr(n.macro_post_space),
            render_argd(n.nodeargd), render_node(n.nodeoptarg),
            render_nodelist(n.nodeargs))
    if n.isNodeType(latexwalker.LatexEnvironmentNode):
        return 'Env(%s,name=%s,argd=%s,optargs=%s,args=%s,nodelist=%s)' % (
            common, repr(n.environmentname), render_argd(n.nodeargd),
            render_nodelist(n.optargs), render_nodelist(n.args),
            render_nodelist(n.nodelist))
    if n.isNodeType(latexwalker.LatexSpecialsNode):
        return 'Specials(%s,chars=%s,argd=%s)' % (
            common, repr(n.specials_chars), render_argd(n.nodeargd))
    if n.isNodeType(latexwalker.LatexMathNode):
        return 'Math(%s,displaytype=%s,delims=%s,nodelist=%s)' % (
            common, repr(n.displaytype), render_delims(n.delimiters),
            render_nodelist(n.nodelist))
    return 'Unknown()'


def render_token(t):
    arg = t.arg
    specials = 'None'
    if t.tok == 'specials':
        arg = t.arg.specials_chars
        specials = repr(t.arg.specials_chars)
    return ('Token(tok=%s,arg=%s,specials=%s,pos=%d,len=%d,pre=%s,post=%s)'
            % (repr(t.tok), repr(arg), specials, t.pos, t.len,
               repr(t.pre_space), repr(t.post_space)))


def render_error(e):
    if isinstance(e, latexwalker.LatexWalkerParseError):
        name = 'ParseError'
    elif isinstance(e, latexwalker.LatexWalkerEndOfStream):
        name = 'EndOfStream'
    elif isinstance(e, latexwalker.LatexWalkerError):
        name = 'Error'
    else:
        name = type(e).__name__
    return 'ERR %s %s' % (name, repr(str(e)))


# ---------------------------------------------------------------- commands


def parse_brace_chars(spec):
    if not spec:
        return None
    return [(spec[i], spec[i + 1]) for i in range(0, len(spec), 2)]


def make_walker(fields, payload):
    return latexwalker.LatexWalker(
        payload,
        tolerant_parsing=(fields[0] == '1'),
        strict_braces=(fields[1] == '1'),
    )


def make_ps(w, inmath, mmd):
    return w.make_parsing_state(in_math_mode=(inmath == '1'),
                                math_mode_delimiter=(mmd if mmd else None))


def decode_strict_spaces(spec):
    if spec == '':
        return False
    if spec == 'none':
        return None
    if spec == 'true':
        return True
    if spec == 'false':
        return False
    if spec.startswith('d:'):
        d = {}
        for item in spec[2:].split(','):
            if not item:
                continue
            k, v = item.split('=')
            d[k] = {'true': True, 'false': False, 'none': None}.get(v, v)
        return d
    return spec


def handle(cmd, fields, payload):
    if cmd == 'nodes':
        # tolerant|strict|pos|stopbrace|stopenv|stopmath|maxnodes|inmath|mmd
        w = make_walker(fields, payload)
        ps = make_ps(w, fields[7], fields[8])
        kwargs = {}
        if fields[3]:
            kwargs['stop_upon_closing_brace'] = fields[3]
        if fields[4]:
            kwargs['stop_upon_end_environment'] = fields[4]
        if fields[5]:
            kwargs['stop_upon_closing_mathmode'] = fields[5]
        if fields[6] and int(fields[6]):
            kwargs['read_max_nodes'] = int(fields[6])
        nodelist, pos, len_ = w.get_latex_nodes(int(fields[2]),
                                                parsing_state=ps, **kwargs)
        return '%s pos=%d len=%d' % (render_nodelist(nodelist), pos, len_)

    if cmd == 'token':
        # tolerant|strict|pos|bracechars|environments|inmath|mmd
        w = make_walker(fields, payload)
        ps = make_ps(w, fields[5], fields[6])
        t = w.get_token(int(fields[2]),
                        include_brace_chars=parse_brace_chars(fields[3]),
                        environments=(fields[4] == '1'),
                        parsing_state=ps)
        return render_token(t)

    if cmd == 'expr':
        w = make_walker(fields, payload)
        ps = make_ps(w, fields[3], fields[4])
        n, pos, len_ = w.get_latex_expression(int(fields[2]), parsing_state=ps)
        return '%s pos=%d len=%d' % (render_node(n), pos, len_)

    if cmd == 'optarg':
        w = make_walker(fields, payload)
        ps = make_ps(w, fields[3], fields[4])
        r = w.get_latex_maybe_optional_arg(int(fields[2]), parsing_state=ps)
        if r is None:
            return 'None'
        n, pos, len_ = r
        return '%s pos=%d len=%d' % (render_node(n), pos, len_)

    if cmd == 'bracedgroup':
        w = make_walker(fields, payload)
        ps = make_ps(w, fields[4], fields[5])
        bt = fields[3]
        if len(bt) == 2:
            bt = (bt[0], bt[1])
        n, pos, len_ = w.get_latex_braced_group(int(fields[2]), brace_type=bt,
                                                parsing_state=ps)
        return '%s pos=%d len=%d' % (render_node(n), pos, len_)

    if cmd == 'environment':
        w = make_walker(fields, payload)
        ps = make_ps(w, fields[4], fields[5])
        n, pos, len_ = w.get_latex_environment(
            int(fields[2]),
            environmentname=(fields[3] if fields[3] else None),
            parsing_state=ps)
        return '%s pos=%d len=%d' % (render_node(n), pos, len_)

    if cmd == 'linecol':
        w = latexwalker.LatexWalker(payload)
        lineno, colno = w.pos_to_lineno_colno(int(fields[0]))
        return 'lineno=%d colno=%d' % (lineno, colno)

    if cmd == 'tolatex':
        w = make_walker(fields, payload)
        nodelist = w.get_latex_nodes()[0]
        return repr(latexwalker.nodelist_to_latex(nodelist))

    if cmd == 'verbatim':
        w = make_walker(fields, payload)
        nodelist = w.get_latex_nodes()[0]
        return repr(''.join(n.latex_verbatim() for n in nodelist))

    if cmd == 'specs':
        db = latexwalker.get_default_latex_context_db()
        out = [','.join(db.categories())]
        for m in db.iter_macro_specs():
            out.append(repr(m))
        for e in db.iter_environment_specs():
            out.append(repr(e))
        for s in db.iter_specials_specs():
            out.append(repr(s))
        return '~'.join(out)

    if cmd == 'custom':
        # tolerant|strict|variant
        w = latexwalker.LatexWalker(
            payload,
            latex_context=custom_context(int(fields[2])),
            tolerant_parsing=(fields[0] == '1'),
            strict_braces=(fields[1] == '1'))
        nodelist, pos, len_ = w.get_latex_nodes()
        return '%s pos=%d len=%d' % (render_nodelist(nodelist), pos, len_)

    if cmd == 'ctx':
        return ctx_report(int(fields[0]))

    if cmd == 'l2tspecs':
        db = latex2text.get_default_latex_context_db()
        out = [','.join(db.categories())]
        for m in db.iter_macro_specs():
            out.append('M:%s:%s:%s' % (m.macroname, render_repl(m.simplify_repl),
                                       m.discard))
        for e in db.iter_environment_specs():
            out.append('E:%s:%s:%s' % (e.environmentname,
                                       render_repl(e.simplify_repl), e.discard))
        for s in db.iter_specials_specs():
            out.append('S:%s:%s' % (s.specials_chars, render_repl(s.simplify_repl)))
        return '~'.join(out)

    if cmd == 'l2t':
        # tolerant|mathmode|keepcomments|strictspaces|keepbraced|minlen|filltext
        l2t = latex2text.LatexNodes2Text(
            math_mode=fields[1],
            keep_comments=(fields[2] == '1'),
            strict_latex_spaces=decode_strict_spaces(fields[3]),
            keep_braced_groups=(fields[4] == '1'),
            keep_braced_groups_minlen=int(fields[5]),
            fill_text=(int(fields[6]) if fields[6] else None),
        )
        return repr(l2t.latex_to_text(payload, tolerant_parsing=(fields[0] == '1')))

    if cmd == 'mathstyle':
        return repr(latex2text.fmt_math_text_style(payload, fields[0]))

    if cmd == 'fillcol':
        l2t = latex2text.LatexNodes2Text(fill_text=int(fields[0]))
        return repr(l2t.do_fill_text(payload, textcol=int(fields[1])))

    if cmd == 'enc':
        # nonasciionly|protection|unknownpolicy
        u = latexencode.UnicodeToLatexEncoder(
            non_ascii_only=(fields[0] == '1'),
            replacement_latex_protection=fields[1],
            unknown_char_policy=fields[2],
            unknown_char_warning=False,
        )
        return repr(u.unicode_to_latex(payload))

    if cmd == 'encxml':
        u = latexencode.UnicodeToLatexEncoder(
            conversion_rules=['unicode-xml'],
            non_ascii_only=(fields[0] == '1'),
            replacement_latex_protection=fields[1],
            unknown_char_policy=fields[2],
            unknown_char_warning=False,
        )
        return repr(u.unicode_to_latex(payload))

    if cmd == 'utf8tolatex':
        return repr(latexencode.utf8tolatex(
            payload,
            non_ascii_only=(fields[0] == '1'),
            brackets=(fields[1] == '1'),
            substitute_bad_chars=(fields[2] == '1'),
            fail_bad_chars=(fields[3] == '1'),
        ))

    if cmd == 'partial':
        u = latexencode.PartialLatexToLatexEncoder(
            keep_latex_chars=(fields[0] if fields[0] else r'\${}^_'),
            unknown_char_warning=False,
        )
        return repr(u.unicode_to_latex(payload))

    if cmd == 'uni2latex':
        d = latexencode.get_builtin_uni2latex_dict()
        return repr(d.get(int(fields[0], 16), None))

    if cmd == 'encrule':
        u = latexencode.UnicodeToLatexEncoder(
            unknown_char_warning=False, **enc_rule_options(int(fields[0])))
        return repr(u.unicode_to_latex(payload))

    if cmd == 'customl2t':
        lw_ctx, l2t_ctx = custom_text_context(int(fields[0]))
        l2t = latex2text.LatexNodes2Text(latex_context=l2t_ctx)
        w = latexwalker.LatexWalker(payload, latex_context=lw_ctx,
                                    tolerant_parsing=True)
        return repr(l2t.nodelist_to_text(w.get_latex_nodes()[0]))

    if cmd == 'pipeline':
        return pipeline_report(payload)

    raise ValueError('unknown command: %s' % cmd)


_ACRONYM_RE = re.compile(r'[A-Z]{2,}')


def _callable_rule(s, pos):
    m = _ACRONYM_RE.match(s, pos)
    if m is not None:
        return (m.end() - m.start(), '{' + m.group() + '}')
    if s.startswith('...', pos):
        return (3, r'\ldots')
    return None


def _callable_rule_u2lobj(s, pos, u2lobj):
    if s[pos] == 'Z':
        return (1, '[%s]' % u2lobj.non_ascii_only)
    return None


def enc_rule_options(variant):
    R = latexencode.UnicodeToLatexConversionRule
    if variant == 0:
        return dict(conversion_rules=[
            R(rule_type=latexencode.RULE_DICT,
              rule={ord('a'): '[A]', 0x00e9: r"\'e", ord('&'): r'\&'}),
            'defaults'])
    if variant == 1:
        return dict(conversion_rules=[
            R(rule_type=latexencode.RULE_REGEX, rule=[
                (re.compile(r'[A-Z]{2,}'), r'{\g<0>}'),
                (re.compile(r'\.\.\.'), r'\\ldots'),
            ]),
            'defaults'])
    if variant == 2:
        return dict(conversion_rules=[
            R(rule_type=latexencode.RULE_CALLABLE, rule=_callable_rule),
            'defaults'])
    if variant == 3:
        return dict(conversion_rules=[
            R(rule_type=latexencode.RULE_REGEX, rule=[
                (re.compile(r'([a-z])([0-9])'), lambda m: '<%s|%s>' % (m.group(2), m.group(1))),
            ]),
            'defaults'])
    if variant == 4:
        return dict(conversion_rules=[
            R(rule_type=latexencode.RULE_DICT, rule={0x00e9: r"\'e"},
              replacement_latex_protection='none'),
            R(rule_type=latexencode.RULE_DICT, rule={0x00e0: r"\`a"},
              replacement_latex_protection='braces-all'),
            'defaults'])
    if variant == 5:
        return dict(conversion_rules=[
            R(rule_type=latexencode.RULE_DICT, rule={0x00e9: r"\'e"},
              replacement_latex_protection='bogus'),
            'defaults'])
    if variant == 6:
        return dict(conversion_rules=[])
    if variant == 7:
        return dict(conversion_rules=[
            R(rule_type=latexencode.RULE_DICT, rule={ord('x'): 'XX'})])
    if variant == 8:
        return dict(conversion_rules=[
            R(rule_type=latexencode.RULE_REGEX, rule=[
                (re.compile(r'(?P<first>[a-z])-(?P<second>[a-z])'),
                 r'\g<second>\g<first>\n\t'),
            ]),
            'defaults'])
    if variant == 9:
        return dict(conversion_rules=['nope'])
    if variant == 10:
        return dict(conversion_rules=[R(rule_type=17, rule={})])
    if variant == 11:
        return dict(unknown_char_policy=lambda ch: '<%04X>' % ord(ch))
    if variant == 12:
        return dict(replacement_latex_protection=lambda repl: '[[' + repl + ']]')
    if variant == 13:
        return dict(conversion_rules=[
            R(rule_type=latexencode.RULE_CALLABLE, rule=_callable_rule_u2lobj),
            'defaults'])
    if variant == 14:
        return dict(unknown_char_policy='bogus')
    if variant == 15:
        return dict(replacement_latex_protection='bogus')
    if variant == 16:
        return dict(conversion_rules=[
            R(rule_type=latexencode.RULE_REGEX, rule=[
                (re.compile(r'[A-Z]+'), r'{\1}'),
            ]),
            'defaults'])
    if variant == 17:
        return dict(conversion_rules=[
            R(rule_type=latexencode.RULE_REGEX, rule=[
                (re.compile(r'[A-Z]+'), r'\q'),
            ]),
            'defaults'])
    return {}


def custom_text_context(variant):
    MTS = latex2text.MacroTextSpec
    ETS = latex2text.EnvironmentTextSpec
    STS = latex2text.SpecialsTextSpec
    MS = macrospec.MacroSpec
    ES = macrospec.EnvironmentSpec
    SS = macrospec.SpecialsSpec
    SAP = macrospec.MacroStandardArgsParser

    lw = latexwalker.get_default_latex_context_db()
    lw.add_context_category('custom', macros=[
        MS('mymacro', args_parser=SAP('{')),
        MS('mytwo', args_parser=SAP('{{')),
        MS('mynone', args_parser=SAP('')),
    ], environments=[
        ES('myenv', args_parser=SAP('{')),
    ], specials=[
        SS('!!', args_parser=None),
    ], prepend=True)

    l2t = latex2text.get_default_latex_context_db()
    specs_by_variant = {
        0: ([MTS('mymacro', simplify_repl='<%s>')], [], []),
        1: ([MTS('mytwo', simplify_repl='%(1)s-%(2)s')], [], []),
        2: ([MTS('mytwo', simplify_repl='%s and %s')], [], []),
        3: ([MTS('mymacro', simplify_repl='%(3)s')], [], []),
        4: ([MTS('mynone', simplify_repl='%s')], [], []),
        5: ([MTS('mynone', simplify_repl='%')], [], []),
        6: ([MTS('mynone', simplify_repl='100%% sure')], [], []),
        7: ([MTS('mymacro', simplify_repl=lambda n, l2tobj:
                 'F<' + l2tobj.node_arg_to_text(n, 0) + '>')], [], []),
        8: ([MTS('mymacro', simplify_repl=lambda n: '')], [], []),
        9: ([], [ETS('myenv', simplify_repl='[%s]'),
                 ETS('mytextenv', simplify_repl='<%(1)s|%(body)s>')], []),
        10: ([], [], [STS('!!', simplify_repl='BANG')]),
        11: ([], [], [STS('!!', simplify_repl=None)]),
        12: ([MTS('mymacro', simplify_repl='%d')], [], []),
        13: ([MTS('mymacro', simplify_repl='%r')], [], []),
        14: ([MTS('mymacro', discard=False)], [], []),
        15: ([MTS('mymacro', discard=True)], [], []),
        16: ([], [ETS('myenv', simplify_repl='<%(1)s|%(body)s>')], []),
        17: ([MTS('mytwo', simplify_repl='%(2)s/%(1)s')], [], []),
    }
    macros, envs, specials = specs_by_variant.get(variant, ([], [], []))
    if variant == 9 or variant == 16:
        lw.add_context_category('custom2', environments=[
            ES('mytextenv', args_parser=SAP('{')),
        ], prepend=True)
    l2t.add_context_category('custom', macros=macros, environments=envs,
                             specials=specials, prepend=True)
    return lw, l2t


def pipeline_report(payload):
    out = []
    w = latexwalker.LatexWalker(payload, tolerant_parsing=True)
    nodelist = w.get_latex_nodes()[0]
    out.append(repr(latexwalker.nodelist_to_latex(nodelist)))
    text = latex2text.LatexNodes2Text().nodelist_to_text(nodelist)
    out.append(repr(text))
    enc = latexencode.unicode_to_latex(text)
    out.append(repr(enc))
    w2 = latexwalker.LatexWalker(enc, tolerant_parsing=True)
    out.append(repr(latex2text.LatexNodes2Text().nodelist_to_text(
        w2.get_latex_nodes()[0])))
    partial = latexencode.PartialLatexToLatexEncoder(unknown_char_warning=False)
    out.append(repr(partial.unicode_to_latex(payload)))
    l2t_fill = latex2text.LatexNodes2Text(fill_text=60)
    out.append(repr(l2t_fill.latex_to_text(payload)))
    return '~'.join(out)


def custom_context(variant):
    MS = macrospec.MacroSpec
    ES = macrospec.EnvironmentSpec
    SS = macrospec.SpecialsSpec
    SAP = macrospec.MacroStandardArgsParser
    VAP = macrospec.VerbatimArgsParser

    db = latexwalker.get_default_latex_context_db()
    if variant == 0:
        db.add_context_category('custom', macros=[
            MS('mymacro', args_parser=SAP('*[{[{')),
        ], prepend=True)
    elif variant == 1:
        db.add_context_category('custom', macros=[
            MS('mymacro', args_parser=SAP('[{', optional_arg_no_space=True)),
        ], prepend=True)
    elif variant == 2:
        db.add_context_category('custom', macros=[
            MS('mymacro', args_parser=SAP('{{', args_math_mode=[True, False])),
            MS('inmath', args_parser=SAP('{', args_math_mode=[True])),
            MS('intext', args_parser=SAP('{', args_math_mode=[False])),
            MS('inherit', args_parser=SAP('{', args_math_mode=[None])),
        ], prepend=True)
    elif variant == 3:
        db.add_context_category(
            'custom',
            macros=[MS('myverb', args_parser=VAP(verbatim_arg_type='verb-macro'))],
            environments=[ES('myverbatim',
                             args_parser=VAP(verbatim_arg_type='verbatim-environment'))],
            prepend=True)
    elif variant == 4:
        db.add_context_category('custom', specials=[
            SS('!!', args_parser=SAP('{')),
            SS('@', args_parser=None),
            SS('@@', args_parser=SAP('[{')),
        ], prepend=True)
    elif variant == 5:
        db.add_context_category('custom', environments=[
            ES('myenv', args_parser=SAP('[{{'), is_math_mode=True),
            ES('mytextenv', args_parser=SAP('{'), is_math_mode=False),
        ], prepend=True)
    elif variant == 6:
        db.set_unknown_macro_spec(MS('', args_parser=SAP('{')))
        db.set_unknown_environment_spec(ES('', args_parser=SAP('[')))
        db.set_unknown_specials_spec(SS('', args_parser=SAP('{')))
    elif variant == 7:
        db = db.filter_context(keep_categories=['latex-base'])
    elif variant == 8:
        db = db.filter_context(exclude_categories=['nonascii-specials'])
    elif variant == 9:
        db = db.filter_context(keep_which=['macros'])
    elif variant == 10:
        db.add_context_category('custom', macros=[
            MS('mymacro', args_parser=SAP('{{{')),
        ], insert_after='latex-base')
    elif variant == 11:
        db.add_context_category('custom', macros=[
            MS('textbf', args_parser=SAP('{{')),
        ], insert_before='latex-base')
    return db


def ctx_report(variant):
    MS = macrospec.MacroSpec
    ES = macrospec.EnvironmentSpec
    SS = macrospec.SpecialsSpec
    out = []
    db = macrospec.LatexContextDb()
    db.add_context_category('a', macros=[MS('m1', '{'), MS('m2', '[')],
                            environments=[ES('e1', '{')], specials=[SS('&')])
    db.add_context_category('b', macros=[MS('m2', '{{'), MS('m3', '')],
                            specials=[SS('&&'), SS('~')])
    if variant == 0:
        db.add_context_category('c', macros=[MS('m4', '')])
    elif variant == 1:
        db.add_context_category('c', macros=[MS('m4', '')], prepend=True)
    elif variant == 2:
        db.add_context_category('c', macros=[MS('m4', '')], insert_before='b')
    elif variant == 3:
        db.add_context_category('c', macros=[MS('m4', '')], insert_after='a')
    elif variant == 4:
        db.add_context_category('c', macros=[MS('m4', '')], insert_before='nope')
    elif variant == 5:
        db.add_context_category('c', macros=[MS('m4', '')], insert_after='nope')
    elif variant == 6:
        out.append(str(db.categories()))
        db.add_context_category('a', macros=[])
    elif variant == 7:
        db.add_context_category('c', macros=[], prepend=True, insert_after='a')
    elif variant == 8:
        out.append(str([repr(m) for m in db.iter_macro_specs(['nope'])]))
    elif variant == 9:
        out.append(str([repr(m) for m in db.iter_environment_specs(['nope'])]))
    elif variant == 10:
        out.append(str([repr(m) for m in db.iter_specials_specs(['nope'])]))
    elif variant == 11:
        out.append(str([repr(m) for m in db.iter_macro_specs(['b', 'a'])]))

    out.append(','.join(db.categories()))
    out.append('|'.join(repr(m) for m in db.iter_macro_specs()))
    out.append('|'.join(repr(m) for m in db.iter_environment_specs()))
    out.append('|'.join(repr(m) for m in db.iter_specials_specs()))
    for name in ('m1', 'm2', 'm3', 'm4', 'nope'):
        out.append('%s=%r' % (name, db.get_macro_spec(name)))
    for name in ('e1', 'nope'):
        out.append('%s=%r' % (name, db.get_environment_spec(name)))
    for name in ('&', '&&', '~', 'nope'):
        out.append('%s=%r' % (name, db.get_specials_spec(name)))
    for s, pos in (('a&b', 1), ('a&&b', 1), ('~x', 0), ('x', 0), ('', 0), ('a', 5)):
        out.append('test(%r,%d)=%r' % (s, pos, db.test_for_specials(s, pos)))
    return '~'.join(out)


def render_repl(repl):
    if repl is None or repl == '':
        # The Go port cannot tell an empty replacement string from None.
        return '<none>'
    if callable(repl):
        return '<func>'
    return repr(repl)


def main():
    out = sys.stdout
    for line in sys.stdin:
        line = line.rstrip('\n')
        if not line:
            continue
        parts = line.split('|')
        cmd = parts[0]
        fields = parts[1:-1]
        payload = base64.b64decode(parts[-1]).decode('utf-8')
        try:
            out.write(handle(cmd, fields, payload) + '\n')
        except Exception as e:  # noqa: BLE001 - the port must reproduce every failure
            out.write(render_error(e) + '\n')


if __name__ == '__main__':
    main()
