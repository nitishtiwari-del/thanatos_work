"""The password validators."""

import pytest

from app import settings
from app.utils import import_string
from app.validators import (CommonPasswordValidator, MinimumLengthValidator,
                            NumericPasswordValidator,
                            UserAttributeSimilarityValidator,
                            ValidationError)


class Account:
    """Something carrying the two attributes the validator reads."""

    email = 'huseyin@pythontr.com'
    username = 'huseyin'


def refuses(validator, password, user=None):
    try:
        validator.validate(password, user)
    except ValidationError as exc:
        return exc
    return None


def test_the_configured_validators_are_the_four_of_them():
    classes = [import_string(entry['NAME'])
               for entry in settings.AUTH_PASSWORD_VALIDATORS]

    assert classes == [UserAttributeSimilarityValidator,
                       MinimumLengthValidator, CommonPasswordValidator,
                       NumericPasswordValidator]


def test_a_password_that_reads_like_the_address():
    refusal = refuses(UserAttributeSimilarityValidator(),
                      'huseyin@pythontr.com', Account())

    assert refusal.message == 'The password is too similar to the email.'
    assert refusal.code == 'password_too_similar'
    assert refuses(UserAttributeSimilarityValidator(),
                   'bambaskabirsifre', Account()) is None
    assert refuses(UserAttributeSimilarityValidator(),
                   'huseyin@pythontr.com') is None


def test_a_password_that_is_too_short():
    validator = MinimumLengthValidator()

    assert validator.min_length == 8
    refusal = refuses(validator, 'kisa')

    assert refusal.message == 'This password is too short.'
    assert refusal.code == 'password_too_short'
    assert refuses(validator, 'uzunbirsifre') is None


def test_a_password_that_everybody_tries():
    refusal = refuses(CommonPasswordValidator(), 'password')

    assert refusal.message == 'This password is too common.'
    assert refusal.code == 'password_too_common'
    assert refuses(CommonPasswordValidator(), 'bambaskabirsifre') is None


def test_a_password_of_digits_only():
    refusal = refuses(NumericPasswordValidator(), '12345678')

    assert refusal.message == 'This password is entirely numeric.'
    assert refusal.code == 'password_entirely_numeric'
    assert refuses(NumericPasswordValidator(), '1234abcd') is None


@pytest.mark.parametrize('password', ['12345', '123456'])
def test_nothing_in_the_request_path_calls_them(client, password):
    res = client.post('/api/user/create/', json={
        'email': 'huseyin@pythontr.com', 'password': password,
        'confirm_password': password,
    })

    assert res.status_code == 201
