"""The DRF serializer layer, re-created faithfully and offline.

The field declaration order here is the observable contract of the error
envelope: DRF keys validation errors in this order, never in request-body order.
"""

# Declaration order is load-bearing: DRF emits field errors in THIS order.
FIELDS = ("title", "amount", "tags")
OPTIONAL = ("note",)


class ValidationError(Exception):
    """Carries a field -> [messages] mapping, DRF's errors shape."""

    def __init__(self, errors):
        super().__init__("validation failed")
        self.errors = errors


def _validate_title(value):
    msgs = []
    if not isinstance(value, str) or value == "":
        msgs.append("This field may not be blank.")
    elif len(value) > 50:
        msgs.append("Ensure this field has no more than 50 characters.")
    return msgs


def _validate_amount(value):
    msgs = []
    if not isinstance(value, (int, float)) or isinstance(value, bool):
        msgs.append("A valid number is required.")
    elif value < 0:
        msgs.append("Ensure this value is greater than or equal to 0.")
    return msgs


def _validate_tags(value):
    msgs = []
    if not isinstance(value, list):
        msgs.append("Expected a list of items.")
    else:
        for item in value:
            if not isinstance(item, str):
                msgs.append("Each tag must be a string.")
                break
    return msgs


_VALIDATORS = {
    "title": _validate_title,
    "amount": _validate_amount,
    "tags": _validate_tags,
}


def validate_create(body):
    """Validate a create body, returning cleaned data or raising DRF-shaped errors.

    Errors are assembled in FIELDS declaration order, never in body order, which
    is exactly what DRF does. A missing required field reports the DRF
    'required' message; a present field runs its type and bound validators.
    """
    errors = {}
    for field in FIELDS:
        if field not in body:
            errors[field] = ["This field is required."]
            continue
        msgs = _VALIDATORS[field](body[field])
        if msgs:
            errors[field] = msgs
    if errors:
        raise ValidationError(errors)

    cleaned = {field: body[field] for field in FIELDS}
    # An optional field that is absent is OMITTED, never rendered as null.
    for field in OPTIONAL:
        if field in body and isinstance(body[field], str):
            cleaned[field] = body[field]
    return cleaned


def represent(row):
    """Render a stored row the way serializer.data does: declared keys in order,
    the id first, and absent optional fields omitted rather than nulled."""
    out = {"id": row["id"]}
    for field in FIELDS:
        out[field] = row[field]
    for field in OPTIONAL:
        if field in row:
            out[field] = row[field]
    return out
