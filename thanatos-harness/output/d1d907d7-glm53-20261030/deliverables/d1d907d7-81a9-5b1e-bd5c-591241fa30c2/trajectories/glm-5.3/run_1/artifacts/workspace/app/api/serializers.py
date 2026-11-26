"""The serializers that turn the models of the project into JSON and back."""
from app.api.datastructures import empty
from app.api.exceptions import ValidationError
from app.api.fields import (BooleanField, CharField, DateTimeField, EmailField,
                            Field, ImageField, IntegerField, ManyRelatedField,
                            PrimaryKeyRelatedField, ReadOnlyField, SkipField,
                            SlugField)
from app.i18n import gettext


def as_serializer_error(exc):
    """Return the errors of a validation error as a field to messages mapping."""
    detail = getattr(exc, 'detail', None)
    if detail is None:
        detail = exc
    return detail


class UniqueValidator:
    """Refuses a value another row of the model already stores."""

    requires_context = True
    message = '{model_name} with this {field_label} already exists.'

    def __init__(self, queryset=None, message=None, field=None):
        self.queryset = queryset
        self.message = message or self.message
        self.field = field

    def __call__(self, value, field):
        queryset = self.queryset or self._queryset(field)
        name = field.source if hasattr(field, 'source') else field.field_name

        instance = getattr(field.root, 'instance', None)
        if instance is not None and instance.pk is not None:
            queryset = queryset.exclude(pk=instance.pk)

        if queryset.filter(**{name: value}).exists():
            raise ValidationError(self.message)

    def _queryset(self, field):
        model = getattr(field.parent, 'model', None)
        return model.objects if model is not None else None


class BindingDict(dict):
    """The fields of a serializer, bound to it when they are set."""

    def __init__(self, serializer):
        super().__init__()
        self.serializer = serializer

    def __setitem__(self, key, value):
        value.bind(key, self.serializer)
        super().__setitem__(key, value)


class Serializer(Field):
    """Serializes the rows of a model into JSON and back."""

    default_error_messages = {
        'invalid': 'Invalid data. Expected a dictionary, but got {datatype}.',
    }

    def __new__(cls, *args, **kwargs):
        if kwargs.pop('many', False):
            return cls.many_init(*args, **kwargs)
        return super().__new__(cls)

    def __init__(self, instance=None, data=empty, **kwargs):
        self.instance = instance
        self.initial_data = data
        self.partial = kwargs.pop('partial', False)
        self.context = kwargs.pop('context', {})
        kwargs.pop('many', None)
        super().__init__(**kwargs)

        self._validated_data = None
        self._errors = None
        self._fields = None

    def __class_getitem__(cls, *args, **kwargs):
        return cls

    # Fields
    @classmethod
    def many_init(cls, *args, **kwargs):
        """Return the serializer that serializes several rows."""
        allow_empty = kwargs.pop('allow_empty', True)
        child = cls(*args, **kwargs)
        list_kwargs = {'child': child, 'allow_empty': allow_empty}
        list_kwargs.update({
            key: value for key, value in kwargs.items()
            if key in ('instance', 'data', 'label', 'style', 'source',
                       'read_only', 'context', 'partial')
        })
        if args:
            list_kwargs['instance'] = args[0]
        return ListSerializer(**list_kwargs)

    @property
    def fields(self):
        """Return the fields of the serializer, bound to it."""
        if self._fields is None:
            self._fields = BindingDict(self)
            for name, field in self.get_fields().items():
                self._fields[name] = field
        return self._fields

    def get_fields(self):
        """Return the fields of the serializer, by their name."""
        fields = {}
        for name, field in self.declared_fields().items():
            fields[name] = field
        return fields

    @classmethod
    def declared_fields(cls):
        """Return the fields the serializer declares itself."""
        fields = {}
        for klass in reversed(cls.__mro__):
            for name, value in vars(klass).items():
                if isinstance(value, Field) and name != 'parent':
                    fields[name] = value
        return fields

    @property
    def writable_fields(self):
        """Return the fields the client may write."""
        return [field for field in self.fields.values() if not field.read_only]

    @property
    def readable_fields(self):
        """Return the fields the client may read."""
        return [field for field in self.fields.values() if not field.write_only]

    # Validating
    def to_internal_value(self, data):
        """Return the validated value of the incoming data."""
        if not isinstance(data, dict):
            message = gettext(self.default_error_messages['invalid']).format(
                datatype=type(data).__name__)
            raise ValidationError({'non_field_errors': [message]})

        validated = {}
        errors = {}

        for field in self.writable_fields:
            method = getattr(self, 'validate_{}'.format(field.field_name), None)
            value = field.get_value(data)
            try:
                validated_value = field.run_validation(value)
                if method is not None:
                    validated_value = method(validated_value)
            except ValidationError as exc:
                errors[field.field_name] = as_serializer_error(exc)
            except SkipField:
                continue
            else:
                validated[field.source] = validated_value

        if errors:
            raise ValidationError(errors)
        return validated

    def run_validation(self, data=empty):
        """Validate the incoming data of the serializer."""
        is_empty, data = self.validate_empty_values(data)
        if is_empty:
            return data

        value = self.to_internal_value(data)
        self.run_validators(value)
        return self.validate(value)

    def validate(self, attrs):
        """Validate the fields of the serializer as a whole."""
        return attrs

    def is_valid(self, raise_exception=False):
        """Return whether the incoming data is valid, collecting every error."""
        if self.initial_data is empty:
            self._validated_data = {}
            self._errors = {}
            return True

        try:
            self._validated_data = self.run_validation(self.initial_data)
        except ValidationError as exc:
            self._validated_data = {}
            self._errors = as_serializer_error(exc)
            if isinstance(self._errors, (str, list)):
                self._errors = {'non_field_errors': self._errors}
        else:
            self._errors = {}

        if self._errors and raise_exception:
            raise ValidationError(self._errors)
        return not self._errors

    @property
    def validated_data(self):
        """Return the validated data of the last validation."""
        if self._validated_data is None:
            raise AssertionError('The serializer has not been validated yet.')
        return self._validated_data

    @property
    def errors(self):
        """Return the errors of the last validation."""
        if self._errors is None:
            raise AssertionError('The serializer has not been validated yet.')
        return self._errors

    # Saving
    def save(self, **kwargs):
        """Create or update the row of the validated data."""
        if self._validated_data is None:
            raise AssertionError('The serializer has not been validated yet.')

        validated = dict(self.validated_data)
        validated.update(kwargs)

        if self.instance is not None:
            self.instance = self.update(self.instance, validated)
        else:
            self.instance = self.create(validated)
        return self.instance

    def create(self, validated_data):
        """Create the row of the validated data."""
        raise NotImplementedError('create() must be implemented')

    def update(self, instance, validated_data):
        """Update the row of the validated data."""
        raise NotImplementedError('update() must be implemented')

    # Rendering
    def to_representation(self, instance):
        """Return the JSON of a row."""
        data = {}
        for field in self.readable_fields:
            try:
                attribute = field.get_attribute(instance)
            except (SkipField, AttributeError, TypeError):
                continue
            data[field.field_name] = field.to_representation(attribute)
        return data

    @property
    def data(self):
        """Return the JSON of the row, or of the rows."""
        if self.instance is not None and isinstance(self.instance, (list, tuple)):
            return [self.to_representation(item) for item in self.instance]
        return self.to_representation(self.instance)

    def __repr__(self):
        return '<{}>'.format(type(self).__name__)


class ListSerializer(Field):
    """Serializes several rows."""

    child = None

    def __init__(self, instance=None, data=empty, **kwargs):
        self.child = kwargs.pop('child', None)
        self.allow_empty = kwargs.pop('allow_empty', True)
        self.partial = kwargs.pop('partial', False)
        self.context = kwargs.pop('context', {}) or {}
        super().__init__(**kwargs)
        self.instance = instance
        self.initial_data = data
        self._validated_data = None
        self._errors = None

    @property
    def data(self):
        """Return the JSON of every row."""
        if self.instance is None:
            return []
        return self.to_representation(self.instance)

    def to_representation(self, data):
        """Return the JSON of every row."""
        return [self.child.to_representation(item) for item in data]

    @property
    def fields(self):
        """Return the fields of the row the list holds."""
        return self.child.fields

    def __repr__(self):
        return '<{} of {}>'.format(type(self).__name__, self.child)


class ModelSerializer(Serializer):
    """A serializer whose fields the model of the instance describes."""

    model = None
    meta = None

    def __init__(self, *args, **kwargs):
        self.model = getattr(getattr(type(self), 'Meta', None), 'model', None)
        super().__init__(*args, **kwargs)

    def get_fields(self):
        """Return the fields the model of the serializer describes."""
        meta = getattr(type(self), 'Meta', None)
        model = getattr(meta, 'model', None)
        fields = getattr(meta, 'fields', None)
        read_only = set(getattr(meta, 'read_only_fields', ()) or ())
        extra = getattr(meta, 'extra_kwargs', {}) or {}

        if model is None or fields is None:
            return super().get_fields()

        declared = self.declared_fields()
        built = {}
        for name in fields:
            if name in declared:
                built[name] = declared[name]
                continue
            built[name] = self.build_model_field(name, model, read_only, extra)
        return built

    def build_model_field(self, name, model, read_only, extra):
        """Return the field the model describes a name with."""
        from core.models.meta import field_info

        try:
            info = field_info(model, name)
        except ValueError:
            return ReadOnlyField()

        if info.is_relation:
            return self.build_relation_field(name, info, extra)

        return self.build_column_field(name, info, read_only, extra)

    def build_relation_field(self, name, info, extra):
        """Return the field a relation of the model is written with."""
        related = info.related_model
        if related is None:
            return ReadOnlyField()

        if isinstance(related, str):
            from core.models import get_model

            related = get_model(related.replace('_id', '').capitalize()) or related

        if info.to_many:
            field = ManyRelatedField(
                child_relation=PrimaryKeyRelatedField(queryset=related.objects),
                required=self._required(info),
                **extra.get(name, {}))
        else:
            field = PrimaryKeyRelatedField(
                queryset=related.objects,
                required=self._required(info),
                allow_null=info.nullable,
                **extra.get(name, {}))

        field.label = self._label(info)
        return field

    def build_column_field(self, name, info, read_only, extra):
        """Return the field a column of the model is written with."""
        extra_kwargs = dict(extra.get(name, {}))
        kwargs = {'required': self._required(info),
                  'allow_null': info.nullable}

        if info.kind == 'boolean':
            field = BooleanField(**dict(kwargs, **extra_kwargs))
        elif info.kind == 'integer':
            field = IntegerField(**dict(kwargs, **extra_kwargs))
        elif info.kind == 'datetime':
            field = DateTimeField(**dict(kwargs, **extra_kwargs))
        elif info.kind in ('string', 'text') and 'image' in name:
            field = ImageField(**dict(kwargs, **extra_kwargs))
        elif info.kind == 'string' and 'email' in name:
            field = EmailField(**dict(kwargs, **extra_kwargs))
        elif info.kind == 'string' and 'slug' in name:
            field = SlugField(**dict(kwargs, **extra_kwargs))
        else:
            kwargs['allow_blank'] = info.blank
            field = CharField(**dict(kwargs, **extra_kwargs))

        if info.max_length is not None and isinstance(field, CharField):
            field.max_length = info.max_length
        elif info.max_length is not None and isinstance(field, ImageField):
            field.max_length = 100

        field.label = self._label(info)

        if name in read_only or not info.editable or field.read_only:
            field.read_only = True
            field.required = False
            return field

        if info.unique:
            field.validators.append(self._unique_validator(info.model, name, info))

        return field

    def _label(self, info):
        """Return the label of a field of the model, in the negotiated language."""
        from app.i18n import capfirst, gettext

        return capfirst(gettext(info.verbose_name))

    def _required(self, info):
        """Return whether a field has to be written."""
        return not (info.has_default or info.nullable or info.blank)

    def _unique_validator(self, model, name, info):
        """Return the validator that refuses a value another row stores."""
        message = gettext('{model_name} with this {field_label} already exists.'
                         ).format(model_name=model.__name__.lower(),
                                  field_label=info.verbose_name)
        return UniqueValidator(queryset=model.objects, message=message)

    def create(self, validated_data):
        """Create the row of the validated data."""
        return self.model.objects.create(**validated_data)

    def update(self, instance, validated_data):
        """Update the row of the validated data."""
        for name, value in validated_data.items():
            setattr(instance, name, value)
        instance.save()
        return instance
