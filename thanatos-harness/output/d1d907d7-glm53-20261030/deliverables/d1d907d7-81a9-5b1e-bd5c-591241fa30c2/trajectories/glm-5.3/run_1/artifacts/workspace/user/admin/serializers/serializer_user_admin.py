"""The serializers of the users the admin API answers with."""
from app.api.serializers import ModelSerializer
from core.models import User


class AdminUserListSerializer(ModelSerializer):
    """A user of the list the admin API answers with."""

    class Meta:
        model = User
        fields = ['id', 'username', 'email', 'name', 'surname', "image",
                  'is_active', 'is_staff', 'is_ban',
                  'is_delete', 'created_at', 'updated_at']
        read_only_fields = ['email', 'name', 'created_at', 'updated_at']


class AdminUserDetailSerializer(ModelSerializer):
    """A user of the admin API."""

    class Meta:
        model = User
        fields = ['id', 'username', 'email', 'name', 'surname', "image",
                  'about_me', 'is_active', 'is_staff', 'is_ban',
                  'is_delete', 'created_at', 'updated_at']
        read_only_fields = ['email', 'name', 'surname', 'about_me',
                            'created_at', 'last_login']


class AdminUserActionSerializer(ModelSerializer):
    """The fields of a user the admin API changes."""

    class Meta:
        model = User
        fields = ['is_active', 'is_staff', 'is_ban', 'is_delete']
