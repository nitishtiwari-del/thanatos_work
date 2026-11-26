"""Serializer fields, reproducing the retired framework's validation.

Every field validates the way the retired stack's fields did: an explicit
``null`` is checked before any type or format check, a field that is not
nullable is rejected, every offending field is reported in one pass in
declared order, and the messages reach the client in Turkish through the
compiled catalogue the retired framework shipped.
"""

from __future__ import annotations

import io
import re
from datetime import datetime, timezone
from typing import Any
from zoneinfo import ZoneInfo

from app import exceptions, query, settings, translation
from app.exceptions import ErrorDetail

BOOLEAN_TRUE_VALUES = {'t', 'y', 'yes', 'true', 'on', '1', 1, True}
BOOLEAN_FALSE_VALUES = {'f', 'n', 'no', 'false', 'off', '0', 0, 0.0, False}
BOOLEAN_NULL_VALUES = {'null', '', None}


class empty:
    """No value being provided, distinct from ``None`` which is one."""


class SkipField(Exception):
    """Raised when a field should not enter the validated data."""


def fail_message(message: str, **params: Any) -> str:
    """Translate and render a field's error message."""
    return translation.format_message(translation.gettext(message), **params)


class Field:
    """The base of the fields a serializer validates and renders."""

    _creation_counter = 0
    default_error_messages = {
        'required': 'This field is required.',
        'null': 'This field may not be null.',
    }
    default_validators: list = []
    default_empty_html = empty
    initial = None

    def __init__(self, *, read_only=False, write_only=False, required=None,
                 default=empty, initial=empty, source=None, label=None,
                 help_text=None, style=None, error_messages=None,
                 validators=None, allow_null=False):
        self._creation_counter = Field._creation_counter
        Field._creation_counter += 1

        if required is None:
            required = default is empty and not read_only

        self.read_only = read_only
        self.write_only = write_only
        self.required = required
        self.default = default
        self.source = source
        self.initial = self.initial if (initial is empty) else initial
        self.label = label
        self.help_text = help_text
        self.style = {} if style is None else style
        self.allow_null = allow_null
        self.field_name = None
        self.parent = None

        if validators is not None:
            self._validators = list(validators)

        messages = {}
        for klass in reversed(self.__class__.__mro__):
            messages.update(getattr(klass, 'default_error_messages', {}))
        messages.update(error_messages or {})
        self.error_messages = messages

    def bind(self, field_name: str, parent) -> None:
        self.field_name = field_name
        self.parent = parent
        if self.label is None:
            self.label = field_name.replace('_', ' ').capitalize()
        if self.source is None:
            self.source = field_name
        self.source_attrs = (
            [] if self.source == '*' else self.source.split('.'))

    @property
    def validators(self) -> list:
        if not hasattr(self, '_validators'):
            self._validators = self.get_validators()
        return self._validators

    def get_validators(self) -> list:
        return list(self.default_validators)

    def get_initial(self):
        if callable(self.initial):
            return self.initial()
        return self.initial

    def get_value(self, dictionary):
        """The value the incoming document carries for this field."""
        if is_form_document(dictionary):
            # Forms cannot represent ``None`` or ``False`` directly.
            if self.field_name not in dictionary:
                if getattr(self.root, 'partial', False):
                    return empty
                return self.default_empty_html
            value = dictionary.get(self.field_name)
            if value == '' and self.allow_null:
                return '' if getattr(self, 'allow_blank', False) else None
            if value == '' and not self.required:
                return '' if getattr(self, 'allow_blank', False) else empty
            return value
        return dictionary.get(self.field_name, empty)

    def get_attribute(self, instance):
        """The value on the outgoing object this field renders."""
        try:
            return get_attribute(instance, self.source_attrs)
        except (KeyError, AttributeError):
            if self.default is not empty:
                return self.get_default()
            if self.allow_null:
                return None
            if not self.required:
                raise SkipField()
            raise

    def get_default(self):
        """The default the validated data carries when no input arrives."""
        if self.default is empty or getattr(self.root, 'partial', False):
            raise SkipField()
        if callable(self.default):
            return self.default()
        return self.default

    def validate_empty_values(self, data):
        """Empty input: rejected, skipped or returned without validation."""
        if self.read_only:
            return (True, self.get_default())

        if data is empty:
            if getattr(self.root, 'partial', False):
                raise SkipField()
            if self.required:
                self.fail('required')
            return (True, self.get_default())

        if data is None:
            if not self.allow_null:
                self.fail('null')
            return (True, None)

        return (False, data)

    def run_validation(self, data=empty):
        """Validate the incoming representation into a native value."""
        (is_empty_value, data) = self.validate_empty_values(data)
        if is_empty_value:
            return data
        value = self.to_internal_value(data)
        self.run_validators(value)
        return value

    def run_validators(self, value):
        """Test the value against every validator on the field."""
        errors = []
        for validator in self.validators:
            try:
                if getattr(validator, 'requires_context', False):
                    validator(value, self)
                else:
                    validator(value)
            except exceptions.ValidationError as exc:
                if isinstance(exc.detail, dict):
                    raise
                errors.extend(exc.detail)
        if errors:
            raise exceptions.ValidationError(errors)

    def to_internal_value(self, data):
        raise NotImplementedError(
            '%s.to_internal_value() must be implemented for field %s.'
            % (self.__class__.__name__, self.field_name)
        )

    def to_representation(self, value):
        raise NotImplementedError(
            '%s.to_representation() must be implemented for field %s.'
            % (self.__class__.__name__, self.field_name)
        )

    def fail(self, key: str, **kwargs) -> None:
        """Raise a validation error carrying the field's message."""
        try:
            message = self.error_messages[key]
        except KeyError:
            raise AssertionError(
                'No error message for key %r on field %s.'
                % (key, self.__class__.__name__)
            )
        raise exceptions.ValidationError(
            ErrorDetail(translation.format_message(
                translation.gettext(message), **kwargs
            ), code=key)
        )

    @property
    def root(self):
        root = self
        while root.parent is not None:
            root = root.parent
        return root

    @property
    def context(self) -> dict:
        return getattr(self.root, '_context', {})


def is_form_document(dictionary) -> bool:
    """True when the incoming document is a parsed form."""
    return hasattr(dictionary, 'getlist')


def get_attribute(instance, attrs: list):
    """Follow a source path, calling a trailing zero-argument callable."""
    for attr in attrs:
        if isinstance(instance, dict):
            instance = instance[attr]
        else:
            instance = getattr(instance, attr)
    if attrs and is_simple_callable(instance):
        instance = instance()
    return instance


def is_simple_callable(obj) -> bool:
    """True when the callable needs no positional argument."""
    import inspect

    if not callable(obj):
        return False
    try:
        signature = inspect.signature(obj)
    except (TypeError, ValueError):  # pragma: no cover - builtins
        return False
    for parameter in signature.parameters.values():
        if (parameter.kind in (parameter.POSITIONAL_ONLY,
                               parameter.POSITIONAL_OR_KEYWORD)
                and parameter.default is parameter.empty):
            return False
    return True


class BooleanField(Field):
    default_error_messages = {'invalid': 'Must be a valid boolean.'}
    default_empty_html = False
    initial = False

    def __init__(self, **kwargs):
        if kwargs.get('allow_null', False):
            self.default_empty_html = None
            self.initial = None
        super().__init__(**kwargs)

    @staticmethod
    def _lower_if_str(value):
        return value.lower() if isinstance(value, str) else value

    def to_internal_value(self, data):
        lowered = self._lower_if_str(data)
        if lowered in BOOLEAN_TRUE_VALUES:
            return True
        if lowered in BOOLEAN_FALSE_VALUES:
            return False
        if lowered in BOOLEAN_NULL_VALUES and self.allow_null:
            return None
        self.fail('invalid', input=data)

    def to_representation(self, value):
        lowered = self._lower_if_str(value)
        if lowered in BOOLEAN_TRUE_VALUES:
            return True
        if lowered in BOOLEAN_FALSE_VALUES:
            return False
        if lowered in BOOLEAN_NULL_VALUES and self.allow_null:
            return None
        return bool(value)


class CharField(Field):
    default_error_messages = {
        'invalid': 'Not a valid string.',
        'blank': 'This field may not be blank.',
        'max_length':
            'Ensure this field has no more than {max_length} characters.',
        'min_length':
            'Ensure this field has at least {min_length} characters.',
    }
    initial = ''

    def __init__(self, **kwargs):
        self.allow_blank = kwargs.pop('allow_blank', False)
        self.trim_whitespace = kwargs.pop('trim_whitespace', True)
        self.max_length = kwargs.pop('max_length', None)
        self.min_length = kwargs.pop('min_length', None)
        super().__init__(**kwargs)
        if self.max_length is not None:
            self.validators.append(MaxLengthValidator(self.max_length))
        if self.min_length is not None:
            self.validators.append(MinLengthValidator(self.min_length))

    def run_validation(self, data=empty):
        """Test the empty string first, so subclasses need not handle it."""
        if data == '' or (self.trim_whitespace and str(data).strip() == ''):
            if not self.allow_blank:
                self.fail('blank')
            return ''
        return super().run_validation(data)

    def to_internal_value(self, data):
        if isinstance(data, bool) or not isinstance(data, (str, int, float)):
            self.fail('invalid')
        value = str(data)
        return value.strip() if self.trim_whitespace else value

    def to_representation(self, value):
        return str(value)


class EmailField(CharField):
    default_error_messages = {
        'invalid': 'Enter a valid email address.',
    }

    def __init__(self, **kwargs):
        super().__init__(**kwargs)
        self.validators.append(EmailValidator(self.error_messages['invalid']))


class SlugField(CharField):
    """A slug, the characters a slug may carry only."""

    default_error_messages = {
        'invalid': 'Enter a valid "slug" consisting of Unicode letters, '
                   'numbers, underscores, or hyphens.',
    }

    def __init__(self, **kwargs):
        super().__init__(**kwargs)
        self.validators.append(RegexValidator(
            r'^[-a-zA-Z0-9_]+$', self.error_messages['invalid']
        ))


class FileField(Field):
    """A file the request uploaded, named by the form it arrived in."""

    default_error_messages = {
        'required': 'No file was submitted.',
        'invalid': 'The submitted data was not a file. Check the encoding '
                   'type on the form.',
        'no_name': 'No filename could be determined.',
        'empty': 'The submitted file is empty.',
        'max_length': 'Ensure this filename has at most {max_length} '
                      'characters (it has {length}).',
    }

    def __init__(self, **kwargs):
        self.max_length = kwargs.pop('max_length', None)
        self.allow_empty_file = kwargs.pop('allow_empty_file', False)
        super().__init__(**kwargs)

    def to_internal_value(self, data):
        try:
            file_name = data.name
            file_size = data.size
        except AttributeError:
            self.fail('invalid')

        if not file_name:
            self.fail('no_name')
        if not self.allow_empty_file and not file_size:
            self.fail('empty')
        if self.max_length and len(file_name) > self.max_length:
            self.fail('max_length', max_length=self.max_length,
                      length=len(file_name))
        return data

    def to_representation(self, value):
        if not value:
            return None
        return value


class ImageField(FileField):
    """A picture the request uploaded, verified through the image library."""

    default_error_messages = {
        'invalid_image': 'Upload a valid image. The file you uploaded was '
                         'either not an image or a corrupted image.',
    }

    def to_internal_value(self, data):
        file_object = super().to_internal_value(data)
        content = file_object.read()
        if hasattr(file_object, 'seek'):
            file_object.seek(0)
        try:
            from PIL import Image
        except ImportError:  # pragma: no cover - the image library is required
            raise AssertionError(
                'Pillow is required to read an uploaded image.'
            )
        try:
            Image.open(io.BytesIO(content)).verify()
        except Exception:
            self.fail('invalid_image')
        return data


class IntegerField(Field):
    default_error_messages = {
        'invalid': 'A valid integer is required.',
        'max_value': 'Ensure this value is less than or equal to {max_value}.',
        'min_value':
            'Ensure this value is greater than or equal to {min_value}.',
        'max_string_length': 'String value too large.',
    }
    MAX_STRING_LENGTH = 1000
    re_decimal = re.compile(r'\.0*\s*$')

    def __init__(self, **kwargs):
        self.max_value = kwargs.pop('max_value', None)
        self.min_value = kwargs.pop('min_value', None)
        super().__init__(**kwargs)
        if self.max_value is not None:
            self.validators.append(MaxValueValidator(self.max_value))
        if self.min_value is not None:
            self.validators.append(MinValueValidator(self.min_value))

    def to_internal_value(self, data):
        if isinstance(data, str) and len(data) > self.MAX_STRING_LENGTH:
            self.fail('max_string_length')
        try:
            return int(self.re_decimal.sub('', str(data)))
        except (ValueError, TypeError):
            self.fail('invalid')

    def to_representation(self, value):
        return int(value)


class ChoiceField(Field):
    default_error_messages = {
        'invalid_choice': '"{input}" is not a valid choice.',
    }

    def __init__(self, choices=(), **kwargs):
        self.choices = dict(choices)
        super().__init__(**kwargs)
        self.validators.append(ChoiceValidator(self))

    def to_internal_value(self, data):
        if data in self.choices:
            return data
        self.fail('invalid_choice', input=data)

    def to_representation(self, value):
        return value


class DateTimeField(Field):
    """A timestamp, rendered as the retired stack wrote it: UTC, Z suffixed."""

    default_error_messages = {
        'invalid': 'Datetime has wrong format. Use one of these formats '
                   'instead: {format}.',
        'date': 'Expected a datetime but got a date.',
    }

    def enforce_timezone(self, value: datetime):
        """The timestamp made aware, in the configured time zone."""
        timezone_name = settings.TIME_ZONE if settings.USE_TZ else None

        if timezone_name is None:
            if value.tzinfo is not None:
                return value.astimezone(timezone.utc).replace(tzinfo=None)
            return value

        zone = ZoneInfo(timezone_name)
        if value.tzinfo is None:
            return value.replace(tzinfo=zone)
        return value.astimezone(zone)

    def to_internal_value(self, data):
        return data

    def to_representation(self, value):
        if not value:
            return None
        if not isinstance(value, datetime):
            return value

        value = self.enforce_timezone(value)
        value = value.isoformat()
        if value.endswith('+00:00'):
            value = value[:-6] + 'Z'
        return value


class ReadOnlyField(Field):
    """A read-only field returning the value of its source."""

    def __init__(self, **kwargs):
        kwargs['read_only'] = True
        super().__init__(**kwargs)

    def to_representation(self, value):
        return value


class SerializerMethodField(Field):
    """A read-only field calling ``get_<name>`` on the parent serializer."""

    def __init__(self, method_name=None, **kwargs):
        self.method_name = method_name
        kwargs['source'] = '*'
        kwargs['read_only'] = True
        super().__init__(**kwargs)

    def bind(self, field_name: str, parent) -> None:
        if self.method_name is None:
            self.method_name = 'get_{field_name}'.format(field_name=field_name)
        super().bind(field_name, parent)

    def to_representation(self, value):
        method = getattr(self.parent, self.method_name)
        return method(value)


class HiddenField(Field):
    """A write-only field filling its value from the default alone."""

    def __init__(self, **kwargs):
        if 'default' not in kwargs:
            raise AssertionError('default is a required argument.')
        kwargs['write_only'] = True
        super().__init__(**kwargs)

    def get_value(self, dictionary):
        return empty

    def to_internal_value(self, data):
        return data


class RelatedField(Field):
    """A field whose input points at a row of another model."""

    def __init__(self, **kwargs):
        self.lookup = kwargs.pop('queryset', None)
        kwargs.pop('many', None)
        kwargs.pop('allow_empty', None)
        super().__init__(**kwargs)

    def __new__(cls, *args, **kwargs):
        if kwargs.pop('many', False):
            return cls.many_init(*args, **kwargs)
        return super().__new__(cls)

    @classmethod
    def many_init(cls, *args, **kwargs):
        list_kwargs = {'child_relation': cls(*args, **kwargs)}
        for key in kwargs:
            if key in MANY_RELATION_KWARGS:
                list_kwargs[key] = kwargs[key]
        return ManyRelatedField(**list_kwargs)

    def run_validation(self, data=empty):
        # Relational fields read an empty string as ``None``.
        if data == '':
            data = None
        return super().run_validation(data)

    def use_pk_only_optimization(self) -> bool:
        return False

    def get_attribute(self, instance):
        return super().get_attribute(instance)

    def display_value(self, instance):
        return str(instance)


MANY_RELATION_KWARGS = (
    'read_only', 'write_only', 'required', 'default', 'initial', 'source',
    'label', 'help_text', 'style', 'error_messages', 'allow_empty',
    'allow_null', 'max_length', 'min_length',
)


class PrimaryKeyRelatedField(RelatedField):
    default_error_messages = {
        'required': 'This field is required.',
        'does_not_exist': 'Invalid pk "{pk_value}" - object does not exist.',
        'incorrect_type':
            'Incorrect type. Expected pk value, received {data_type}.',
    }

    def use_pk_only_optimization(self) -> bool:
        return True

    def to_internal_value(self, data):
        lookup = self.get_lookup()
        try:
            if isinstance(data, bool) or self.names_many(data):
                raise TypeError
            return lookup.by(pk=self.pk_value(data)).get()
        except exceptions.ObjectDoesNotExist:
            self.fail('does_not_exist', pk_value=data)
        except (TypeError, ValueError):
            self.fail('incorrect_type', data_type=type(data).__name__)

    @staticmethod
    def names_many(value) -> bool:
        """Whether a value names a collection rather than one row."""
        return isinstance(value, (list, tuple, set, dict))

    @staticmethod
    def pk_value(data):
        """The primary key a value names, an integer parse when it is text."""
        if isinstance(data, int):
            return data
        try:
            return int(data)
        except (TypeError, ValueError):
            raise ValueError('not a primary key')

    def get_lookup(self):
        return self.lookup

    def to_representation(self, value):
        if value is None:
            return None
        return value.pk


class SlugRelatedField(RelatedField):
    default_error_messages = {
        'does_not_exist': 'Object with {slug_name}={value} does not exist.',
        'invalid': 'Invalid value.',
    }

    def __init__(self, slug_field=None, **kwargs):
        if slug_field is None:
            raise AssertionError('The `slug_field` argument is required.')
        self.slug_field = slug_field
        super().__init__(**kwargs)

    def to_internal_value(self, data):
        try:
            return self.get_lookup().by(**{self.slug_field: data}).get()
        except exceptions.ObjectDoesNotExist:
            self.fail('does_not_exist', slug_name=self.slug_field,
                      value=str(data))
        except (TypeError, ValueError):
            self.fail('invalid')

    def get_lookup(self):
        return self.lookup

    def to_representation(self, obj):
        return getattr(obj, self.slug_field)


class ManyRelatedField(Field):
    """A relation taking a list of values, one per related row."""

    initial = []
    default_empty_html = []
    default_error_messages = {
        'not_a_list': 'Expected a list of items but got type "{input_type}".',
        'empty': 'This list may not be empty.',
    }

    def __init__(self, child_relation=None, *args, **kwargs):
        self.child_relation = child_relation
        self.allow_empty = kwargs.pop('allow_empty', True)
        super().__init__(*args, **kwargs)
        self.child_relation.bind(field_name='', parent=self)

    def get_value(self, dictionary):
        if is_form_document(dictionary):
            if self.field_name not in dictionary:
                if getattr(self.root, 'partial', False):
                    return empty
            return dictionary.getlist(self.field_name)
        return dictionary.get(self.field_name, empty)

    def to_internal_value(self, data):
        if isinstance(data, str) or not hasattr(data, '__iter__'):
            self.fail('not_a_list', input_type=type(data).__name__)
        if not self.allow_empty and len(data) == 0:
            self.fail('empty')
        return [
            self.child_relation.to_internal_value(item) for item in data
        ]

    def get_attribute(self, instance):
        if getattr(instance, 'pk', None) is None:
            return []
        return super().get_attribute(instance)

    def to_representation(self, iterable):
        return [self.child_relation.to_representation(value)
                for value in iterable]


class UniqueValidator:
    """The check a unique column runs, naming the model in lower case.

    The message is the retired stack's own catalog wording, translated, the
    model and the field named by their verbose names.
    """

    requires_context = True
    message = 'Bu %(field_label)s alanına sahip %(model_name)s zaten mevcut.'

    def __init__(self, lookup, message=None, model_name=None,
                 field_label=None):
        self.lookup = lookup
        self.message = message or self.message
        self.model_name = model_name
        self.field_label = field_label

    def __call__(self, value, serializer_field):
        """Reject a value another row already carries.

        The row being written is left out of the search, so a row may keep
        the value it already carries.
        """
        parent = serializer_field.parent
        instance = getattr(parent, 'instance', None)
        lookup = self.lookup

        if instance is not None:
            lookup = lookup.filter(
                query.model_column(parent.model, 'id') != instance.pk
            )

        if lookup.by(**{serializer_field.source_attrs[-1]: value}).exists():
            raise exceptions.ValidationError(ErrorDetail(
                translation.gettext(self.message) % {
                    'model_name': self.model_name,
                    'field_label': self.field_label,
                }, code='unique'
            ))


class ChoiceValidator:
    """The check a choice field runs against its declared choices."""

    def __init__(self, field: Field):
        self.field = field

    def __call__(self, value):
        if value not in self.field.choices:
            self.field.fail('invalid_choice', input=value)


class RegexValidator:
    """The pattern check the retired framework's own validator ran."""

    def __init__(self, regex, message=None, code=None):
        self.regex = re.compile(regex)
        self.message = message or 'Enter a valid value.'
        self.code = code or 'invalid'

    def __call__(self, value):
        if not self.regex.match(str(value)):
            raise exceptions.ValidationError(ErrorDetail(
                translation.gettext(self.message), code=self.code))


class EmailValidator:
    """The address check the retired framework's own validator ran."""

    user_regex = re.compile(
        # dot-atom
        r"(^[-!#$%&'*+/=?^_`{}|~0-9A-Z]+(\.[-!#$%&'*+/=?^_`{}|~0-9A-Z]+)*\Z"
        # quoted-string
        r'|^"([\001-\010\013\014\016-\037!#-\[\]-\177]'
        r'|\\[\001-\011\013\014\016-\177])*"\Z)',
        re.IGNORECASE,
    )
    domain_regex = re.compile(
        r'(?:[A-Z0-9](?:[A-Z0-9-]{0,61}[A-Z0-9])?\.)+'
        r'(?:[A-Z]{2,6}|[A-Z0-9-]{2,})\Z'
        r'|(?:\[(?:(?:[0-1]?\d?\d|2[0-4]\d|25[0-5])\.){3}'
        r'(?:[0-1]?\d?\d|2[0-4]\d|25[0-5])\])\Z',
        re.IGNORECASE,
    )
    domain_whitelist = {'localhost'}

    def __init__(self, message=None, code=None, whitelist=None):
        if message is not None:
            self.message = message
        else:
            self.message = 'Enter a valid email address.'
        self.code = code or 'invalid'
        self.domain_whitelist = whitelist or self.domain_whitelist

    def __call__(self, value):
        if not value or '@' not in value:
            raise exceptions.ValidationError(ErrorDetail(
                translation.gettext(self.message), code=self.code))
        user_part, domain_part = value.rsplit('@', 1)
        if not self.user_regex.match(user_part):
            raise exceptions.ValidationError(ErrorDetail(
                translation.gettext(self.message), code=self.code))
        if domain_part in self.domain_whitelist:
            return
        if not self.domain_regex.match(domain_part):
            raise exceptions.ValidationError(ErrorDetail(
                translation.gettext(self.message), code=self.code))


class MaxLengthValidator:
    def __init__(self, max_value, message=None):
        self.max_value = max_value
        self.message = message

    def __call__(self, value):
        if self.max_value is not None and len(value) > self.max_value:
            raise exceptions.ValidationError(ErrorDetail(
                fail_message(
                    'Ensure this field has no more than '
                    '{max_length} characters.',
                    max_length=self.max_value,
                ), code='max_length'))


class MinLengthValidator:
    def __init__(self, min_value, message=None):
        self.min_value = min_value
        self.message = message

    def __call__(self, value):
        if self.min_value is not None and len(value) < self.min_value:
            raise exceptions.ValidationError(ErrorDetail(
                fail_message(
                    'Ensure this field has at least {min_length} characters.',
                    min_length=self.min_value,
                ), code='min_length'))


class MaxValueValidator:
    def __init__(self, max_value, message=None):
        self.max_value = max_value
        self.message = message

    def __call__(self, value):
        if value > self.max_value:
            raise exceptions.ValidationError(ErrorDetail(
                fail_message(
                    'Ensure this value is less than or equal to {max_value}.',
                    max_value=self.max_value,
                ), code='max_value'))


class MinValueValidator:
    def __init__(self, min_value, message=None):
        self.min_value = min_value
        self.message = message

    def __call__(self, value):
        if value < self.min_value:
            raise exceptions.ValidationError(ErrorDetail(
                fail_message(
                    'Ensure this value is greater than or equal '
                    'to {min_value}.',
                    min_value=self.min_value,
                ), code='min_value'))
