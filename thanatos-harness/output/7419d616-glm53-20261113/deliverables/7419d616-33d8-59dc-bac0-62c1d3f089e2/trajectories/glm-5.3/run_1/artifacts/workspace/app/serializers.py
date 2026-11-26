"""Serializers, reproducing the retired framework's document and errors.

A serializer declares its fields in order, validates the incoming document
into a mapping, and renders an object back into the same shape. Errors are
``{"field": ["message"]}`` in declared field order, and a non-object document
is reported against the ``non_field_errors`` key.
"""

from __future__ import annotations

import copy
from typing import Any, Mapping

from app import exceptions, fields, query, translation
from app.exceptions import ErrorDetail
from app.fields import empty  # noqa: F401  re-exported, the way DRF did

NON_FIELD_ERRORS_KEY = 'non_field_errors'


def unique_validator(model, session, name: str, label: str = None):
    """The check a unique column runs, naming the model in lower case."""
    from app import fields

    return fields.UniqueValidator(
        query.lookup(session, model),
        model_name=model.__name__.lower(),
        field_label=label if label is not None else name,
    )


def as_serializer_error(detail) -> dict:
    """The error mapping a document-level failure is coerced into.

    A mapping keeps its keys, every value a list of messages; a list becomes
    the non-field errors, and a string becomes the single non-field error.
    """
    if isinstance(detail, Mapping):
        return {
            key: value if isinstance(value, (list, Mapping)) else [value]
            for key, value in detail.items()
        }
    if isinstance(detail, list):
        return {NON_FIELD_ERRORS_KEY: detail}
    return {NON_FIELD_ERRORS_KEY: [detail]}


class Serializer(fields.Field):
    """The base of the documents the routes read and write."""

    def __init__(self, instance=None, data=empty, **kwargs):
        self.instance = instance
        if data is not empty:
            self.initial_data = data
        self.partial = kwargs.pop('partial', False)
        self._context = kwargs.pop('context', {})
        kwargs.pop('many', None)
        super().__init__(**kwargs)

    def __new__(cls, *args, **kwargs):
        if kwargs.pop('many', False):
            return cls.many_init(*args, **kwargs)
        return super().__new__(cls)

    LIST_SERIALIZER_KWARGS = (
        'read_only', 'write_only', 'required', 'default', 'initial', 'source',
        'label', 'help_text', 'style', 'error_messages', 'allow_empty',
        'max_length', 'instance', 'data', 'partial', 'context', 'allow_null',
    )

    @classmethod
    def many_init(cls, *args, **kwargs):
        """The list document of a collection, one child per row."""
        child_serializer = cls(*args, **kwargs)
        list_kwargs = {
            key: value for key, value in kwargs.items()
            if key in cls.LIST_SERIALIZER_KWARGS
        }
        list_kwargs['child'] = child_serializer
        return ListSerializer(*args, **list_kwargs)

    # -- fields ------------------------------------------------------------

    @property
    def fields(self):
        if not hasattr(self, '_fields'):
            self._fields = {}
            for name, field in self.get_fields().items():
                field.bind(field_name=name, parent=self)
                self._fields[name] = field
        return self._fields

    def get_fields(self) -> dict:
        """The declared fields, copied, then the model-derived ones.

        A field declared as a class attribute is a declared field; the ones a
        model column derives are built from the :attr:`model_fields` mapping.
        The order is the declared one when the serializer names it, and the
        declaration order of the declared fields otherwise.
        """
        declared = {}
        for klass in reversed(self.__class__.__mro__):
            for name, field in vars(klass).items():
                if isinstance(field, fields.Field) and name not in declared:
                    declared[name] = field

        fields_map = {}
        for name in self.get_field_names():
            if name in declared:
                fields_map[name] = copy.deepcopy(declared[name])
            else:
                fields_map[name] = self.build_model_field(name)
        return fields_map

    def get_field_names(self) -> list:
        """The names of the fields, the declared order first."""
        order = getattr(self, 'declared_fields_order', None)
        if order is not None:
            return list(order)

        names = self.declared_field_names()
        names.extend(name for name in getattr(self, 'model_fields', {})
                     if name not in names)
        return names

    @classmethod
    def declared_field_names(cls) -> list:
        """The names of the fields the serializer declares, in order."""
        names = []
        for klass in reversed(cls.__mro__):
            for name, field in vars(klass).items():
                if isinstance(field, fields.Field) and name not in names:
                    names.append(name)
        return names

    def build_model_field(self, name: str) -> fields.Field:
        """Build the field a model column declares, when it has one."""
        spec = getattr(self, 'model_fields', {}).get(name)
        if spec is None:
            raise exceptions.ImproperlyConfigured(
                'Field name `%s` is not valid for model `%s`.'
                % (name, self.model.__name__)
            )
        field_class, kwargs = spec
        return field_class(**dict(kwargs))

    @property
    def writable_fields(self):
        return [field for field in self.fields.values()
                if (field.write_only or not field.read_only)
                and field.field_name]

    @property
    def readable_fields(self):
        return [field for field in self.fields.values()
                if not field.write_only]

    # -- validation --------------------------------------------------------

    def to_internal_value(self, data):
        """The validated data, or a field-keyed error mapping."""
        if not isinstance(data, Mapping):
            raise exceptions.ValidationError({
                NON_FIELD_ERRORS_KEY: [
                    ErrorDetail(translation.format_message(
                        translation.gettext(
                            'Invalid data. Expected a dictionary, but got '
                            '{datatype}.'
                        ),
                        datatype=type(data).__name__,
                    ), code='invalid'),
                ],
            })

        validated = {}
        errors = {}
        for field in self.writable_fields:
            validate_method = getattr(
                self, 'validate_' + field.field_name, None)
            primitive_value = field.get_value(data)
            try:
                validated_value = field.run_validation(primitive_value)
                if validate_method is not None:
                    validated_value = validate_method(validated_value)
            except exceptions.ValidationError as exc:
                errors[field.field_name] = exc.detail
            except fields.SkipField:
                pass
            else:
                set_value(validated, field.source_attrs, validated_value)

        if errors:
            raise exceptions.ValidationError(errors)

        return validated

    def run_validation(self, data=empty):
        """The document-level validation of a single object.

        The errors the document-level validators and the ``validate`` method
        raise are coerced into an error mapping: a mapping's values become
        lists, a list becomes the non-field errors, and a string becomes the
        single non-field error.
        """
        (is_empty_value, data) = self.validate_empty_values(data)
        if is_empty_value:
            return data
        validated = self.to_internal_value(data)
        try:
            self.run_validators(validated)
            validated = self.validate(validated)
        except exceptions.ValidationError as exc:
            raise exceptions.ValidationError(
                detail=as_serializer_error(exc.detail))
        return validated

    def validate(self, attrs: dict) -> dict:
        return attrs

    # -- reading -----------------------------------------------------------

    def to_representation(self, instance) -> dict:
        document = {}
        for field in self.readable_fields:
            try:
                attribute = field.get_attribute(instance)
            except fields.SkipField:
                continue
            if attribute is None:
                document[field.field_name] = None
            else:
                document[field.field_name] = field.to_representation(attribute)
        return document

    # -- api ---------------------------------------------------------------

    @property
    def errors(self) -> dict:
        """The error mapping of the last validation, translated as rendered."""
        if not hasattr(self, '_errors'):
            raise AssertionError(
                'You must call `.is_valid()` before accessing `.errors`.'
            )
        detail = self._errors
        if (isinstance(detail, list) and len(detail) == 1
                and getattr(detail[0], 'code', None) == 'null'):
            # No data was passed at all.
            return {NON_FIELD_ERRORS_KEY: [
                ErrorDetail('No data provided', code='null')
            ]}
        return detail

    def is_valid(self, *, raise_exception: bool = False) -> bool:
        """Validate the initial data, reporting errors when asked to."""
        if not hasattr(self, 'initial_data'):
            raise AssertionError(
                'Cannot call `.is_valid()` as no `data=` keyword argument '
                'was passed when instantiating the serializer instance.'
            )

        if not hasattr(self, '_validated_data'):
            try:
                self._validated_data = self.run_validation(self.initial_data)
            except exceptions.ValidationError as exc:
                self._validated_data = {}
                self._errors = exc.detail
            else:
                self._errors = {}

        if self._errors and raise_exception:
            raise exceptions.ValidationError(self.errors)

        return not self._errors

    @property
    def validated_data(self) -> dict:
        if not hasattr(self, '_validated_data'):
            raise AssertionError(
                'You must call `.is_valid()` before accessing the '
                'validated data.'
            )
        return self._validated_data

    @property
    def data(self):
        if self.instance is None:
            raise AssertionError(
                'A serializer instance with no `instance=` argument has '
                'nothing to render.'
            )
        return self.to_representation(self.instance)

    def save(self, **kwargs):
        """Persist the validated data, filling in the extra attributes."""
        validated = {**self.validated_data, **kwargs}
        if self.instance is not None:
            self.instance = self.update(self.instance, validated)
        else:
            self.instance = self.create(validated)
        return self.instance

    def create(self, validated_data: dict):
        raise NotImplementedError('create() must be implemented.')

    def update(self, instance, validated_data: dict):
        raise NotImplementedError('update() must be implemented.')

    def __repr__(self) -> str:
        return '<%s(instance=%s)>' % (self.__class__.__name__, self.instance)


def set_value(dictionary: dict, keys: list, value: Any) -> None:
    if not keys:
        dictionary.update(value)
        return
    for key in keys[:-1]:
        dictionary = dictionary.setdefault(key, {})
    dictionary[keys[-1]] = value


class ModelSerializer(Serializer):
    """A serializer whose model columns declare the fields it carries.

    The columns are described by :attr:`model_fields`, a mapping of a field
    name onto the field class and its keyword arguments, exactly the fields the
    retired stack derived from the model itself. A column named in
    :attr:`unique_fields` runs the check a unique constraint carries, and a
    column named in :attr:`read_only_fields` never reads input.
    """

    model = None
    model_fields: dict = {}
    unique_fields: tuple = ()
    read_only_fields: tuple = ()

    def build_model_field(self, name: str) -> fields.Field:
        """Build the field a model column declares, when it has one."""
        spec = self.model_fields.get(name)
        if spec is None:
            raise exceptions.ImproperlyConfigured(
                'Field name `%s` is not valid for model `%s`.'
                % (name, self.model.__name__)
            )
        field_class, kwargs = spec
        kwargs = dict(kwargs)

        if name in self.unique_fields:
            kwargs.setdefault('validators', []).append(
                unique_validator(self.model, self.context['session'], name))

        if name in self.read_only_fields:
            kwargs['read_only'] = True
            kwargs.pop('required', None)

        related = kwargs.pop('related_model', None)
        session = self.context.get('session')
        if related is not None and session is not None and \
                not kwargs.get('read_only'):
            kwargs['queryset'] = query.lookup(session, related)

        return field_class(**kwargs)

    def create(self, validated_data: dict):
        """Build the row the validated data describes, relations included.

        A relation holding many rows cannot be set before the row itself
        exists, so those are set once it does, the way the retired stack's
        own default built one.
        """
        relations = self.pop_many_relations(validated_data)

        instance = self.model(**validated_data)
        instance = instance.save(self.context['session'])

        for name, value in relations.items():
            setattr(instance, name, value)
        return instance

    def update(self, instance, validated_data: dict):
        """Write the validated data onto the row it names."""
        relations = self.pop_many_relations(validated_data)

        for name, value in validated_data.items():
            setattr(instance, name, value)
        instance = instance.save(self.context['session'])

        for name, value in relations.items():
            setattr(instance, name, value)
        return instance

    def pop_many_relations(self, validated_data: dict) -> dict:
        """Take the relations holding many rows out of the validated data."""
        relations = {}
        for name, field in self.fields.items():
            if isinstance(field, fields.ManyRelatedField) and \
                    name in validated_data:
                relations[name] = validated_data.pop(name)
        return relations


class ListSerializer(Serializer):
    """A list of documents, one per row of the collection."""

    child = None
    many = True

    default_error_messages = {
        'not_a_list': 'Expected a list of items but got type "{input_type}".',
        'empty': 'This list may not be empty.',
    }

    def __init__(self, *args, **kwargs):
        self.child = kwargs.pop('child', None)
        self.allow_empty = kwargs.pop('allow_empty', True)
        super().__init__(*args, **kwargs)
        self.child.bind(field_name='', parent=self)

    def get_value(self, dictionary):
        if isinstance(dictionary, Mapping):
            return dictionary.get(self.field_name, empty)
        return empty

    def to_internal_value(self, data):
        if not isinstance(data, list):
            raise exceptions.ValidationError({
                NON_FIELD_ERRORS_KEY: [
                    ErrorDetail(translation.format_message(
                        translation.gettext(self.error_messages['not_a_list']),
                        input_type=type(data).__name__,
                    ), code='not_a_list'),
                ],
            })
        if not self.allow_empty and len(data) == 0:
            self.fail('empty')
        return [self.child.run_validation(item) for item in data]

    def to_representation(self, data) -> list:
        return [self.child.to_representation(item) for item in data]

    @property
    def data(self):
        if self.instance is None:
            raise AssertionError(
                'A serializer instance with no `instance=` argument has '
                'nothing to render.'
            )
        return self.to_representation(self.instance)
