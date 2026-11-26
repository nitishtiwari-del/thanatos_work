"""Text helpers, ``slugify`` above all."""
import re
import unicodedata


def slugify(value, allow_unicode=False):
    """Return a slug of ``value``, like the project did before.

    ``allow_unicode`` keeps the unicode characters of the value instead of
    dropping the ones the ASCII alphabet does not have.
    """
    value = str(value)

    if allow_unicode:
        value = unicodedata.normalize('NFKC', value)
    else:
        value = unicodedata.normalize(
            'NFKD', value).encode('ascii', 'ignore').decode('ascii')

    value = re.sub(r'[^\w\s-]', '', value.lower())
    return re.sub(r'[-\s]+', '-', value).strip('_-')


def capfirst(text):
    """Return ``text`` with its first character in upper case."""
    text = str(text)
    return text[:1].upper() + text[1:] if text else text
