"""What an ``OPTIONS`` request is told about a route."""

import re
from typing import Any

from app import serializers
from app.wire import APIException


LABEL_FOR_FIELD = (
    (serializers.ManyRelatedField, 'field'),
    (serializers.PrimaryKeyRelatedField, 'field'),
    (serializers.BooleanField, 'boolean'),
    (serializers.DateTimeField, 'datetime'),
    (serializers.IntegerField, 'integer'),
    (serializers.UUIDField, 'string'),
    (serializers.ImageField, 'image upload'),
    (serializers.ChoiceField, 'choice'),
    (serializers.EmailField, 'email'),
    (serializers.CharField, 'string'),
    (serializers.Serializer, 'nested object'),
)


#: Where one word of a class name ends and the next begins.
CAMELCASE_BOUNDARY = re.compile(r'((?<=[a-z])[A-Z]|[A-Z](?![A-Z]|$))')


def view_name(view: Any) -> str:
    """Name a view after the class that answers it."""
    name = type(view).__name__
    name = re.sub('ViewSet$', '', name)
    name = re.sub('APIView$', '', name)
    name = re.sub('View$', '', name)
    return CAMELCASE_BOUNDARY.sub(r' \1', name).strip()


def view_description(view: Any) -> str:
    """Describe a view by its own docstring."""
    return (type(view).__doc__ or '').strip()


class SimpleMetadata:
    """Describes a route and the document it reads."""

    def determine_metadata(self, request: Any, view: Any) -> dict[str, Any]:
        metadata: dict[str, Any] = {
            'name': view_name(view),
            'description': view_description(view),
            'renders': [renderer.media_type
                        for renderer in view.renderer_classes],
            'parses': [parser.media_type for parser in view.parser_classes],
        }
        actions = self.determine_actions(request, view)
        if actions:
            metadata['actions'] = actions
        return metadata

    def determine_actions(self, request: Any,
                          view: Any) -> dict[str, Any]:
        """Describe the document each writing method reads."""
        actions = {}
        for method in ('PUT', 'POST'):
            if method not in view.allowed_methods:
                continue
            if not hasattr(view, 'get_serializer'):
                continue
            try:
                view.check_permissions(request)
            except APIException:
                # A method the caller may not use is left undescribed.
                continue
            actions[method] = self.get_serializer_info(view.get_serializer())
        return actions

    def get_serializer_info(self, serializer: Any) -> dict[str, Any]:
        """Describe every field of a serializer."""
        if hasattr(serializer, 'child'):
            serializer = serializer.child
        return {
            name: self.get_field_info(field)
            for name, field in serializer.fields.items()
        }

    def get_field_info(self, field: Any) -> dict[str, Any]:
        info: dict[str, Any] = {
            'type': self.label_for(field),
            'required': getattr(field, 'required', False),
            'read_only': getattr(field, 'read_only', False),
            'label': field.label or '',
        }
        for attribute in ('max_length', 'min_length'):
            value = getattr(field, attribute, None)
            if value is not None:
                info[attribute] = value
        choices = getattr(field, 'choices', None)
        if choices is not None:
            info['choices'] = [{'value': choice, 'display_name': choice}
                               for choice in choices]
        return info

    def label_for(self, field: Any) -> str:
        """Name the type of a field."""
        for field_class, label in LABEL_FOR_FIELD:
            if isinstance(field, field_class):
                return label
        return 'field'
