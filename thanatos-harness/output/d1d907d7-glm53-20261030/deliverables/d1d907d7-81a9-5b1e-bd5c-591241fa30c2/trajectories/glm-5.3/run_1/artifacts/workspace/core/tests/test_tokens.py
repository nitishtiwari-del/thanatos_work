"""The tests of the tokens of the password reset flow."""
from app.api.test import TestCase
from core.tokens import (base36_to_int, default_token_generator, force_str,
                         int_to_base36, urlsafe_base64_decode,
                         urlsafe_base64_encode, force_bytes)


class TokenTests(TestCase):
    """The base 36 and base 64 helpers, and the tokens themselves."""

    def test_base36(self):
        self.assertEqual(int_to_base36(0), '0')
        self.assertEqual(int_to_base36(1234567), 'qglj')
        self.assertEqual(base36_to_int('qglj'), 1234567)
        with self.assertRaises(ValueError):
            int_to_base36(-1)
        with self.assertRaises(ValueError):
            base36_to_int('x' * 14)

    def test_base64(self):
        self.assertEqual(urlsafe_base64_encode(force_bytes(1)), 'MQ')
        self.assertEqual(force_str(urlsafe_base64_decode('MQ')), '1')
        with self.assertRaises(ValueError):
            urlsafe_base64_decode('a')

    def test_a_token_resets_the_password_of_its_user(self):
        user = type('User', (), {'pk': 1, 'password': 'hash', 'last_login': None})()

        token = default_token_generator.make_token(user)
        self.assertTrue(default_token_generator.check_token(user, token))

    def test_a_token_refuses_another_user(self):
        user = type('User', (), {'pk': 1, 'password': 'hash', 'last_login': None})()
        other = type('User', (), {'pk': 2, 'password': 'hash', 'last_login': None})()
        token = default_token_generator.make_token(user)

        self.assertFalse(default_token_generator.check_token(other, token))

    def test_a_token_refuses_a_changed_password(self):
        user = type('User', (), {'pk': 1, 'password': 'hash', 'last_login': None})()
        token = default_token_generator.make_token(user)

        user.password = 'another hash'
        self.assertFalse(default_token_generator.check_token(user, token))

    def test_a_token_refuses_a_malformed_token(self):
        user = type('User', (), {'pk': 1, 'password': 'hash', 'last_login': None})()

        self.assertFalse(default_token_generator.check_token(user, ''))
        self.assertFalse(default_token_generator.check_token(user, 'nonsense'))
        self.assertFalse(default_token_generator.check_token(None, 'nonsense'))
