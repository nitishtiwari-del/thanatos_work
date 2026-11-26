"""The fields the serializers validate and render their data with."""
import datetime
import re

from marshmallow import validate as mm_validate

from app.api.datastructures import empty, is_html_input
from app.i18n import capfirst, gettext


class SkipField(Exception):
    """Raised when a field does not take part in the validated data."""


class Field:
    """A single field of a serializer."""

    default_error_messages = {'required': 'This field is required.',
                              'null': 'This field may not be null.'}

    def __init__(self, read_only=False, write_only=False, required=None,
                 default=empty, source=None, label=None, allow_null=False,
                 validators=None, min_length=None, max_length=None,
                 help_text=None, style=None, choices=None, initial=empty,
                 parent=None):
        self.read_only = read_only
        self.write_only = write_only
        self.source = source
        self.label = label
        self.help_text = help_text
        self.style = style or {}
        self.choices = choices
        self.initial = initial
        self.default = default
        self.allow_null = allow_null
        self.min_length = min_length
        self.max_length = max_length
        self.validators = list(validators or [])
        self.parent = parent

        if required is None:
            required = default is empty and not read_only and not write_only
        self.required = required

        self.field_name = None
        self.source_attrs = []
        self.root = None

    # Binding
    def bind(self, field_name, parent):
        """Attach the field to its serializer, naming it."""
        self.field_name = field_name
        self.parent = parent
        self.root = self.root or parent

        if self.source is None:
            self.source = field_name
        self.source_attrs = self.source.split('.')

        if self.label is None:
            self.label = self._default_label()

    def _default_label(self):
        """Return the label of the field, in the negotiated language."""
        if not self.field_name:
            return None
        return capfirst(gettext(self.field_name.replace('_', ' ')))

    def fail(self, key, **kwargs):
        """Raise the validation error a message of the field names."""
        from app.api.exceptions import ValidationError

        message = self.error_messages().get(key)
        if message is None:
            message = key
        message = gettext(message)
        if kwargs:
            message = message.format(**kwargs)
        raise ValidationError(message)

    def error_messages(self):
        """Return the messages of the field, its classes included."""
        messages = {}
        for klass in reversed(type(self).__mro__):
            messages.update(getattr(klass, 'default_error_messages', {}))
        return messages

    # Reading
    def get_value(self, dictionary):
        """Return the value of the field in the incoming data."""
        if is_html_input(dictionary):
            if self.field_name not in dictionary:
                return empty
            value = dictionary[self.field_name]
            if value == '' and self.allow_null:
                return '' if getattr(self, 'allow_blank', False) else None
            if value == '' and not self.required:
                return '' if getattr(self, 'allow_blank', False) else empty
            return value
        return dictionary.get(self.field_name, empty)

    def validate_empty_values(self, data):
        """Return whether the value is the empty value of the field."""
        if self.read_only:
            return (True, self.get_default())

        if data is empty:
            if getattr(self.root, 'partial', False):
                raise SkipField()
            if self.required:
                self.fail('required')
            return (True, self.get_default())

        if data is None:
            if self.allow_null:
                return (True, None)
            self.fail('null')

        return (False, data)

    def get_default(self):
        """Return the default value of the field, or skip the field.

        A field without a default leaves the validated data, since the client
        did not write it and the model fills it in itself.
        """
        if self.default is empty or getattr(self.root, 'partial', False):
            raise SkipField()
        if callable(self.default):
            return self.default()
        return self.default

    def run_validation(self, data=empty):
        """Validate the incoming value of the field."""
        is_empty, data = self.validate_empty_values(data)
        if is_empty:
            return data
        value = self.to_internal_value(data)
        self.run_validators(value)
        return value

    def run_validators(self, value):
        """Run the validators of the field against a value."""
        errors = []
        for validator in self.validators:
            try:
                if getattr(validator, 'requires_context', False):
                    validator(value, self)
                else:
                    validator(value)
            except Exception as exc:  # noqa: BLE001  (validators may fail)
                errors.extend(_validator_errors(exc))
        if errors:
            from app.api.exceptions import ValidationError

            raise ValidationError(errors)

    def to_internal_value(self, data):
        """Return the validated value of the incoming data."""
        raise NotImplementedError('to_internal_value() must be implemented')

    def to_representation(self, value):
        """Return the rendered value of the field."""
        return value

    def get_attribute(self, instance):
        """Return the value of the field of an instance."""
        if instance is None:
            return None

        if self.source == '*':
            return instance

        value = instance
        for attribute in self.source_attrs:
            if value is None:
                return None
            if isinstance(value, (list, tuple)):
                value = [getattr(item, attribute, None) for item in value]
            else:
                value = getattr(value, attribute, None)
        return value

    def __repr__(self):
        return '<{} name={!r}>'.format(type(self).__name__, self.field_name)


def _validator_errors(exc):
    """Return the messages a validator failed with."""
    if isinstance(exc, (list, tuple)):
        return [str(item) for item in exc]
    detail = getattr(exc, 'detail', None)
    if isinstance(detail, (list, tuple)):
        return [str(item) for item in detail]
    if isinstance(detail, dict):
        return [str(value) for value in detail.values()]
    messages = getattr(exc, 'messages', None)
    if messages:
        return [str(message) for message in messages]
    return [str(exc)]


class CharField(Field):
    """A field of text."""

    default_error_messages = {
        'invalid': 'Not a valid string.',
        'blank': 'This field may not be blank.',
        'max_length': 'Ensure this field has no more than {max_length} characters.',
        'min_length': 'Ensure this field has at least {min_length} characters.',
    }

    def __init__(self, **kwargs):
        self.allow_blank = kwargs.pop('allow_blank', False)
        self.trim_whitespace = kwargs.pop('trim_whitespace', True)
        super().__init__(**kwargs)

    def run_validation(self, data=empty):
        """Validate the value of a field of text."""
        if data == '' or (self.trim_whitespace and str(data).strip() == ''):
            if not self.allow_blank:
                self.fail('blank')
            return ''
        return super().run_validation(data)

    def to_internal_value(self, data):
        """Return the text of the incoming value."""
        if isinstance(data, bool) or not isinstance(data, (str, int, float)):
            self.fail('invalid')
        value = str(data)
        value = value.strip() if self.trim_whitespace else value
        self._check_length(value)
        return value

    def _check_length(self, value):
        """Refuse a text the field has no room for."""
        if self.max_length is not None and len(value) > self.max_length:
            self.fail('max_length', max_length=self.max_length)
        if self.min_length is not None and len(value) < self.min_length:
            self.fail('min_length', min_length=self.min_length)

    def to_representation(self, value):
        """Return the text of the field."""
        if value is None:
            return None
        return str(value)


class EmailField(CharField):
    """A field of an email address."""

    default_error_messages = {'invalid': 'Enter a valid email address.'}

    def __init__(self, **kwargs):
        super().__init__(**kwargs)
        self.validators.append(_email_validator())

    def to_internal_value(self, data):
        """Return the email address of the incoming value."""
        value = super().to_internal_value(data)
        if '@' not in value:
            self.fail('invalid')
        return value


def _email_validator():
    """Return the validator an email address is checked with.

    The check itself is the one marshmallow runs, the message it answers with
    is the one the catalogue of the project spells.
    """
    from marshmallow import ValidationError

    def validator(value):
        try:
            mm_validate.Email()(value)
        except ValidationError:
            from app.api.exceptions import ValidationError as APIValidationError

            raise APIValidationError('Enter a valid email address.')

    return validator


class SlugField(CharField):
    """A field of a slug."""

    default_error_messages = {
        'invalid': 'Enter a valid "slug" consisting of letters, numbers, '
                   'underscores or hyphens.'
    }

    def to_internal_value(self, data):
        """Return the slug of the incoming value."""
        value = super().to_internal_value(data)
        if value and not re.match(r'^[-a-zA-Z0-9_]+$', value):
            self.fail('invalid')
        return value


class IntegerField(Field):
    """A field of an integer."""

    default_error_messages = {
        'invalid': 'A valid integer is required.',
        'max_value': 'Ensure this value is less than or equal to {max_value}.',
        'min_value': 'Ensure this value is greater than or equal to {min_value}.',
    }

    def __init__(self, **kwargs):
        self.max_value = kwargs.pop('max_value', None)
        self.min_value = kwargs.pop('min_value', None)
        super().__init__(**kwargs)

    def to_internal_value(self, data):
        """Return the integer of the incoming value."""
        try:
            if isinstance(data, bool):
                raise ValueError
            value = int(str(data))
        except (TypeError, ValueError):
            self.fail('invalid')

        if self.max_value is not None and value > self.max_value:
            self.fail('max_value', max_value=self.max_value)
        if self.min_value is not None and value < self.min_value:
            self.fail('min_value', min_value=self.min_value)
        return value

    def to_representation(self, value):
        """Return the integer of the field."""
        if value is None:
            return None
        return int(value)


class BooleanField(Field):
    """A field of a truth value."""

    default_error_messages = {'invalid': 'Must be a valid boolean.'}
    TRUE_VALUES = {'t', 'true', '1', 'yes', 'on'}
    FALSE_VALUES = {'f', 'false', '0', 'no', 'off'}

    def to_internal_value(self, data):
        """Return the truth value of the incoming value."""
        if isinstance(data, bool):
            return data
        if data is None:
            return None
        lowered = str(data).strip().lower()
        if lowered in self.TRUE_VALUES:
            return True
        if lowered in self.FALSE_VALUES:
            return False
        self.fail('invalid')

    def to_representation(self, value):
        """Return the truth value of the field."""
        if value in (None, ''):
            return None
        return bool(value)


class DateTimeField(Field):
    """A field of a moment."""

    default_error_messages = {
        'invalid': 'Datetime has wrong format. Use one of these formats instead: {format}.',
    }

    def to_internal_value(self, data):
        """Return the moment of the incoming value."""
        if isinstance(data, datetime.datetime):
            return data.replace(tzinfo=None) if data.tzinfo else data
        if isinstance(data, datetime.date):
            return datetime.datetime(data.year, data.month, data.day)

        for pattern in ('%Y-%m-%dT%H:%M:%S.%fZ', '%Y-%m-%dT%H:%M:%SZ',
                        '%Y-%m-%dT%H:%M:%S.%f', '%Y-%m-%dT%H:%M:%S',
                        '%Y-%m-%dT%H:%M', '%Y-%m-%d %H:%M:%S', '%Y-%m-%d'):
            try:
                return datetime.datetime.strptime(str(data).strip(), pattern)
            except ValueError:
                continue
        self.fail('invalid', format='ISO 8601')

    def to_representation(self, value):
        """Return the moment of the field, UTC and with a trailing ``Z``."""
        if value is None:
            return None
        if isinstance(value, str):
            return value
        if isinstance(value, datetime.date) and not isinstance(value, datetime.datetime):
            value = datetime.datetime(value.year, value.month, value.day)
        if value.tzinfo is not None:
            value = value.astimezone(datetime.timezone.utc).replace(tzinfo=None)
        return value.isoformat() + 'Z'


class FileField(Field):
    """A field of an uploaded file."""

    default_error_messages = {'invalid': 'No file was submitted.'}
    max_length = 100

    def __init__(self, **kwargs):
        self.upload_to = kwargs.pop('upload_to', None)
        super().__init__(**kwargs)

    def to_internal_value(self, data):
        """Return the uploaded file, or the name it is stored under."""
        if data is None or isinstance(data, str):
            return data
        if not hasattr(data, 'read'):
            self.fail('invalid')
        return data

    def to_representation(self, value):
        """Return the name of the stored file."""
        if value is None:
            return None
        if hasattr(value, 'read'):
            return getattr(value, 'name', None)
        return str(value)


class ImageField(FileField):
    """A field of an uploaded image."""


class ReadOnlyField(Field):
    """A field the client may not write."""

    def __init__(self, **kwargs):
        kwargs['read_only'] = True
        super().__init__(**kwargs)

    def to_representation(self, value):
        """Return the value of the field."""
        return value


class SerializerMethodField(Field):
    """A field whose value a method of the serializer renders."""

    def __init__(self, method_name=None, **kwargs):
        self.method_name = method_name
        kwargs['read_only'] = True
        kwargs.setdefault('source', '*')
        super().__init__(**kwargs)

    def bind(self, field_name, parent):
        super().bind(field_name, parent)
        if self.method_name is None:
            self.method_name = 'get_{}'.format(field_name)

    def to_representation(self, value):
        """Return the value the method of the serializer renders."""
        method = getattr(self.parent, self.method_name)
        return method(value)


class HiddenField(Field):
    """A field the client may not see."""

    def __init__(self, **kwargs):
        kwargs['write_only'] = True
        super().__init__(**kwargs)


class PrimaryKeyRelatedField(Field):
    """A field of the primary key of a related row."""

    default_error_messages = {
        'required': 'This field is required.',
        'does_not_exist': 'Invalid pk "{pk_value}" - object does not exist.',
        'incorrect_type': 'Incorrect type. Expected pk value, received {data_type}.',
    }

    def __init__(self, queryset=None, **kwargs):
        self.queryset = queryset
        super().__init__(**kwargs)

    def model(self):
        """Return the model the related rows are stored in."""
        if self.queryset is None:
            from core.lookups import related_model

            model = getattr(self.parent, 'model', None)
            if model is None:
                return None
            return related_model(model, self.source.split('.')[0])
        if hasattr(self.queryset, 'model'):
            return self.queryset.model
        return self.queryset

    def to_internal_value(self, data):
        """Return the row of the incoming primary key."""
        if isinstance(data, bool):
            self.fail('incorrect_type', data_type=type(data).__name__)

        model = self.model()
        if model is None:
            self.fail('incorrect_type', data_type=type(data).__name__)

        if isinstance(data, (list, tuple, dict)):
            self.fail('incorrect_type', data_type=type(data).__name__)

        try:
            return model.objects.get(pk=data)
        except (model.DoesNotExist, ValueError, TypeError):
            if isinstance(data, (list, tuple, dict)) or data is None:
                self.fail('incorrect_type', data_type=type(data).__name__)
            self.fail('does_not_exist', pk_value=data)

    def to_representation(self, value):
        """Return the primary key of the related row."""
        if value is None:
            return None
        if isinstance(value, (int, str)):
            return value
        return value.pk


class ManyRelatedField(Field):
    """A field of the primary keys of several related rows."""

    default_error_messages = {
        'not_a_list': 'Expected a list of items but got type "{input_type}".',
        'empty': 'This list may not be empty.',
        'does_not_exist': 'Invalid pk "{pk_value}" - object does not exist.',
        'incorrect_type': 'Incorrect type. Expected pk value, received {data_type}.',
    }

    def __init__(self, child_relation=None, allow_empty=True, **kwargs):
        self.child_relation = child_relation
        self.allow_empty = allow_empty
        super().__init__(**kwargs)

    def bind(self, field_name, parent):
        super().bind(field_name, parent)
        if self.child_relation is not None:
            self.child_relation.bind('', parent)

    def model(self):
        """Return the model the related rows are stored in."""
        if self.child_relation is not None:
            return self.child_relation.model()
        return None

    def get_value(self, dictionary):
        """Return the values of the field in the incoming data."""
        from app.api.datastructures import is_html_input

        if is_html_input(dictionary):
            if self.field_name not in dictionary \
                    and getattr(self.root, 'partial', False):
                return empty
            return dictionary.getlist(self.field_name)
        return dictionary.get(self.field_name, empty)

    def to_internal_value(self, data):
        """Return the rows of the incoming primary keys."""
        if isinstance(data, str) or not hasattr(data, '__iter__'):
            self.fail('not_a_list', input_type=type(data).__name__)
        if not self.allow_empty and len(data) == 0:
            self.fail('empty')

        return [self.child_relation.to_internal_value(item) for item in data]

    def to_representation(self, value):
        """Return the primary keys of the related rows."""
        if value is None:
            return None
        if hasattr(value, 'all'):
            value = value.all()
        return [self.child_relation.to_representation(item) for item in value]
