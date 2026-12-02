"""The marshmallow schema layer, re-created faithfully and offline.

The field declaration order here is the observable contract of the error
envelope: marshmallow with Meta.ordered keys validation errors in this order,
never in request-body order. The user schema validates username, then email,
then password; the token schema validates access_token, then refresh_token.
"""

# Declaration order is load-bearing: marshmallow emits field errors in THIS order.
USER_FIELDS = ("username", "email", "password")
USER_OPTIONAL = ("about_me",)
TOKEN_FIELDS = ("access_token",)
TOKEN_OPTIONAL = ("refresh_token",)


class ValidationError(Exception):
    """Carries a field -> [messages] mapping, marshmallow's errors shape."""

    def __init__(self, errors):
        super().__init__("validation failed")
        self.errors = errors


def _validate_username(value):
    msgs = []
    if not isinstance(value, str) or value == "":
        msgs.append("Length must be between 3 and 64.")
    elif len(value) < 3 or len(value) > 64:
        msgs.append("Length must be between 3 and 64.")
    elif not value[0].isalpha():
        msgs.append("Username must start with a letter")
    return msgs


def _validate_email(value):
    msgs = []
    if not isinstance(value, str) or value == "":
        msgs.append("Not a valid email address.")
    elif "@" not in value:
        msgs.append("Not a valid email address.")
    elif len(value) > 120:
        msgs.append("Longer than maximum length 120.")
    return msgs


def _validate_password(value):
    msgs = []
    if not isinstance(value, str):
        msgs.append("Not a valid string.")
    elif len(value) < 3:
        msgs.append("Shorter than minimum length 3.")
    return msgs


def _validate_access_token(value):
    msgs = []
    if not isinstance(value, str) or value == "":
        msgs.append("Missing data for required field.")
    return msgs


_USER_VALIDATORS = {
    "username": _validate_username,
    "email": _validate_email,
    "password": _validate_password,
}

_TOKEN_VALIDATORS = {
    "access_token": _validate_access_token,
}


def _validate(fields, optional, validators, body):
    """Validate a body the marshmallow way: errors assembled in declared field
    order, never in body order. A missing required field reports the marshmallow
    'Missing data for required field.' message; a present field runs its
    validators. An absent optional field is simply skipped.
    """
    errors = {}
    for field in fields:
        if field not in body:
            errors[field] = ["Missing data for required field."]
            continue
        msgs = validators[field](body[field])
        if msgs:
            errors[field] = msgs
    if errors:
        raise ValidationError(errors)

    cleaned = {field: body[field] for field in fields}
    for field in optional:
        # An absent optional field is OMITTED from the load, never nulled.
        if field in body and isinstance(body[field], str):
            cleaned[field] = body[field]
    return cleaned


def validate_user(body):
    return _validate(USER_FIELDS, USER_OPTIONAL, _USER_VALIDATORS, body)


def validate_token(body):
    cleaned = _validate(TOKEN_FIELDS, TOKEN_OPTIONAL, _TOKEN_VALIDATORS, body)
    # refresh_token is optional and carries through when supplied as a string.
    if "refresh_token" in body and isinstance(body["refresh_token"], str):
        cleaned["refresh_token"] = body["refresh_token"]
    return cleaned


def represent_user(row):
    """Render a stored user as schema.dump does: id first, declared fields in
    order (password load_only so never dumped), an absent optional field OMITTED
    rather than serialised as null."""
    out = {"id": row["id"], "username": row["username"], "email": row["email"]}
    for field in USER_OPTIONAL:
        if field in row:
            out[field] = row[field]
    return out
