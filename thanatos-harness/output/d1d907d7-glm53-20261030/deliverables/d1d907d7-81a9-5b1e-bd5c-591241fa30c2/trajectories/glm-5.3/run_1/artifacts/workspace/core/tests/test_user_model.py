"""The tests of the model of the users."""
from app.api.test import TestCase
from core.models import get_user_model


class ModelTests(TestCase):
    """The users of the site."""

    def test_create_user_with_email_successful(self):
        user = get_user_model().objects.create_user(
            email='email@hotmail.com',
            password='123qwe',
        )

        self.assertEqual(user.email, 'email@hotmail.com')
        self.assertTrue(user.check_password('123qwe'))

    def test_new_user_email_normalized(self):
        email = 'email@HOTMAIL.com'
        user = get_user_model().objects.create_user(email, 'qwe123')

        self.assertEqual(user.email, email.lower())

    def test_new_user_invalid_email(self):
        with self.assertRaises(ValueError):
            get_user_model().objects.create_user(None, '123qwe')

    def test_create_new_superuser(self):
        user = get_user_model().objects.create_superuser(
            'email@hotmail.com',
            '123qwe',
        )

        self.assertTrue(user.is_superuser)
        self.assertTrue(user.is_staff)
        self.assertTrue(user.is_active)

    def test_the_slug_of_a_user_follows_its_name(self):
        user = get_user_model().objects.create_user(
            'slug@hotmail.com', '123qwe')

        self.assertEqual(user.slug, 'slug')
        user.slug = 'changed'
        user.save()
        self.assertEqual(user.slug, 'slug')

    def test_the_password_of_a_user_is_hashed(self):
        user = get_user_model().objects.create_user(
            'hashed@hotmail.com', '123qwe')

        self.assertTrue(user.password.startswith('pbkdf2_sha256$'))
        self.assertNotIn('123qwe', user.password)
