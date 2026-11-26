"""The metadata an OPTIONS request answers with."""
from app.api.fields import (BooleanField, CharField, DateTimeField, EmailField,
                            FileField, IntegerField, ManyRelatedField,
                            PrimaryKeyRelatedField, ReadOnlyField,
                            SerializerMethodField, SlugField)
from app.api.serializers import Serializer


def force_str(value):
    """Return the value the way a message renders it, its type kept."""
    if isinstance(value, (bool, int, float)):
        return value
    return str(value)

#: The type of a field, by the class it is an instance of.
LABEL_LOOKUP = [
    (SerializerMethodField, 'field'),
    (ReadOnlyField, 'field'),
    (PrimaryKeyRelatedField, 'field'),
    (ManyRelatedField, 'field'),
    (IntegerField, 'integer'),
    (EmailField, 'email'),
    (SlugField, 'slug'),
    (BooleanField, 'boolean'),
    (DateTimeField, 'datetime'),
    (FileField, 'image upload'),
    (CharField, 'string'),
    (Serializer, 'nested object'),
]


def type_of(field):
    """Return the type of the metadata of a field."""
    for klass, label in LABEL_LOOKUP:
        if isinstance(field, klass):
            return label
    return 'field'


class BaseMetadata:
    """Base of the metadata of a view."""

    def determine_metadata(self, request, view):
        """Return the metadata of a view."""
        raise NotImplementedError('determine_metadata() must be implemented')


class SimpleMetadata(BaseMetadata):
    """The metadata of the views of the API, for an OPTIONS request."""

    def determine_metadata(self, request, view):
        """Return the name, the description and the fields of a view."""
        metadata = {
            'name': view.get_view_name(),
            'description': view.get_view_description(),
            'renders': [renderer.media_type for renderer in view.renderer_classes],
            'parses': [parser.media_type for parser in view.parser_classes],
        }
        if hasattr(view, 'get_serializer'):
            actions = self.determine_actions(request, view)
            if actions:
                metadata['actions'] = actions
        return metadata

    def determine_actions(self, request, view):
        """Return the fields the client may write, when it may write them."""
        actions = {}
        for method in {'PUT', 'POST'} & set(view.allowed_methods):
            cloned = _clone_request(request, method)
            try:
                if hasattr(view, 'check_permissions'):
                    view.check_permissions(cloned)

                if method == 'PUT' and hasattr(view, 'get_object'):
                    view.get_object()
            except Exception:  # noqa: BLE001  (a refused method has no metadata)
                continue
            else:
                serializer = view.get_serializer()
                actions[method] = self.get_serializer_info(serializer)
        return actions

    def get_serializer_info(self, serializer):
        """Return the metadata of the fields of a serializer."""
        child = getattr(serializer, 'child', None)
        if child is not None:
            serializer = child
        return {name: self.get_field_info(field)
                for name, field in serializer.fields.items()}

    def get_field_info(self, field):
        """Return the metadata of a single field."""
        info = {
            'type': type_of(field),
            'required': getattr(field, 'required', False),
        }

        for attribute in ('read_only', 'label', 'help_text', 'min_length',
                          'max_length', 'min_value', 'max_value'):
            value = getattr(field, attribute, None)
            if value is not None and value != '':
                info[attribute] = force_str(value)

        child = getattr(field, 'child', None)
        if child is not None:
            info['child'] = self.get_field_info(child)
        elif getattr(field, 'fields', None):
            info['children'] = self.get_serializer_info(field)

        if not info.get('read_only') \
                and not isinstance(field, (PrimaryKeyRelatedField, ManyRelatedField)) \
                and getattr(field, 'choices', None):
            info['choices'] = [
                {'value': value, 'display_name': str(display)}
                for value, display in field.choices.items()]

        return info


def _clone_request(request, method):
    """Return a request that reads like one of another method."""
    from app.api.request import Request

    clone = Request(request._request, parsers=request.parsers,
                    authenticators=request.authenticators,
                    negotiator=request.negotiator,
                    parser_context=dict(request.parser_context))
    clone.method = method
    clone._user = request.user
    clone._auth = request.auth
    clone._authenticator = request.successful_authenticator
    clone._did_authenticate = True
    clone.accepted_renderer = request.accepted_renderer
    clone.accepted_media_type = request.accepted_media_type
    return clone
