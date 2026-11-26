"""The account documents the staff routes read and write."""

from __future__ import annotations

from app import fields
from app.serializers import ModelSerializer
from core.models import User


class AdminUserListSerializer(ModelSerializer):
    """An account as the staff directory lists it."""

    model = User
    declared_fields_order = (
        'id', 'username', 'email', 'name', 'surname', 'image', 'is_active',
        'is_staff', 'is_ban', 'is_delete', 'created_at', 'updated_at',
    )
    model_fields = {
        'id': (fields.IntegerField, {'read_only': True, 'label': 'ID'}),
        'username': (fields.CharField, {'max_length': 255}),
        'email': (fields.EmailField, {'max_length': 255}),
        'name': (fields.CharField, {'required': False, 'allow_blank': True,
                                    'max_length': 255}),
        'surname': (fields.CharField, {'required': False, 'allow_blank': True,
                                       'max_length': 255}),
        'image': (fields.ImageField,
                  {'max_length': 100, 'required': False, 'allow_null': True}),
        'is_active': (fields.BooleanField, {'required': False}),
        'is_staff': (fields.BooleanField, {'required': False}),
        'is_ban': (fields.BooleanField, {'required': False}),
        'is_delete': (fields.BooleanField, {'required': False}),
        'created_at': (fields.DateTimeField, {'read_only': True}),
        'updated_at': (fields.DateTimeField, {'read_only': True}),
    }
    read_only_fields = ('email', 'name', 'created_at', 'updated_at')


class AdminUserDetailSerializer(ModelSerializer):
    """An account as the staff reads it, with the profile text."""

    model = User
    declared_fields_order = (
        'id', 'username', 'email', 'name', 'surname', 'image', 'about_me',
        'is_active', 'is_staff', 'is_ban', 'is_delete', 'created_at',
        'updated_at',
    )
    model_fields = {
        'id': (fields.IntegerField, {'read_only': True, 'label': 'ID'}),
        'username': (fields.CharField, {'max_length': 255}),
        'email': (fields.EmailField, {'max_length': 255}),
        'name': (fields.CharField, {'required': False, 'allow_blank': True,
                                    'max_length': 255}),
        'surname': (fields.CharField, {'required': False, 'allow_blank': True,
                                       'max_length': 255}),
        'image': (fields.ImageField,
                  {'max_length': 100, 'required': False, 'allow_null': True}),
        'about_me': (fields.CharField, {'required': False, 'allow_blank': True,
                                        'max_length': None}),
        'is_active': (fields.BooleanField, {'required': False}),
        'is_staff': (fields.BooleanField, {'required': False}),
        'is_ban': (fields.BooleanField, {'required': False}),
        'is_delete': (fields.BooleanField, {'required': False}),
        'created_at': (fields.DateTimeField, {'read_only': True}),
        'updated_at': (fields.DateTimeField, {'read_only': True}),
    }
    read_only_fields = ('email', 'name', 'surname', 'about_me',
                        'created_at')


class AdminUserActionSerializer(ModelSerializer):
    """The four flags a staff caller may rewrite on an account."""

    model = User
    declared_fields_order = ('is_active', 'is_staff', 'is_ban', 'is_delete')
    model_fields = {
        'is_active': (fields.BooleanField, {'required': False}),
        'is_staff': (fields.BooleanField, {'required': False}),
        'is_ban': (fields.BooleanField, {'required': False}),
        'is_delete': (fields.BooleanField, {'required': False}),
    }
