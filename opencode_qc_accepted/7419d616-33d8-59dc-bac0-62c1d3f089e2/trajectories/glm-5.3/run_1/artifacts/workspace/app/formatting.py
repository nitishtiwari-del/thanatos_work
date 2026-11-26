"""The name and description helpers the route metadata is reported with."""

from __future__ import annotations

import re


def remove_trailing_string(string: str, trailing: str) -> str:
    """Strip the trailing word off a class name."""
    if string.endswith(trailing) and string != trailing:
        return string[:-len(trailing)]
    return string


def camelcase_to_spaces(value: str) -> str:
    """Translate a ``CamelCaseName`` into ``Camel Case Name``."""
    boundary = '(((?<=[a-z])[A-Z])|([A-Z](?![A-Z]|$)))'
    value = re.sub(boundary, ' \\1', value).strip()
    return ' '.join(value.split('_')).title()


def dedent(text: str) -> str:
    """Clear the leading indentation a docstring carries."""
    lines = [line for line in text.splitlines()[1:] if line.lstrip()]
    if lines:
        whitespace = min(len(line) - len(line.lstrip(' ')) for line in lines)
        tabs = min(len(line) - len(line.lstrip('\t')) for line in lines)
        if whitespace:
            text = re.sub(re.compile('^' + ' ' * whitespace, re.MULTILINE),
                          '', text)
        elif tabs:
            text = re.sub(re.compile('^' + '\t' * tabs, re.MULTILINE),
                          '', text)
    return text.strip()
