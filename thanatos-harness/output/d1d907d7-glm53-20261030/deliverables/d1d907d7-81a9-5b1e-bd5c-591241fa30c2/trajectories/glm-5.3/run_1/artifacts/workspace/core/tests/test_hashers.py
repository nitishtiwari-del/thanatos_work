"""The tests of the hashers of the passwords."""
from app.api.test import TestCase
from core.hashers import (check_password, encode, get_random_string,
                          is_password_usable, make_password, salt)


class HasherTests(TestCase):
    """The hashed passwords the site stores."""

    def test_a_password_hashes_with_its_iterations(self):
        hashed = encode('123qwe', 'salt', iterations=100)

        self.assertTrue(hashed.startswith('pbkdf2_sha256$100$'))
        self.assertTrue(check_password('123qwe', hashed))
        self.assertFalse(check_password('other', hashed))

    def test_make_password_hashes_a_password(self):
        hashed = make_password('123qwe')

        self.assertTrue(hashed.startswith('pbkdf2_sha256$'))
        self.assertTrue(check_password('123qwe', hashed))

    def test_the_iterations_are_read_from_the_hash(self):
        hashed = 'pbkdf2_sha256$1000$salt$' + encode('pw', 'salt', 1000).split('$', 3)[-1]

        self.assertTrue(check_password('pw', hashed))

    def test_an_unusable_password_is_not_checkable(self):
        self.assertFalse(is_password_usable('!not_a_hash'))
        self.assertFalse(is_password_usable(''))

    def test_a_salt_is_random(self):
        self.assertNotEqual(salt(), salt())
        self.assertEqual(len(get_random_string(12)), 12)
