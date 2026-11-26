"""Small helpers shared by the whole project."""

import re
import unicodedata
from datetime import datetime, timezone
from importlib import import_module
from typing import Any


def import_string(dotted_path: str) -> Any:
    """Import and return the attribute named by ``dotted_path``."""
    module_path, _, class_name = dotted_path.rpartition('.')
    if not module_path:
        raise ImportError(f'{dotted_path} is not a dotted module path')
    return getattr(import_module(module_path), class_name)


def now() -> datetime:
    """Return the current moment as an aware UTC datetime."""
    return datetime.now(timezone.utc)


def make_aware(value: datetime) -> datetime:
    """Read a naive datetime as UTC, leaving an aware one untouched."""
    if value.tzinfo is None:
        return value.replace(tzinfo=timezone.utc)
    return value


def slugify(value: str) -> str:
    """Build a slug out of ``value`` the way the retired stack did."""
    value = unicodedata.normalize('NFKD', str(value))
    value = value.encode('ascii', 'ignore').decode('ascii')
    value = re.sub(r'[^\w\s-]', '', value.lower())
    return re.sub(r'[-\s]+', '-', value).strip('-_')
