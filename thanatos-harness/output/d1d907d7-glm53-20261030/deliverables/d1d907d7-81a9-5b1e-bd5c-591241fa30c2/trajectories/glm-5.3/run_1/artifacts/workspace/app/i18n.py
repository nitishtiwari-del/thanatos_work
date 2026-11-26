"""Language negotiation.

The API answers in Turkish unless a request explicitly prefers English, which
mirrors how the project negotiated the language of a request before.
"""
import re

from flask import g, request

SUPPORTED = ('tr', 'en')
DEFAULT_LANGUAGE = 'tr'

_QUALITY = re.compile(r';\s*q\s*=\s*([0-9.]+)')


def parse_accept_language(header):
    """Return the ``(language, quality)`` pairs of an ``Accept-Language`` header."""
    if not header:
        return []
    return [(_language(item), _quality(item))
            for item in header.split(',') if item.strip()]


def _quality(item):
    match = _QUALITY.search(item)
    if not match:
        return 1.0
    try:
        return max(0.0, min(1.0, float(match.group(1))))
    except ValueError:
        return 1.0


def _language(item):
    return item.split(';')[0].strip().lower()


def negotiate_language(header, available=SUPPORTED, default=DEFAULT_LANGUAGE):
    """Pick the supported language the client prefers, ``default`` if none."""
    best = None
    best_quality = None

    for language, quality in parse_accept_language(header):
        name = language.split('-')[0]
        if name not in available:
            continue
        if best_quality is None or quality > best_quality:
            best, best_quality = name, quality

    return best if best is not None else default


def current_language():
    """Language of the active request, negotiating it once per request."""
    language = g.get('_api_language')
    if language:
        return language

    try:
        header = request.headers.get('Accept-Language')
    except RuntimeError:
        header = None
    language = negotiate_language(header)
    set_language(language)
    return language


def set_language(language):
    g._api_language = language


def get_language():
    """Language of the active request, Turkish outside a request."""
    try:
        return current_language()
    except RuntimeError:
        pass
    return DEFAULT_LANGUAGE


def gettext(message, language=None):
    """Translate ``message`` with the API message catalogue."""
    from app.api import messages

    if language is None:
        language = get_language()
    return messages.translate(message, language)


def capfirst(text):
    """Capitalise the first character, like Django's ``capfirst``."""
    text = str(text)
    return text[:1].upper() + text[1:] if text else text
