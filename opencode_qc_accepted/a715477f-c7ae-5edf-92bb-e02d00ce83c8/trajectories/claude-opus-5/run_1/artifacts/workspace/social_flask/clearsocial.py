"""Removal of old not used verification codes and partials"""

from __future__ import annotations

from datetime import timedelta
from typing import TYPE_CHECKING

import click
from sqlalchemy import select

from .db import QuerySet, utcnow
from .models import Code, Partial

if TYPE_CHECKING:
    from flask import Flask

DEFAULT_AGE_DAYS = 14


def clearsocial(age_days: int = DEFAULT_AGE_DAYS) -> None:
    """Remove old not verified codes and old partial data."""
    age = utcnow() - timedelta(days=age_days)

    QuerySet(select(Code).where(Code.verified.is_(False), Code.timestamp < age)).delete()
    QuerySet(select(Partial).where(Partial.timestamp < age)).delete()


def register_cli(app: Flask) -> None:
    """Register the clearsocial command on the given application."""

    @app.cli.command("clearsocial")
    @click.option(
        "--age",
        default=DEFAULT_AGE_DAYS,
        type=int,
        help=f"how long to keep unused data (in days, defaults to {DEFAULT_AGE_DAYS})",
    )
    def clearsocial_command(age: int) -> None:
        """Remove old not used verification codes and partials."""
        clearsocial(age)
