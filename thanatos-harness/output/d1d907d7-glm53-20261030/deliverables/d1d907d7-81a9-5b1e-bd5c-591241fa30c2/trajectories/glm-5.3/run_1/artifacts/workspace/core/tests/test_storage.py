"""The tests of the files the API stores."""
import shutil

from app.api.test import TestCase
from core import storage
from core.models import model_user
from core.storage import ContentFile


class StorageTests(TestCase):
    """The images of the articles and the avatars of the users."""

    def setUp(self):
        self.folder = 'static/avatar/test'

    def tearDown(self):
        shutil.rmtree('{}/{}'.format(storage.media_root(), self.folder),
                      ignore_errors=True)

    def test_a_name_that_is_taken_gets_a_suffix(self):
        stored = storage.save('{}/a.png'.format(self.folder), b'content')

        self.assertEqual(stored, '{}/a.png'.format(self.folder))

        available = storage.get_available_name('{}/a.png'.format(self.folder))
        name, suffix = available.split('_')

        self.assertEqual(name, '{}/a'.format(self.folder))
        self.assertEqual(len(suffix.split('.')[0]), 7)
        self.assertNotEqual(available, stored)

    def test_a_stored_file_is_written_as_utf_8(self):
        path = '{}/{}'.format(storage.media_root(), '{}/b.png'.format(self.folder))
        storage.save('{}/b.png'.format(self.folder), 'içerik')

        with open(path, 'rb') as stored:
            self.assertEqual(stored.read(), 'içerik'.encode('utf-8'))

    def test_a_missing_file_is_ignored(self):
        self.assertFalse(storage.delete(''))
        self.assertFalse(storage.delete('{}/nothing.png'.format(self.folder)))

    def test_a_file_moves_when_it_exists(self):
        storage.save('{}/d.png'.format(self.folder), b'content')

        self.assertEqual(
            storage.move('{}/d.png'.format(self.folder),
                         '{}/e.png'.format(self.folder)),
            '{}/e.png'.format(self.folder))
        # A file that is not there keeps its name.
        self.assertEqual(
            storage.move('{}/none.png'.format(self.folder),
                         '{}/x.png'.format(self.folder)),
            '{}/none.png'.format(self.folder))

    def test_the_paths_of_the_images(self):
        user = type('User', (), {'pk': 5})()
        article = type('Article', (), {'pk': 7})()

        self.assertEqual(
            model_user.avatar_image_file_path(user, 'Resim Adı.png'),
            'static/avatar/5/resimad.png')

        from core.models.model_article import article_image_file_path

        self.assertEqual(
            article_image_file_path(article, 'Resim Adı.png'),
            'static/article/7/resimad.png')

    def test_the_content_of_a_file_is_read(self):
        content = ContentFile(b'content', name='a.png')

        self.assertEqual(content.read(), b'content')
        self.assertEqual(content.name, 'a.png')
        self.assertEqual(content.size, 7)

    def test_persist_leaves_a_plain_name_alone(self):
        self.assertIsNone(storage.persist(None, None, None))
        self.assertEqual(
            storage.persist(None, 'static/avatar/1/a.png', None),
            'static/avatar/1/a.png')
