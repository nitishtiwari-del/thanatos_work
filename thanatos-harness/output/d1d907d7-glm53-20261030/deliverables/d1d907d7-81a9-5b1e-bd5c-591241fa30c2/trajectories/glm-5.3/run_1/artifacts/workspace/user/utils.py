"""The statistics of the collections of a model."""
from datetime import timedelta


def get_time_based_stats(model):
    """Return the number of rows of a model today, this week and this month."""
    from datetime import datetime

    now = datetime.utcnow()
    return {
        'today': model.objects.filter(
            created_at__gte=now.replace(hour=0, minute=0, second=0,
                                        microsecond=0)).count(),
        'this_week': model.objects.filter(
            created_at__gte=now - timedelta(days=7)).count(),
        'this_month': model.objects.filter(
            created_at__gte=now.replace(day=1, hour=0, minute=0, second=0,
                                        microsecond=0)).count(),
    }
