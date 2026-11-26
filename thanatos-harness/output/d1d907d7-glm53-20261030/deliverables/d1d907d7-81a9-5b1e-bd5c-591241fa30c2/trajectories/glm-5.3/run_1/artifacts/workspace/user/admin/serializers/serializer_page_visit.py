"""The serializer of the page visits the admin API answers with."""
from app.api.serializers import ModelSerializer
from core.models import PageVisit


class PageVisitSerializer(ModelSerializer):
    """A visit of a page of the site."""

    class Meta:
        model = PageVisit
        fields = [
            'id', 'user', 'path', 'timestamp', 'ip_address',
            'user_agent', 'referrer', 'method', 'device_type',
            'language', 'session_id', 'extra_data',
        ]
        read_only_fields = ['timestamp']
