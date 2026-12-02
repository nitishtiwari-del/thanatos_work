"""Pydantic-style model and schema layer for the FastAPI port.

The field declaration tuple is load-bearing: the port emits validation errors in
THIS order so the error envelope keys match the APIFairy/marshmallow source,
never body order.
"""

# Declared field order, mirrored from the source marshmallow schema. Error keys
# follow this order, not the order fields appear in a request body.
USER_FIELDS = ("username", "email", "password")
USER_OPTIONAL = ("about_me",)
TOKEN_FIELDS = ("access_token",)
TOKEN_OPTIONAL = ("refresh_token",)


class ValidationError(Exception):
    """Carries a field -> [messages] mapping, the marshmallow errors shape."""

    def __init__(self, errors):
        super().__init__("validation failed")
        self.errors = errors


class IntegrityError(Exception):
    """Raised by the session on a duplicate unique column."""

    def __init__(self, column):
        super().__init__("integrity error")
        self.column = column


def _check_username(value):
    msgs = []
    if not isinstance(value, str) or value == "":
        msgs.append("Length must be between 3 and 64.")
    elif len(value) < 3 or len(value) > 64:
        msgs.append("Length must be between 3 and 64.")
    elif not value[0].isalpha():
        msgs.append("Username must start with a letter")
    return msgs


def _check_email(value):
    msgs = []
    if not isinstance(value, str) or value == "":
        msgs.append("Not a valid email address.")
    elif "@" not in value:
        msgs.append("Not a valid email address.")
    elif len(value) > 120:
        msgs.append("Longer than maximum length 120.")
    return msgs


def _check_password(value):
    msgs = []
    if not isinstance(value, str):
        msgs.append("Not a valid string.")
    elif len(value) < 3:
        msgs.append("Shorter than minimum length 3.")
    return msgs


def _check_access_token(value):
    msgs = []
    if not isinstance(value, str) or value == "":
        msgs.append("Missing data for required field.")
    return msgs


_USER_CHECKS = {
    "username": _check_username,
    "email": _check_email,
    "password": _check_password,
}

_TOKEN_CHECKS = {"access_token": _check_access_token}


def _validate(fields, optional, checks, body):
    """Validate a body the marshmallow way: errors assembled in declared field
    order, a missing required field reported first, optional absent field
    dropped. The port iterates the declared tuple, never the body, so the error
    key order matches the source."""
    errors = {}
    for field in fields:
        if field not in body:
            errors[field] = ["Missing data for required field."]
            continue
        msgs = checks[field](body[field])
        if msgs:
            errors[field] = msgs
    if errors:
        raise ValidationError(errors)

    cleaned = {field: body[field] for field in fields}
    for field in optional:
        if field in body and isinstance(body[field], str):
            cleaned[field] = body[field]
    return cleaned


def validate_user(body):
    return _validate(USER_FIELDS, USER_OPTIONAL, _USER_CHECKS, body)


def validate_token(body):
    cleaned = _validate(TOKEN_FIELDS, TOKEN_OPTIONAL, _TOKEN_CHECKS, body)
    if "refresh_token" in body and isinstance(body["refresh_token"], str):
        cleaned["refresh_token"] = body["refresh_token"]
    return cleaned


def represent_user(row):
    """Render a row as schema.dump does: id first, declared fields in order
    (password load_only so never dumped), an absent optional field OMITTED rather
    than serialised as null."""
    out = {"id": row["id"], "username": row["username"], "email": row["email"]}
    for field in USER_OPTIONAL:
        if field in row:
            out[field] = row[field]
    return out
