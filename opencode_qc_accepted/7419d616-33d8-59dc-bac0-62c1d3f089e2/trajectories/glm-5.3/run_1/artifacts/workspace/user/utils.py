"""Time based statistics over the recorded page visits.

Nothing on the request path calls into this module; the helper stays under
its public name for the reporting work that follows it.
"""

from __future__ import annotations

from datetime import timedelta
from typing import Any

from sqlalchemy import func
from sqlalchemy.orm import Session

from app import query
from core.models import PageVisit
from core.models.base import utcnow


def get_time_based_stats(session: Session, days: int = 30,
                         user_id: int | None = None) -> list[dict[str, Any]]:
    """The visits of a window, counted per day, oldest day first.

    The window reaches back ``days`` days from now; a ``user_id`` narrows
    the count on the visits that user recorded.
    """
    window_start = utcnow() - timedelta(days=days)
    day = func.date(PageVisit.timestamp)

    criteria = [PageVisit.timestamp >= window_start]
    if user_id is not None:
        criteria.append(PageVisit.user_id == user_id)

    lookup = query.filter(session, PageVisit, *criteria)
    return [
        {'date': visited_day, 'visit_count': count}
        for visited_day, count in lookup.session.execute(
            lookup.select_columns(day, func.count(PageVisit.id))
            .group_by(day).order_by(day)
        ).all()
    ]
