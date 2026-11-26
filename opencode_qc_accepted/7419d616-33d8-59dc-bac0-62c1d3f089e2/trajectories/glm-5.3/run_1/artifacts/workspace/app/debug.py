"""The technical error pages the retired stack rendered in DEBUG mode.

An unrouted path renders the not-found page and a route that raises renders
the server error page, both as ``text/html; charset=utf-8``. Neither is a
routed response, so neither carries an ``Allow`` header.
"""

from __future__ import annotations

import html
import platform
import sys
import traceback
from datetime import datetime, timezone
from typing import Any, Iterable

from app import wire

HEAD_STYLE = (
    '    html * { padding:0; margin:0; }\n'
    '    body * { padding:10px 20px; }\n'
    '    body * * { padding:0; }\n'
    '    body { font:small sans-serif; background-color:#fff; color:#000; }\n'
    '    body>div { border-bottom:1px solid #ddd; }\n'
    '    h1 { font-weight:normal; }\n'
    '    h2 { margin-bottom:.8em; }\n'
    '    h3 { margin:1em 0 .5em 0; }\n'
    '    h4 { margin:0 0 .5em 0; font-weight: normal; }\n'
    '    code, pre { font-size: 100%; white-space: pre-wrap; word-break:'
    ' break-word; }\n'
    '    summary { cursor: pointer; }\n'
    '    table { border:1px solid #ccc; border-collapse: collapse; width:100%;'
    ' background:white; }\n'
    '    tbody td, tbody th { vertical-align:top; padding:2px 3px; }\n'
    '    thead th {\n'
    '      padding:1px 6px 1px 3px; background:#fefefe; text-align:left;\n'
    '      font-weight:normal; font-size:11px; border:1px solid #ddd;\n'
    '    }\n'
    '    tbody th { width:12em; text-align:right; color:#666;'
    ' padding-right:.5em; }\n'
    '    table.vars { margin:5px 10px 2px 40px; width: auto; }\n'
    '    table.vars td, table.req td { font-family:monospace; }\n'
    '    table td.code { width:100%; }\n'
    '    table td.code pre { overflow:hidden; }\n'
    '    table.source th { color:#666; }\n'
    '    table.source td { font-family:monospace; white-space:pre;'
    ' border-bottom:1px solid #eee; }\n'
    '    ul.traceback { list-style-type:none; color: #222; }\n'
    '    ul.traceback li.cause { word-break: break-word; }\n'
    '    ul.traceback li.frame { padding-bottom:1em; color:#4f4f4f; }\n'
    '    ul.traceback li.user { background-color:#e0e0e0; color:#000 }\n'
    '    div.context { padding:10px 0; overflow:hidden; }\n'
    '    div.context ol { padding-left:30px; margin:0 10px;'
    ' list-style-position: inside; }\n'
    '    div.context ol li { font-family:monospace; white-space:pre;'
    ' color:#777; cursor:pointer; padding-left: 2px; }\n'
    '    div.context ol li pre { display:inline; }\n'
    '    div.context ol.context-line li { color:#464646;'
    ' background-color:#dfdfdf; padding: 3px 2px; }\n'
    '    div.context ol.context-line li span { position:absolute; right:32px;'
    ' }\n'
    '    .user div.context ol.context-line li { background-color:#bbb;'
    ' color:#000; }\n'
    '    .user div.context ol li { color:#666; }\n'
    '    div.commands, summary.commands { margin-left: 40px; }\n'
    '    div.commands a, summary.commands { color:#555; text-decoration:none;'
    ' }\n'
    '    .user div.commands a { color: black; }\n'
    '    #summary { background: #ffc; }\n'
    '    #summary h2 { font-weight: normal; color: #666; }\n'
    '    #explanation { background:#eee; }\n'
    '    #template, #template-not-exist { background:#f6f6f6; }\n'
    '    #template-not-exist ul { margin: 0 0 10px 20px; }\n'
    '    #template-not-exist .postmortem-section { margin-bottom: 3px; }\n'
    '    #unicode-hint { background:#eee; }\n'
    '    #traceback { background:#eee; }\n'
    '    #requestinfo { background:#f6f6f6; padding-left:120px; }\n'
    '    #summary table { border:none; background:transparent; }\n'
    '    #requestinfo h2, #requestinfo h3 { position:relative;'
    ' margin-left:-100px; }\n'
    '    #requestinfo h3 { margin-bottom:-1em; }\n'
    '    .error { background: #ffc; }\n'
    '    .specific { color:#cc3300; font-weight:bold; }\n'
    '    h2 span.commands { font-size:.7em; font-weight:normal; }\n'
    '    span.commands a:link {color:#5E5694;}\n'
    '    pre.exception_value { font-family: sans-serif; color: #575757;'
    ' font-size: 1.5em; margin: 10px 0 10px 0; }\n'
    '    .append-bottom { margin-bottom: 10px; }\n'
    '    .fname { user-select: all; }\n'
    ''
)

NOT_FOUND_STYLE = (
    '    html * { padding:0; margin:0; }\n'
    '    body * { padding:10px 20px; }\n'
    '    body * * { padding:0; }\n'
    '    body { font:small sans-serif; background:#eee; color:#000; }\n'
    '    body>div { border-bottom:1px solid #ddd; }\n'
    '    h1 { font-weight:normal; margin-bottom:.4em; }\n'
    '    h1 span { font-size:60%; color:#666; font-weight:normal; }\n'
    '    table { border:none; border-collapse: collapse; width:100%; }\n'
    '    td, th { vertical-align:top; padding:2px 3px; }\n'
    '    th { width:12em; text-align:right; color:#666; padding-right:.5em;'
    ' }\n'
    '    #info { background:#f6f6f6; }\n'
    '    #info ol { margin: 0.5em 4em; }\n'
    '    #info ol li { font-family: monospace; }\n'
    '    #summary { background: #ffc; }\n'
    '    #explanation { background:#eee; border-bottom: 0px none; }\n'
    '    pre.exception_value { font-family: sans-serif; color: #575757;'
    ' font-size: 1.5em; margin: 10px 0 10px 0; }\n'
    ''
)


def _escape(value: Any) -> str:
    return html.escape(str(value), quote=True)


def _escape_value(value: Any) -> str:
    return html.escape(repr(value), quote=True)


def not_found_page(request) -> wire.Response:
    """The technical page an unrouted path renders.

    The page is the retired stack's own, laid out the way its template was:
    the patterns a failed resolution tried, one entry per route, each entry
    naming the chain of the tables the route sits in.
    """
    from app import urls

    patterns = ''.join(_tried_entry(entry)
                       for entry in urls.tried_entries(request.path))

    path_info = request.path
    request_path = path_info[1:] if path_info.startswith('/') else path_info
    if request_path:
        current = '          The current path, <code>%s</code>,\n        ' % (
            _escape(request_path)
        )
    else:
        current = '          The empty path\n        '

    body = (
        '<!DOCTYPE html>\n<html lang="en">\n<head>\n'
        '  <meta http-equiv="content-type" content="text/html;'
        ' charset=utf-8">\n'
        '  <title>Page not found at %s</title>\n'
        '  <meta name="robots" content="NONE,NOARCHIVE">\n'
        '  <style type="text/css">\n%s  </style>\n</head>\n<body>\n'
        '  <div id="summary">\n'
        '    <h1>Page not found <span>(404)</span></h1>\n'
        '    \n'
        '    <table class="meta">\n'
        '      <tr>\n        <th>Request Method:</th>\n'
        '        <td>%s</td>\n      </tr>\n'
        '      <tr>\n        <th>Request URL:</th>\n'
        '        <td>%s</td>\n      </tr>\n'
        '      \n    </table>\n  </div>\n'
        '  <div id="info">\n'
        '    \n      <p>\n'
        '      Using the URLconf defined in <code>app.urls</code>,\n'
        '      Django tried these URL patterns, in this order:\n      </p>\n'
        '      <ol>\n        %s\n      </ol>\n'
        '      <p>\n        \n%s\n'
        '        didn\u2019t match any of these.\n      </p>\n'
        '    \n  </div>\n\n'
        '  <div id="explanation">\n    <p>\n'
        '      You\u2019re seeing this error because you have '
        '<code>DEBUG = True</code> in\n'
        '      your Django settings file. Change that to '
        '<code>False</code>, and Django\n'
        '      will display a standard 404 page.\n    </p>\n  </div>\n'
        '</body>\n</html>\n'
        % (
            _escape(path_info), NOT_FOUND_STYLE, _escape(request.method),
            _escape(request.build_absolute_uri()), patterns, current,
        )
    )
    return wire.Response(body, status=wire.HTTP_404_NOT_FOUND,
                         content_type=wire.HTML_CONTENT_TYPE)


def _raw_insecure_uri(request) -> str:
    """The absolute URI of the request, the host not checked against the
    allowed ones, so the page still names the host a failure rejected."""
    return '%s://%s%s' % (request.scheme, request.raw_host(),
                          request.get_full_path())


def _tried_entry(entry) -> str:
    """One pattern the failed resolution listed, as the page printed it."""
    parts = ['\n          <li>\n            ']
    for position, (describe, name) in enumerate(entry):
        parts.append('\n                %s\n                '
                     % _escape(describe))
        if position == len(entry) - 1 and name:
            parts.append("[name='%s']" % _escape(name))
        parts.append('\n            ')
    parts.append('\n          </li>\n        ')
    return ''.join(parts)


def server_error_page(request, exc: BaseException,
                      status: int = wire.HTTP_500_INTERNAL_SERVER_ERROR
                      ) -> wire.Response:
    """The technical page a failure the routes did not catch renders."""
    frames = ''.join(_traceback_frames(exc))
    body = (
        '<!DOCTYPE html>\n<html lang="en">\n<head>\n'
        '  <meta http-equiv="content-type" content="text/html;'
        ' charset=utf-8">\n'
        '  <meta name="robots" content="NONE,NOARCHIVE">\n'
        '  <title>%s\n          at %s</title>\n'
        '  <style type="text/css">\n%s  </style>\n'
        '  \n  <script>\n'
        '    function hideAll(elems) {\n'
        '      for (var e = 0; e < elems.length; e++) {\n'
        "        elems[e].style.display = 'none';\n"
        '      }\n'
        '    }\n'
        '    window.onload = function() {\n'
        "      hideAll(document.querySelectorAll('ol.pre-context'));\n"
        "      hideAll(document.querySelectorAll('ol.post-context'));\n"
        "      hideAll(document.querySelectorAll('div.pastebin'));\n"
        '    }\n'
        '    function toggle() {\n'
        '      for (var i = 0; i < arguments.length; i++) {\n'
        '        var e = document.getElementById(arguments[i]);\n'
        '        if (e) {\n'
        "          e.style.display = e.style.display == 'none' ? 'block':"
        " 'none';\n"
        '        }\n'
        '      }\n'
        '      return false;\n'
        '    }\n'
        '    function switchPastebinFriendly(link) {\n'
        '      s1 = "Switch to copy-and-paste view";\n'
        '      s2 = "Switch back to interactive view";\n'
        "      link.textContent = link.textContent.trim() == s1 ? s2: s1;\n"
        "      toggle('browserTraceback', 'pastebinTraceback');\n"
        '      return false;\n'
        '    }\n'
        '  </script>\n  \n'
        '</head>\n<body>\n'
        '<div id="summary">\n'
        '  <h1>%s\n       at %s</h1>\n'
        '  <pre class="exception_value">%s</pre>\n'
        '  <table class="meta">\n\n'
        '    <tr>\n      <th>Request Method:</th>\n      <td>%s</td>\n'
        '    </tr>\n'
        ''
        '    <tr>\n      <th>Request URL:</th>\n      <td>%s</td>\n'
        '    </tr>\n\n'
        ''
        '    <tr>\n      <th>Exception Type:</th>\n      <td>%s</td>\n'
        '    </tr>\n\n'
        ''
        '    <tr>\n      <th>Exception Value:</th>\n'
        '      <td><pre>%s</pre></td>\n    </tr>\n\n'
        ''
        '    <tr>\n      <th>Python Executable:</th>\n      <td>%s</td>\n'
        '    </tr>\n'
        ''
        '    <tr>\n      <th>Python Version:</th>\n      <td>%s</td>\n'
        '    </tr>\n'
        ''
        '    <tr>\n      <th>Python Path:</th>\n'
        '      <td><pre>%s</pre></td>\n    </tr>\n'
        ''
        '    <tr>\n      <th>Server time:</th>\n      <td>%s</td>\n    </tr>\n'
        '  </table>\n</div>\n%s\n\n\n\n\n%s</body>\n</html>\n'
        % (
            _escape(type(exc).__name__), _escape(request.path), HEAD_STYLE,
            _escape(type(exc).__name__), _escape(request.path),
            _escape(str(exc)), _escape(request.method),
            _escape(_raw_insecure_uri(request)),
            _escape(type(exc).__name__),
            _escape(str(exc)), _escape(sys.executable),
            _escape(platform.python_version()), _escape(sys.path),
            _escape(_server_time()), frames, _request_information(request),
        )
    )
    return wire.Response(body, status=status,
                         content_type=wire.HTML_CONTENT_TYPE)


def _server_time() -> str:
    now = datetime.now(timezone.utc)
    return now.strftime('%a, %d %b %Y %H:%M:%S +0000')


def _traceback_frames(exc: BaseException) -> Iterable[str]:
    summary = traceback.extract_tb(exc.__traceback__)
    lines = ['<div id="traceback">\n  <h2>Traceback '
             '<span>(most recent call last)</span></h2>\n'
             '  <ul class="traceback">\n']
    for frame in summary:
        lines.append(
            '    <li class="frame">\n'
            '      <code>%s</code> in <code>%s</code>\n\n'
            '      <div class="context" id="c%s">\n'
            '        <ol start="%d" class="context-line">\n'
            '          <li>%s <span>…</span></li>\n        </ol>\n\n'
            '      </div>\n    </li>\n'
            % (
                _escape(frame.filename), _escape(frame.name), '', frame.lineno,
                _escape(frame.line or ''),
            )
        )
    lines.append(
        '    <li class="user">%s</li>\n  </ul>\n</div>\n'
        % _escape('%s: %s' % (type(exc).__name__, exc))
    )
    return lines


def _request_information(request) -> str:
    """The request information section of the technical page."""
    sections = ['<div id="requestinfo">\n  <h2>Request information</h2>\n\n']
    sections.append('    <p>No GET data</p>\n\n' if not request.query_params
                    else _values_table('GET', request.query_params))
    sections.append('    <p>No POST data</p>\n\n' if not request.post_data
                    else _values_table('POST', request.post_data))
    sections.append('    <p>No cookie data</p>\n\n' if not request.cookies
                    else _values_table('COOKIES', request.cookies))
    meta = request.meta
    if meta:
        rows = ''.join(
            '        <tr>\n          <td>%s</td>\n'
            '          <td class="code"><pre>%s</pre></td>\n        </tr>\n\n'
            % (_escape(key), _escape_value(value))
            for key, value in meta.items()
        )
        sections.append(
            '  <h3 id="meta-info">META</h3>\n  <table class="req">\n'
            '    <thead>\n      <tr>\n        <th>Variable</th>\n'
            '        <th>Value</th>\n      </tr>\n    </thead>\n    <tbody>\n'
            '%s    </tbody>\n  </table>\n' % rows
        )
    sections.append('</div>\n')
    return ''.join(sections)


def _values_table(name: str, values: dict) -> str:
    rows = ''.join(
        '        <tr>\n          <td>%s</td>\n'
        '          <td class="code"><pre>%s</pre></td>\n        </tr>\n\n'
        % (_escape(key), _escape_value(value))
        for key, value in values.items()
    )
    return (
        '  <h3 id="%s-info">%s</h3>\n  <table class="req">\n'
        '    <thead>\n      <tr>\n        <th>Variable</th>\n'
        '        <th>Value</th>\n      </tr>\n    </thead>\n    <tbody>\n'
        '%s    </tbody>\n  </table>\n' % (name.lower(), name, rows)
    )
