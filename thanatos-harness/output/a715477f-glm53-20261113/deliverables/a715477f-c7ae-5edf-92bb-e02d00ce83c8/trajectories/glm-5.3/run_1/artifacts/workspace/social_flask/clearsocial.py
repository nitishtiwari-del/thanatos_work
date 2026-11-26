"""Cleanup of unused verification codes and partial pipeline data"""

from __future__ import annotations

from datetime import timedelta
from typing import TYPE_CHECKING

import click
from sqlalchemy import select

from .db import QuerySet, utcnow
from .models import Code, Partial

if TYPE_CHECKING:
    from flask import Flask


def clearsocial(age_days: int = 14) -> None:
    """Remove old not used verification codes and partials.

    Only not verified codes are removed, verified ones are kept; the age is
    expressed in days.
    """
    age = utcnow() - timedelta(days=age_days)

    # Delete old not verified codes
    QuerySet(select(Code).where(Code.verified.is_(False), Code.timestamp < age)).delete()

    # Delete old partial data
    QuerySet(select(Partial).where(Partial.timestamp < age)).delete()


def register_cli(app: Flask) -> None:
    """Register the cleanup command on the application CLI."""

    @app.cli.command("clearsocial", help="removes old not used verification codes and partials")
    @click.option(
        "--age",
        type=int,
        default=14,
        show_default=True,
        help="how long to keep unused data (in days, defaults to 14)",
    )
    def clearsocial_command(age: int) -> None:
        clearsocial(age_days=age)


__all__ = ["clearsocial", "register_cli"]
