"""SQLAlchemy-style declarative model and Pydantic-style schema layer.

The field declaration tuple is load-bearing: the port emits validation errors in
THIS order so the error envelope keys match the DRF source, never body order.
"""

# Declared field order, mirrored from the source serializer. Error keys follow
# this order, not the order fields appear in a request body.
FIELDS = ("title", "amount", "tags")
OPTIONAL = ("note",)


class ValidationError(Exception):
    """Carries a field -> [messages] mapping, the DRF errors shape."""

    def __init__(self, errors):
        super().__init__("validation failed")
        self.errors = errors


class IntegrityError(Exception):
    """Raised by the session on a duplicate unique column."""

    def __init__(self, column):
        super().__init__("integrity error")
        self.column = column


def _check_title(value):
    msgs = []
    if not isinstance(value, str) or value == "":
        msgs.append("This field may not be blank.")
    elif len(value) > 50:
        msgs.append("Ensure this field has no more than 50 characters.")
    return msgs


def _check_amount(value):
    msgs = []
    if not isinstance(value, (int, float)) or isinstance(value, bool):
        msgs.append("A valid number is required.")
    elif value < 0:
        msgs.append("Ensure this value is greater than or equal to 0.")
    return msgs


def _check_tags(value):
    msgs = []
    if not isinstance(value, list):
        msgs.append("Expected a list of items.")
    else:
        for item in value:
            if not isinstance(item, str):
                msgs.append("Each tag must be a string.")
                break
    return msgs


_CHECKS = {"title": _check_title, "amount": _check_amount, "tags": _check_tags}


def validate_create(body):
    """Validate a create body the DRF way: errors assembled in declared field
    order, a missing required field reported first, optional absent field dropped."""
    errors = {}
    for field in FIELDS:
        if field not in body:
            errors[field] = ["This field is required."]
            continue
        msgs = _CHECKS[field](body[field])
        if msgs:
            errors[field] = msgs
    if errors:
        raise ValidationError(errors)

    cleaned = {field: body[field] for field in FIELDS}
    for field in OPTIONAL:
        if field in body and isinstance(body[field], str):
            cleaned[field] = body[field]
    return cleaned


def represent(row):
    """Render a row as serializer.data does: id first, declared fields in order,
    an absent optional field OMITTED rather than serialised as null."""
    out = {"id": row["id"]}
    for field in FIELDS:
        out[field] = row[field]
    for field in OPTIONAL:
        if field in row:
            out[field] = row[field]
    return out
