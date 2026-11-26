"""The tests of the text helpers."""
from app.api.test import TestCase
from core.text import slugify


class SlugifyTests(TestCase):
    """The slugs the site builds."""

    def test_a_slug_drops_the_characters_it_cannot_use(self):
        self.assertEqual(slugify('Hello World! Python'), 'hello-world-python')

    def test_a_slug_without_unicode_keeps_the_turkish_letters(self):
        self.assertEqual(slugify('Türkçe'), 'turkce')
        self.assertEqual(slugify('Türkçe', allow_unicode=True), 'türkçe')

    def test_a_slug_of_only_punctuation_is_empty(self):
        self.assertEqual(slugify('---'), '')
        self.assertEqual(slugify('...'), '')
