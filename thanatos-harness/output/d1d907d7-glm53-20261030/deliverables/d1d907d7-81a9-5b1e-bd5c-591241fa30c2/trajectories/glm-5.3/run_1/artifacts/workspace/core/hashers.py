"""Password hashing, keeping the stored passwords of the project valid."""
import hashlib
import secrets

PBKDF2_ITERATIONS = 100000
ALGORITHM = 'pbkdf2_sha256'
DIGEST = hashlib.sha256


def get_random_string(length=12, allowed_chars=(
        'abcdefghijklmnopqrstuvwxyz' 'ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789')):
    """Return a random string of ``length`` characters."""
    return ''.join(secrets.choice(allowed_chars) for _ in range(length))


def salt():
    """Return the salt a hashed password uses."""
    return get_random_string(12)


def encode(password, salt_value=None, iterations=None):
    """Return the encoding of a password, ``pbkdf2_sha256$iterations$salt$hash``."""
    if salt_value is None:
        salt_value = salt()
    if iterations is None:
        iterations = PBKDF2_ITERATIONS
    if not isinstance(password, (bytes, bytearray)):
        password = str(password).encode('utf-8')
    digest = hashlib.pbkdf2_hmac(
        DIGEST().name, password, str(salt_value).encode('utf-8'), int(iterations))
    return '{}${}${}${}'.format(ALGORITHM, int(iterations), salt_value, digest.hex())


def make_password(password, salt_value=None, hasher='default'):
    """Return the hashed password the project stores for ``password``."""
    if password is None:
        return UNUSABLE_PASSWORD
    return encode(password, salt_value)


def check_password(password, encoded):
    """Return whether ``password`` is the password hashed in ``encoded``."""
    if not encoded or not is_password_usable(encoded):
        return False

    try:
        algorithm, iterations, salt_value, digest = encoded.split('$', 3)
    except ValueError:
        return False

    if algorithm != ALGORITHM:
        return False

    encoded_password = encode(password, salt_value, int(iterations))
    return constant_time_compare(encoded_password.split('$', 3)[-1], digest)


#: The prefix of the hash of a password the site does not accept.
UNUSABLE_PASSWORD_PREFIX = '!'


def is_password_usable(encoded):
    """Return whether a hashed password can be checked against a password."""
    if not encoded:
        return False
    return not encoded.startswith(UNUSABLE_PASSWORD_PREFIX)


def constant_time_compare(value, other):
    """Compare two values in a time that does not depend on where they differ."""
    if len(value) != len(other):
        return False

    if not isinstance(value, bytes):
        value = str(value).encode('utf-8')
    if not isinstance(other, bytes):
        other = str(other).encode('utf-8')

    result = 0
    for left, right in zip(value, other):
        result |= left ^ right
    return result == 0


UNUSABLE_PASSWORD = '{}{}'.format(UNUSABLE_PASSWORD_PREFIX, get_random_string(12))
