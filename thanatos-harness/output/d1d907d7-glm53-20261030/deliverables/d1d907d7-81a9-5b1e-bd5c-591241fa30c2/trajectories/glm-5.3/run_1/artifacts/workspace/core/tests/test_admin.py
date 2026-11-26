"""The tests of the admin pages."""
from app.api.test import Client, TestCase
from core.models import get_user_model


class AdminSiteTests(TestCase):
    """The admin pages of the models of the site."""

    def setUp(self):
        self.client = Client()
        self.admin_user = get_user_model().objects.create_superuser(
            email='pythontr@hotmail.com',
            password='123qwe',
        )
        self.client.force_login(self.admin_user)
        self.user = get_user_model().objects.create_user(
            email='test@hotmail.com',
            password='qwe321',
            name='pythontr',
        )

    def test_users_listed(self):
        res = self.client.get('/admin/core/user/')

        self.assertContains(res, self.user.name)
        self.assertContains(res, self.user.email)

    def test_user_change_page(self):
        res = self.client.get('/admin/core/user/edit/?id={}'.format(self.user.id))

        self.assertEqual(res.status_code, 200)

    def test_user_create(self):
        res = self.client.get('/admin/core/user/new/')

        self.assertEqual(res.status_code, 200)
