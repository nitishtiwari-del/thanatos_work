"""Passwords, token keys, base64url and reset tokens."""

from app import security
from core.models import User


def test_a_password_is_hashed_the_way_the_rows_were_written():
    hashed = security.make_password('testpass123')
    algorithm, iterations, salt, digest = hashed.split('$')

    assert algorithm == 'pbkdf2_sha256'
    assert iterations == '600000'
    assert len(salt) == 22
    assert '$' not in salt
    assert security.check_password('testpass123', hashed)
    assert not security.check_password('wrong', hashed)


def test_a_hash_stored_at_a_lower_iteration_count_still_verifies():
    hashed = security.make_password('testpass123', iterations=180000)

    assert hashed.split('$')[1] == '180000'
    assert security.check_password('testpass123', hashed)


def test_a_password_that_cannot_be_used():
    assert not security.check_password('', security.make_password(None))
    assert not security.check_password('x', None)


def test_a_token_key_is_forty_hexadecimal_digits():
    key = security.generate_token_key()

    assert len(key) == 40
    assert key == key.lower()
    assert int(key, 16) >= 0


def test_base64url_without_its_padding():
    assert security.urlsafe_base64_encode(b'1') == 'MQ'
    assert security.urlsafe_base64_decode('MQ') == b'1'
    assert security.urlsafe_base64_encode(b'12345') == 'MTIzNDU'
    assert security.urlsafe_base64_decode('MTIzNDU') == b'12345'


def test_a_reset_token_stops_working_once_the_password_changes(session):
    user = User.create_user(session, 'ali@pythontr.com', 'testpass123',
                            username='ali', is_active=True)
    token = security.default_token_generator.make_token(user)
    timestamp, _, digest = token.partition('-')

    assert timestamp and digest
    assert security.default_token_generator.check_token(user, token)
    assert not security.default_token_generator.check_token(user, 'nonsense')
    assert not security.default_token_generator.check_token(user, None)

    user.set_password('yenisifre')
    user.save(session)

    assert not security.default_token_generator.check_token(user, token)


def test_base36():
    assert security.int_to_base36(0) == '0'
    assert security.int_to_base36(35) == 'z'
    assert security.int_to_base36(36) == '10'
    assert security.base36_to_int('10') == 36
