"""Serializers: reading a request body and publishing a row.

A serializer validates every field it declares in one pass, reports the
offending ones keyed by their name and only then touches the database.
"""

import copy
import re
import uuid
from datetime import datetime
from typing import Any, Iterable, Mapping, Sequence

from sqlalchemy import Boolean, DateTime, Integer, String, Text, Uuid, inspect
from sqlalchemy import select
from sqlalchemy.orm import ColumnProperty, RelationshipProperty

from app.datastructures import MultiValueDict
from app.files import save_uploaded_file
from app.utils import make_aware
from app.wire import ValidationError, as_serializer_error


class empty:
    """A field that was not given a value at all."""


class SkipField(Exception):
    """Raised to leave a field out of the result entirely."""


def model_verbose_name(model: type) -> str:
    """Name a model the way the retired framework spelled it."""
    return re.sub(r'(?<=[a-z])(?=[A-Z])', ' ', model.__name__).lower()


def field_label(field_name: str) -> str:
    """Name a field the way the retired framework spelled it."""
    return field_name.replace('_', ' ')


class UniqueValidator:
    """Refuse a value another row already carries."""

    def __init__(self, model: type, column_name: str, message: str):
        self.model = model
        self.column_name = column_name
        self.message = message

    def __call__(self, value: Any, field: 'Field') -> None:
        session = field.context['session']
        column = getattr(self.model, self.column_name)
        statement = select(self.model).where(column == value)
        instance = getattr(field.root, 'instance', None)
        if instance is not None and instance.pk is not None:
            primary_key, = inspect(self.model).primary_key
            statement = statement.where(
                getattr(self.model, primary_key.key) != instance.pk)
        if session.scalars(statement).first() is not None:
            raise ValidationError(self.message)


class Field:
    """One value of a serializer."""

    default_error_messages = {
        'required': 'Bu alan zorunlu.',
        'null': 'Bu alan boş bırakılmamalı.',
    }

    def __init__(self, *, read_only: bool = False, write_only: bool = False,
                 required: bool | None = None, default: Any = empty,
                 allow_null: bool = False, source: str | None = None,
                 label: str | None = None, style: Mapping | None = None,
                 validators: Sequence[Any] = (),
                 error_messages: Mapping[str, str] | None = None):
        if required is None:
            required = default is empty and not read_only
        self.read_only = read_only
        self.write_only = write_only
        self.required = required and not read_only
        self.default = default
        self.allow_null = allow_null
        self.source = source
        self.label = label
        self.style = dict(style or {})
        self.validators = list(validators)
        self.field_name: str | None = None
        self.parent: Any = None
        self.source_attrs: list[str] = []

        messages: dict[str, str] = {}
        for klass in reversed(type(self).__mro__):
            messages.update(getattr(klass, 'default_error_messages', {}))
        messages.update(error_messages or {})
        self.error_messages = messages

    def bind(self, field_name: str, parent: Any) -> None:
        """Tie this field to the serializer that declares it."""
        self.field_name = field_name
        self.parent = parent
        if self.source is None:
            self.source = field_name
        self.source_attrs = [] if self.source == '*' \
            else self.source.split('.')

    @property
    def root(self) -> Any:
        root = self
        while root.parent is not None:
            root = root.parent
        return root

    @property
    def context(self) -> Mapping[str, Any]:
        return self.root._context

    def get_value(self, dictionary: Any) -> Any:
        return dictionary.get(self.field_name, empty)

    def get_attribute(self, instance: Any) -> Any:
        """Read the value of this field off a row."""
        try:
            value = instance
            for attr in self.source_attrs:
                if isinstance(value, Mapping):
                    value = value[attr]
                else:
                    value = getattr(value, attr)
            return value
        except (KeyError, AttributeError):
            if self.default is not empty:
                return self.get_default()
            if self.allow_null:
                return None
            if not self.required:
                raise SkipField()
            raise

    def get_default(self) -> Any:
        if self.default is empty:
            raise SkipField()
        if callable(self.default):
            return self.default()
        return self.default

    def validate_empty_values(self, data: Any) -> tuple[bool, Any]:
        """Settle what an absent or null value means for this field."""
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

    def run_validation(self, data: Any = empty) -> Any:
        is_empty_value, data = self.validate_empty_values(data)
        if is_empty_value:
            return data
        value = self.to_internal_value(data)
        self.run_validators(value)
        return value

    def run_validators(self, value: Any) -> None:
        errors: list[Any] = []
        for validator in self.validators:
            try:
                validator(value, self)
            except ValidationError as exc:
                detail = exc.detail
                errors.extend(detail if isinstance(detail, list) else [detail])
        if errors:
            raise ValidationError(errors)

    def to_internal_value(self, data: Any) -> Any:
        raise NotImplementedError('.to_internal_value() must be overridden.')

    def to_representation(self, value: Any) -> Any:
        raise NotImplementedError('.to_representation() must be overridden.')

    def fail(self, key: str, **kwargs: Any) -> None:
        raise ValidationError(self.error_messages[key].format(**kwargs))


class CharField(Field):
    """A text value."""

    default_error_messages = {
        'invalid': 'Geçerli bir metin girin.',
        'blank': 'Bu alan boş bırakılmamalı.',
        'max_length': 'Bu alanın en fazla {max_length} karakter '
                      'barındırdığından emin olun.',
        'min_length': 'Bu alanın en az {min_length} karakter '
                      'barındırdığından emin olun.',
    }

    def __init__(self, *, allow_blank: bool = False,
                 trim_whitespace: bool = True, max_length: int | None = None,
                 min_length: int | None = None, **kwargs: Any):
        self.allow_blank = allow_blank
        self.trim_whitespace = trim_whitespace
        self.max_length = max_length
        self.min_length = min_length
        super().__init__(**kwargs)

    def run_validation(self, data: Any = empty) -> Any:
        if data == '' or (self.trim_whitespace and isinstance(data, str)
                          and data.strip() == ''):
            if not self.allow_blank:
                self.fail('blank')
            return ''
        return super().run_validation(data)

    def to_internal_value(self, data: Any) -> str:
        if isinstance(data, bool) or not isinstance(data, (str, int, float)):
            self.fail('invalid')
        value = str(data)
        value = value.strip() if self.trim_whitespace else value
        if self.max_length is not None and len(value) > self.max_length:
            self.fail('max_length', max_length=self.max_length)
        if self.min_length is not None and len(value) < self.min_length:
            self.fail('min_length', min_length=self.min_length)
        return value

    def to_representation(self, value: Any) -> str:
        return str(value)


class EmailField(CharField):
    """A text value that reads like an address."""

    default_error_messages = {
        'invalid': 'Geçerli bir e-posta adresi girin.',
    }

    PATTERN = re.compile(r'^[^@\s]+@[^@\s.]+(\.[^@\s.]+)+$')

    def to_internal_value(self, data: Any) -> str:
        value = super().to_internal_value(data)
        if not self.PATTERN.match(value):
            self.fail('invalid')
        return value


class SlugField(CharField):
    """A text value safe to put in a URL."""


class IntegerField(Field):
    """A whole number."""

    default_error_messages = {
        'invalid': 'Geçerli bir tam sayı giriniz.',
    }

    def __init__(self, *, max_value: int | None = None,
                 min_value: int | None = None, **kwargs: Any):
        self.max_value = max_value
        self.min_value = min_value
        super().__init__(**kwargs)

    def to_internal_value(self, data: Any) -> int:
        if isinstance(data, bool) or isinstance(data, (list, dict)):
            self.fail('invalid')
        try:
            return int(str(data))
        except (ValueError, TypeError):
            self.fail('invalid')

    def to_representation(self, value: Any) -> int:
        return int(value)


class BooleanField(Field):
    """A flag."""

    default_error_messages = {
        'invalid': 'Geçerli bir boolean değeri girin.',
    }

    TRUE_VALUES = {'t', 'T', 'y', 'Y', 'yes', 'Yes', 'YES', 'true', 'True',
                   'TRUE', 'on', 'On', 'ON', '1', 1, True}
    FALSE_VALUES = {'f', 'F', 'n', 'N', 'no', 'No', 'NO', 'false', 'False',
                    'FALSE', 'off', 'Off', 'OFF', '0', 0, 0.0, False}

    def to_internal_value(self, data: Any) -> bool:
        try:
            if data in self.TRUE_VALUES:
                return True
            if data in self.FALSE_VALUES:
                return False
        except TypeError:
            self.fail('invalid')
        self.fail('invalid')

    def to_representation(self, value: Any) -> bool:
        return bool(value)


class DateTimeField(Field):
    """A moment in time."""

    default_error_messages = {
        'invalid': 'Yanlış datetime formatı.',
    }

    def to_internal_value(self, data: Any) -> datetime:
        if isinstance(data, datetime):
            return data
        try:
            return datetime.fromisoformat(str(data).replace('Z', '+00:00'))
        except ValueError:
            self.fail('invalid')

    def to_representation(self, value: datetime) -> str:
        written = make_aware(value).isoformat()
        if written.endswith('+00:00'):
            written = written[:-6] + 'Z'
        return written


class UUIDField(Field):
    """A universally unique identifier."""

    default_error_messages = {
        'invalid': 'Geçersiz uuid değeri "{value}".',
    }

    def to_internal_value(self, data: Any) -> uuid.UUID:
        if isinstance(data, uuid.UUID):
            return data
        try:
            return uuid.UUID(str(data))
        except (ValueError, AttributeError):
            self.fail('invalid', value=data)

    def to_representation(self, value: Any) -> str:
        return str(value)


class ChoiceField(CharField):
    """A text value out of a fixed set."""

    default_error_messages = {
        'invalid_choice': 'Geçersiz seçenek "{input}".',
    }

    def __init__(self, choices: Sequence[tuple[Any, Any]], **kwargs: Any):
        self.choices = [choice[0] for choice in choices]
        super().__init__(**kwargs)

    def to_internal_value(self, data: Any) -> str:
        value = super().to_internal_value(data)
        if value not in self.choices:
            self.fail('invalid_choice', input=data)
        return value


class ImageField(Field):
    """An image stored next to the application."""

    default_error_messages = {
        'invalid': 'Gönderilen dosya bir imaj dosyası değil.',
    }

    def __init__(self, *, upload_to: Any = None, **kwargs: Any):
        self.upload_to = upload_to
        super().__init__(**kwargs)

    def to_internal_value(self, data: Any) -> str:
        if not hasattr(data, 'filename') and not hasattr(data, 'name'):
            self.fail('invalid')
        return save_uploaded_file(data, self.upload_to, self.row_for_path())

    def row_for_path(self) -> Any:
        """The row a stored file is named after, unsaved on a creation."""
        root = self.root
        if root.instance is not None:
            return root.instance
        return root.Meta.model()

    def to_representation(self, value: Any) -> str | None:
        request = self.context.get('request')
        location = f'/{value}'
        if request is not None:
            return request.build_absolute_uri(location)
        return location


class ReadOnlyField(Field):
    """A value a row publishes but never reads."""

    def __init__(self, **kwargs: Any):
        kwargs['read_only'] = True
        super().__init__(**kwargs)

    def to_representation(self, value: Any) -> Any:
        if isinstance(value, datetime):
            return DateTimeField().to_representation(value)
        if isinstance(value, uuid.UUID):
            return str(value)
        return value


class SerializerMethodField(Field):
    """A value the serializer works out itself."""

    def __init__(self, method_name: str | None = None, **kwargs: Any):
        self.method_name = method_name
        kwargs['read_only'] = True
        kwargs['source'] = '*'
        super().__init__(**kwargs)

    def bind(self, field_name: str, parent: Any) -> None:
        if self.method_name is None:
            self.method_name = f'get_{field_name}'
        super().bind(field_name, parent)

    def to_representation(self, value: Any) -> Any:
        return getattr(self.parent, self.method_name)(value)


class PrimaryKeyRelatedField(Field):
    """A row of another table, named by its primary key."""

    default_error_messages = {
        'does_not_exist': 'Geçersiz pk "{pk_value}" - nesne bulunamadı.',
        'incorrect_type': 'Yanlış tip. Pk değeri bekleniyor, '
                          'alınan {data_type}.',
    }

    def __init__(self, model: type, **kwargs: Any):
        self.model = model
        super().__init__(**kwargs)

    def to_internal_value(self, data: Any) -> Any:
        if isinstance(data, bool) or isinstance(data, (list, dict)):
            self.fail('incorrect_type', data_type=type(data).__name__)
        try:
            key = int(str(data))
        except (TypeError, ValueError):
            self.fail('incorrect_type', data_type=type(data).__name__)
        instance = self.context['session'].get(self.model, key)
        if instance is None:
            self.fail('does_not_exist', pk_value=data)
        return instance

    def to_representation(self, value: Any) -> Any:
        return value.pk


class ManyRelatedField(Field):
    """Rows of another table, named by their primary keys."""

    default_error_messages = {
        'not_a_list': 'Beklenen bir liste öğesi ama şunu aldı: '
                      '"{input_type}".',
        'empty': 'Bu liste boş olmamalı.',
    }

    def __init__(self, child_relation: PrimaryKeyRelatedField, **kwargs: Any):
        self.child_relation = child_relation
        super().__init__(**kwargs)

    def bind(self, field_name: str, parent: Any) -> None:
        super().bind(field_name, parent)
        self.child_relation.bind(field_name, parent)

    def get_value(self, dictionary: Any) -> Any:
        if isinstance(dictionary, MultiValueDict):
            # A repeated form field collapses into a list.
            values = dictionary.getlist(self.field_name)
            return values if values else empty
        return dictionary.get(self.field_name, empty)

    def to_internal_value(self, data: Any) -> list[Any]:
        if isinstance(data, (str, Mapping)) or not hasattr(data, '__iter__'):
            self.fail('not_a_list', input_type=type(data).__name__)
        return [self.child_relation.to_internal_value(item) for item in data]

    def to_representation(self, value: Iterable[Any]) -> list[Any]:
        return [self.child_relation.to_representation(item) for item in value]


class SerializerMetaclass(type):
    """Collects the fields a serializer declares, in the declared order."""

    def __new__(mcls, name: str, bases: tuple, attrs: dict) -> type:
        declared: dict[str, Field] = {}
        for base in reversed(bases):
            declared.update(getattr(base, '_declared_fields', {}))
        for key, value in list(attrs.items()):
            if isinstance(value, Field):
                declared[key] = attrs.pop(key)
        attrs['_declared_fields'] = declared
        return super().__new__(mcls, name, bases, attrs)


class BaseSerializer(Field):
    """What a serializer and a list of serializers share."""

    def __init__(self, instance: Any = None, data: Any = empty,
                 partial: bool = False, context: Mapping | None = None,
                 **kwargs: Any):
        self.instance = instance
        if data is not empty:
            self.initial_data = data
        self.partial = partial
        self._context = dict(context or {})
        self._fields: dict[str, Field] | None = None
        super().__init__(**kwargs)

    def __new__(cls, *args: Any, **kwargs: Any) -> Any:
        if kwargs.pop('many', False):
            return cls.many_init(*args, **kwargs)
        return super().__new__(cls)

    #: What a list of serializers is built with rather than its child.
    LIST_KWARGS = ('read_only', 'write_only', 'required', 'default',
                   'allow_null', 'source', 'label', 'context', 'partial')

    @classmethod
    def many_init(cls, *args: Any, **kwargs: Any) -> 'ListSerializer':
        list_kwargs = {key: value for key, value in kwargs.items()
                       if key in cls.LIST_KWARGS}
        child_kwargs = {key: value for key, value in kwargs.items()
                        if key in ('context', 'partial')}
        child = cls(*args, **child_kwargs)
        return ListSerializer(*args, child=child, **list_kwargs)

    @property
    def context(self) -> Mapping[str, Any]:
        if self._context or self.parent is None:
            return self._context
        return self.parent.context

    def is_valid(self, raise_exception: bool = False) -> bool:
        if not hasattr(self, '_validated_data'):
            try:
                self._validated_data = self.run_validation(self.initial_data)
                self._errors: Any = {}
            except ValidationError as exc:
                self._validated_data = {}
                self._errors = as_serializer_error(exc)
        if self._errors and raise_exception:
            raise ValidationError(self._errors)
        return not bool(self._errors)

    @property
    def errors(self) -> Any:
        return self._errors

    @property
    def validated_data(self) -> Any:
        return self._validated_data

    @property
    def data(self) -> Any:
        if self.instance is not None:
            return self.to_representation(self.instance)
        if hasattr(self, '_validated_data'):
            return self.to_representation(self._validated_data)
        return {}

    def save(self, **kwargs: Any) -> Any:
        validated_data = {**self.validated_data, **kwargs}
        if self.instance is not None:
            self.instance = self.update(self.instance, validated_data)
        else:
            self.instance = self.create(validated_data)
        return self.instance

    def create(self, validated_data: Mapping[str, Any]) -> Any:
        raise NotImplementedError('.create() must be overridden.')

    def update(self, instance: Any,
               validated_data: Mapping[str, Any]) -> Any:
        raise NotImplementedError('.update() must be overridden.')

    def validate(self, attrs: Any) -> Any:
        return attrs


class Serializer(BaseSerializer, metaclass=SerializerMetaclass):
    """Reads and publishes a mapping of named values."""

    default_error_messages = {
        'invalid': 'Geçersiz veri. Bir sözlük bekleniyor, ama var {datatype}.',
    }

    @property
    def fields(self) -> dict[str, Field]:
        """The fields of this serializer, built when first used."""
        if self._fields is None:
            fields = {}
            for name, field in self.get_fields().items():
                field.bind(name, self)
                fields[name] = field
            self._fields = fields
        return self._fields

    def get_fields(self) -> dict[str, Field]:
        return copy.deepcopy(self._declared_fields)

    @property
    def _writable_fields(self) -> list[Field]:
        return [field for field in self.fields.values()
                if not field.read_only]

    @property
    def _readable_fields(self) -> list[Field]:
        return [field for field in self.fields.values()
                if not field.write_only]

    def to_internal_value(self, data: Any) -> dict[str, Any]:
        if not isinstance(data, (Mapping, MultiValueDict)):
            raise ValidationError({
                'non_field_errors': [
                    self.error_messages['invalid'].format(
                        datatype=type(data).__name__),
                ],
            })

        validated: dict[str, Any] = {}
        errors: dict[str, Any] = {}
        for field in self._writable_fields:
            validate_method = getattr(
                self, f'validate_{field.field_name}', None)
            primitive_value = field.get_value(data)
            try:
                validated_value = field.run_validation(primitive_value)
                if validate_method is not None:
                    validated_value = validate_method(validated_value)
            except ValidationError as exc:
                errors[field.field_name] = exc.detail
            except SkipField:
                # A field the body left out contributes nothing.
                continue
            else:
                validated[field.source] = validated_value
        if errors:
            raise ValidationError(errors)
        return validated

    def to_representation(self, instance: Any) -> dict[str, Any]:
        published: dict[str, Any] = {}
        for field in self._readable_fields:
            try:
                attribute = field.get_attribute(instance)
            except SkipField:
                continue
            if attribute is None:
                published[field.field_name] = None
            else:
                published[field.field_name] = field.to_representation(
                    attribute)
        return published

    def run_validation(self, data: Any = empty) -> Any:
        is_empty_value, data = self.validate_empty_values(data)
        if is_empty_value:
            return data
        value = self.to_internal_value(data)
        try:
            self.run_validators(value)
            value = self.validate(value)
        except ValidationError as exc:
            raise ValidationError(as_serializer_error(exc))
        return value


class ListSerializer(BaseSerializer):
    """Reads and publishes a list of rows."""

    def __init__(self, *args: Any, child: Serializer, **kwargs: Any):
        self.child = child
        super().__init__(*args, **kwargs)
        self.child.bind('', self)

    def to_representation(self, data: Iterable[Any]) -> list[Any]:
        return [self.child.to_representation(item) for item in data]

    def to_internal_value(self, data: Any) -> list[Any]:
        return [self.child.run_validation(item) for item in data]

    @property
    def data(self) -> Any:
        if self.instance is not None:
            return self.to_representation(self.instance)
        if hasattr(self, '_validated_data'):
            return self.to_representation(self._validated_data)
        return []


FIELD_FOR_COLUMN_TYPE = (
    (Boolean, BooleanField),
    (DateTime, DateTimeField),
    (Integer, IntegerField),
    (Uuid, UUIDField),
    (Text, CharField),
    (String, CharField),
)


def build_model_field(model: type, field_name: str,
                      **kwargs: Any) -> Field:
    """Build the field a model attribute is read and published through."""
    mapper = inspect(model)
    attribute = mapper.attrs.get(field_name)

    if isinstance(attribute, ColumnProperty):
        return build_column_field(model, attribute.columns[0], field_name,
                                  **kwargs)
    if isinstance(attribute, RelationshipProperty):
        return build_relation_field(attribute, **kwargs)
    if isinstance(getattr(model, field_name, None), property):
        return ReadOnlyField(**kwargs)

    raise ValueError('Field name `{}` is not valid for model `{}`.'.format(
        field_name, model.__name__))


def build_column_field(model: type, column: Any, field_name: str,
                       **kwargs: Any) -> Field:
    """Build the field a column is read and published through."""
    info = dict(column.info)
    kwargs.setdefault('label', field_label(field_name))

    if column.primary_key or info.get('editable') is False:
        kwargs['read_only'] = True
        kwargs.pop('required', None)
    else:
        has_default = column.default is not None
        if column.nullable or info.get('blank') or has_default:
            kwargs.setdefault('required', False)
        if column.nullable:
            kwargs.setdefault('allow_null', True)

    field_class: type[Field] = CharField
    for column_type, candidate in FIELD_FOR_COLUMN_TYPE:
        if isinstance(column.type, column_type):
            field_class = candidate
            break

    if issubclass(field_class, CharField):
        length = getattr(column.type, 'length', None)
        if length is not None:
            kwargs.setdefault('max_length', length)
        if info.get('blank') and not kwargs.get('read_only'):
            kwargs.setdefault('allow_blank', True)
        if info.get('email'):
            field_class = EmailField
        if info.get('image'):
            field_class = ImageField
            kwargs.pop('max_length', None)
            kwargs.pop('allow_blank', None)
            kwargs['upload_to'] = info.get('upload_to')
    if info.get('choices') and not kwargs.get('read_only'):
        return ChoiceField(info['choices'], **kwargs)

    field = field_class(**kwargs)
    if column.unique and not field.read_only:
        field.validators.append(UniqueValidator(
            model, column.key,
            'Bu {} alanına sahip {} zaten mevcut.'.format(
                field_label(field_name), model_verbose_name(model)),
        ))
    return field


def build_relation_field(attribute: RelationshipProperty,
                         **kwargs: Any) -> Field:
    """Build the field a relationship is read and published through."""
    target = attribute.mapper.class_
    if attribute.uselist:
        # No column of the row makes rows of another table mandatory.
        kwargs.setdefault('label', field_label(attribute.key))
        kwargs.setdefault('required', False)
        return ManyRelatedField(PrimaryKeyRelatedField(target), **kwargs)

    column = next(iter(attribute.local_columns))
    kwargs.setdefault('label', field_label(attribute.key))
    if column.nullable:
        kwargs.setdefault('required', False)
        kwargs.setdefault('allow_null', True)
    return PrimaryKeyRelatedField(target, **kwargs)


class ModelSerializer(Serializer):
    """Reads and publishes the rows of one model."""

    def get_fields(self) -> dict[str, Field]:
        meta = self.Meta
        declared = copy.deepcopy(self._declared_fields)
        extra_kwargs = dict(getattr(meta, 'extra_kwargs', {}))
        read_only_fields = set(getattr(meta, 'read_only_fields', ()))

        fields: dict[str, Field] = {}
        for name in meta.fields:
            if name in declared:
                fields[name] = declared[name]
                continue
            kwargs = dict(extra_kwargs.get(name, {}))
            if name in read_only_fields:
                kwargs['read_only'] = True
            fields[name] = build_model_field(meta.model, name, **kwargs)
        return fields

    def create(self, validated_data: Mapping[str, Any]) -> Any:
        session = self.context['session']
        instance = self.Meta.model()
        return self._write(session, instance, validated_data)

    def update(self, instance: Any,
               validated_data: Mapping[str, Any]) -> Any:
        return self._write(self.context['session'], instance, validated_data)

    def _write(self, session: Any, instance: Any,
               validated_data: Mapping[str, Any]) -> Any:
        for attribute, value in validated_data.items():
            setattr(instance, attribute, value)
        if hasattr(instance, 'save'):
            return instance.save(session)
        session.add(instance)
        session.commit()
        return instance
