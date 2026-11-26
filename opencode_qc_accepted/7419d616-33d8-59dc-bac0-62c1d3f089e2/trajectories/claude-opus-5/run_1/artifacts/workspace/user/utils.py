from datetime import timedelta
from typing import Any

from sqlalchemy import func, select
from sqlalchemy.orm import Session

from app.utils import now


def get_time_based_stats(session: Session, model: Any) -> dict[str, int]:
    """Count the rows of a model that were recorded recently."""
    def count(*conditions: Any) -> int:
        return session.scalar(
            select(func.count()).select_from(model).where(*conditions))

    moment = now()
    return {
        'today': count(model.created_at >= moment.replace(
            hour=0, minute=0, second=0, microsecond=0)),
        'this_week': count(model.created_at >= moment - timedelta(days=7)),
        'this_month': count(
            func.extract('month', model.created_at) == moment.month),
    }
