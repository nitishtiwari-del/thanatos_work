"""The OPTIONS metadata the routes describe themselves with."""

from __future__ import annotations

from app import fields, serializers

LABEL_LOOKUP = (
    (serializers.Serializer, 'nested object'),
    (fields.ImageField, 'image upload'),
    (fields.FileField, 'file upload'),
    (fields.ChoiceField, 'choice'),
    (fields.DateTimeField, 'datetime'),
    (fields.IntegerField, 'integer'),
    (fields.EmailField, 'email'),
    (fields.CharField, 'string'),
    (fields.BooleanField, 'boolean'),
    (fields.Field, 'field'),
)

FIELD_ATTRIBUTES = (
    'read_only', 'label', 'help_text', 'min_length', 'max_length',
    'min_value', 'max_value',
)


def field_type(field) -> str:
    """The name the metadata reports a field under."""
    for klass, label in LABEL_LOOKUP:
        if isinstance(field, klass):
            return label
    return 'field'


def field_information(serializer) -> dict:
    """The metadata of every field a document carries."""
    if hasattr(serializer, 'child'):
        serializer = serializer.child
    return {
        name: field_info(field)
        for name, field in serializer.fields.items()
        if not isinstance(field, fields.HiddenField)
    }


def field_info(field) -> dict:
    """The metadata of one field."""
    info = {
        'type': field_type(field),
        'required': getattr(field, 'required', False),
    }
    for attribute in FIELD_ATTRIBUTES:
        value = getattr(field, attribute, None)
        if value is not None and value != '':
            info[attribute] = value
    if getattr(field, 'child', None):
        info['child'] = field_info(field.child)
    elif getattr(field, 'fields', None):
        info['children'] = field_information(field)
    if (not info.get('read_only')
            and not isinstance(field, (fields.RelatedField,
                                       fields.ManyRelatedField))
            and hasattr(field, 'choices')):
        info['choices'] = [
            {'value': value, 'display_name': str(name)}
            for value, name in field.choices.items()
        ]
    return info
