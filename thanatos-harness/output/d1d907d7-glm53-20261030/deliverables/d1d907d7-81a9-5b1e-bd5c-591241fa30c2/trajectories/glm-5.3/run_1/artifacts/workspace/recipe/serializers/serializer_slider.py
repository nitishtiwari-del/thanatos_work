"""The serializer the sliders answer with."""
from app.api.fields import CharField, ReadOnlyField
from app.api.serializers import ModelSerializer
from core.models import Slider


class SliderSerializer(ModelSerializer):
    """A slider of the front page."""

    image_url = ReadOnlyField()
    username = CharField(source='user.username', read_only=True)

    class Meta:
        model = Slider
        fields = ('id', 'title', 'description', 'link',
                  'image', 'image_url', 'user', 'username', 'is_active',
                  'is_approval', 'approval_user', 'is_delete', 'created_at',
                  'updated_at')
        read_only_fields = ('id', 'is_delete', 'is_active', 'created_at',
                            'updated_at')
