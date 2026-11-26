"""The category routes, driven the way a client drives them."""

from core.models import Category

CATEGORIES_URL = '/api/recipe/categories/'


class TestPublicCategoryApi:
    """The category collection, read without credentials."""

    def test_login_not_required(self, client):
        response = client.get(CATEGORIES_URL)

        assert response.status_code == 200

    def test_retrieve_categories(self, client, database):
        Category(name='python programlama', title='tikla ve ogren',
                 short_name='python').save(database)
        Category(name='linux sistemleri',
                 title="Linux sistemleri pythontr.com'da",
                 short_name='linuxTest').save(database)
        database.commit()

        response = client.get(CATEGORIES_URL)

        rows = response.json()['results']
        assert response.status_code == 200
        assert len(rows) == len(database.query(Category).all())

    def test_categories_limited_to_user(self, client, database, log_in):
        _response, other, _key = log_in(email='other@hotmail.com',
                                        password='123qwe')
        Category(name='c# programlama', title='C# Programlama....',
                 short_name='c#', user_id=other.pk).save(database)
        Category(name='veritabani mysql', title='Veritabanı mysql',
                 short_name='mysql').save(database)
        database.commit()

        response = client.get(CATEGORIES_URL)

        rows = response.json()['results']
        assert response.status_code == 200
        assert len(rows) == 19  # the seventeen the revision seeds, and two
        assert rows[-1]['name'] == 'veritabani mysql'


class TestPrivateCategoryApi:
    """The category collection, written by an identified caller."""

    def test_create_category_successful(self, client, database, log_in):
        _response, account, key = log_in()
        account.is_staff = True
        database.commit()

        content = {
            'name': 'python ile programlama',
            'title': 'Python ile programla',
            'title_h1': 'Python programlama...',
            'short_name': 'PythonTest',
        }
        response = client.post(CATEGORIES_URL, json=content, headers={
            'Authorization': 'Token %s' % key,
        })

        assert response.status_code == 201
        assert database.query(Category).filter_by(
            name=content['name'], title=content['title']).count() == 1

    def test_create_category_invalid(self, speak):
        response = speak('POST', CATEGORIES_URL,
                         name='', short_name='db')

        assert response.status_code == 403
