"""The tests of the API of the categories."""
from app.api.test import APIClient, TestCase
from core.models import Category, get_user_model
from core.urls import reverse

from recipe.serializers import CategorySerializer

CATEGORIES_URL = reverse('recipe:category-list')


class PublicCategoryApiTests(TestCase):
    """The categories of the site, for anyone."""

    def setUp(self):
        self.client = APIClient()

    def test_login_not_required(self):
        res = self.client.get(CATEGORIES_URL)

        self.assertEqual(res.status_code, 200)


class PrivateCategoryApiTests(TestCase):
    """The categories of the site, for a user of the site."""

    def setUp(self):
        self.user = get_user_model().objects.create_user(
            'test1@hotmail.com',
            '123qwe1',
        )
        self.client = APIClient()
        self.client.force_authenticate(self.user)

    def test_retrieve_categories(self):
        Category.objects.create(
            user=self.user, name='python programlama',
            title="tikla ve ogren", short_name='python',
        )
        Category.objects.create(
            user=self.user, name='linux sistemleri',
            title="Linux sistemleri pythontr.com'da", short_name='linuxTest',
        )

        res = self.client.get(CATEGORIES_URL)

        categories = Category.objects.all().order_by('name')
        serializer = CategorySerializer(categories, many=True)
        self.assertEqual(res.status_code, 200)
        self.assertEqual(len(res.data), len(serializer.data))

    def test_categories_limited_to_user(self):
        user2 = get_user_model().objects.create_user(
            'other1@hotmail.com',
            '123qwe',
        )
        Category.objects.create(user=user2, name='c# programlama',
                                title="C# Programlama....",
                                short_name='c#')
        category = Category.objects.create(
            user=self.user, name="veritabani mysql", title="Veritabanı mysql",
            short_name='mysql',
        )

        res = self.client.get(CATEGORIES_URL)

        self.assertEqual(res.status_code, 200)
        # The seventeen categories of the site come first.
        self.assertEqual(len(res.data), 19)
        self.assertEqual(res.data[len(res.data) - 1]['name'], category.name)

    def test_create_category_successful(self):
        content = {
            'name': 'python ile programlama',
            'title': 'Python ile programla',
            'title_h1': 'Python programlama...',
            'short_name': 'PythonTest'}
        self.user.is_staff = True
        self.client.post(CATEGORIES_URL, content)
        exists = Category.objects.filter(
            user=self.user,
            name=content['name'],
            title=content['title'],
        ).exists()
        self.assertTrue(exists)

    def test_create_category_invalid(self):
        content = {'name': '', 'short_name': 'db'}
        res = self.client.post(CATEGORIES_URL, content)
        self.assertEqual(res.status_code, 403)
