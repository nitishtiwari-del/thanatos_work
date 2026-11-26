"""The description of the fields of a model, the way the serializers read them."""
from sqlalchemy import types

#: The fields Django declared ``blank``, keyed by model name. A text field
#: that is not in this mapping may not be written empty.
BLANK_FIELDS = {
    'User': ('name', 'surname', 'image', 'about_me', 'linkedin', 'github'),
    'Category': ('description', 'content'),
    'Article': ('description', 'content', 'image'),
    'Comment': ('content',),
    'Message': (),
    'Slider': ('description', 'link', 'image'),
    'PageVisit': ('ip_address', 'user_agent', 'referrer', 'language', 'browser',
                  'os', 'device_brand', 'device_model', 'ga_client_id',
                  'ga_session_id', 'gads_id', 'gpi_uid', 'content_id'),
    'ActivationCode': (),
    'ContentType': (),
    'Token': (),
}

#: The msgid of the name of a field, when it is not the name of the field.
FIELD_MSGIDS = {'id': 'ID', 'password': 'password'}


class FieldInfo:
    """Everything the serializers need to know about a field of a model."""

    def __init__(self, name, kind, model, max_length=None, nullable=False,
                 has_default=False, default=None, unique=False, primary_key=False,
                 blank=False, to_many=False, related_model=None, editable=True):
        self.name = name
        self.kind = kind
        self.model = model
        self.max_length = max_length
        self.nullable = nullable
        self.has_default = has_default
        self.default = default
        self.unique = unique
        self.primary_key = primary_key
        self.blank = blank
        self.to_many = to_many
        self.related_model = related_model
        self.editable = editable

    @property
    def is_relation(self):
        """Return whether the field points at another model."""
        return self.kind == 'relation'

    @property
    def is_text(self):
        """Return whether the field holds text."""
        return self.kind in ('string', 'text')

    @property
    def verbose_name(self):
        """Return the msgid of the name of the field."""
        return FIELD_MSGIDS.get(self.name, self.name.replace('_', ' '))

    def __repr__(self):
        return '<FieldInfo {} {}>'.format(self.name, self.kind)


def _kind_of(column):
    """Return the kind of a SQLAlchemy column."""
    if isinstance(column.type, (types.BigInteger, types.Integer, types.SmallInteger)):
        return 'integer'
    if isinstance(column.type, types.Boolean):
        return 'boolean'
    if isinstance(column.type, types.DateTime):
        return 'datetime'
    if isinstance(column.type, types.Date):
        return 'date'
    if isinstance(column.type, types.Time):
        return 'time'
    if isinstance(column.type, (types.Numeric, types.Float)):
        return 'decimal'
    if isinstance(column.type, types.Text):
        return 'text'
    if isinstance(column.type, types.String):
        return 'string'
    if isinstance(column.type, types.Enum):
        return 'choice'
    return 'field'


def _related_model_of(model, name):
    """Return the model a relationship of ``model`` points at."""
    from core.lookups import relationships_of

    relationship = relationships_of(model).get(name)
    return relationship.mapper.class_ if relationship is not None else None


def field_info(model, name):
    """Return the description of a field of a model."""
    from core.lookups import columns_of, mapper_of, relationships_of

    relationships = relationships_of(model)
    columns = columns_of(model)

    if name in relationships:
        relationship = relationships[name]
        return FieldInfo(
            name, 'relation', model, to_many=relationship.uselist,
            related_model=relationship.mapper.class_,
            nullable=bool(relationship.local_remote_pairs
                          and all(column.nullable for column, _remote
                                  in relationship.local_remote_pairs
                                  if column.table is model.__table__)),
        )

    if name in columns:
        return _column_info(model, name, columns[name])

    mapper = mapper_of(model)
    if mapper is not None:
        for pair in mapper.relationships.values():
            for local, _remote in pair.local_remote_pairs or []:
                if local.name == name:
                    return _column_info(model, name, local)

    raise ValueError('The field {!r} is not a field of {!r}'.format(
        name, getattr(model, '__name__', model)))


def _column_info(model, name, column):
    """Return the description of a column of a model."""
    primary_key = column.primary_key
    kind = 'relation' if column.foreign_keys else _kind_of(column)
    related = None
    if column.foreign_keys:
        related = list(column.foreign_keys)[0].column.table.name

    default = column.default
    has_default = default is not None and default.is_scalar
    default_value = default.arg if has_default else None
    # A column the model fills in itself, a timestamp or a code, is not one
    # the client writes.
    filled_by_model = default is not None and default.is_callable

    return FieldInfo(
        name, kind, model,
        max_length=getattr(column.type, 'length', None),
        nullable=column.nullable,
        has_default=has_default,
        default=default_value,
        unique=bool(column.unique) or bool(column.primary_key),
        primary_key=primary_key,
        blank=name in BLANK_FIELDS.get(model.__name__, ()),
        related_model=related,
        editable=not primary_key and not filled_by_model,
    )


def model_fields(model):
    """Return the description of every field of a model, keyed by name."""
    from core.lookups import columns_of, relationships_of

    fields = {}
    for name, column in columns_of(model).items():
        if column.foreign_keys:
            continue
        fields[name] = _column_info(model, name, column)

    for name in relationships_of(model):
        try:
            fields[name] = field_info(model, name)
        except ValueError:
            continue
    return fields
