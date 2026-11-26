"""The articles of the site."""
import os
from datetime import datetime, timezone

from app.extensions import db
from core import storage
from core.models._relations import related_collection
from core.models.base import Model
from core.models.types import BIGINT
from core.storage import article_image_file_path as _article_image_file_path
from core.text import slugify


def article_image_file_path(instance, filename):
    """Return the name the image of an article is stored under."""
    return _article_image_file_path(instance, filename)


def utcnow():
    """The current moment, UTC, as the naive value the site stores."""
    return datetime.now(timezone.utc).replace(tzinfo=None)


#: The table that holds the categories of an article.
article_categories = db.Table(
    'core_article_categories',
    db.Column('id', BIGINT, primary_key=True, autoincrement=True),
    db.Column('article_id', BIGINT, db.ForeignKey('core_article.id')),
    db.Column('category_id', BIGINT, db.ForeignKey('core_category.id')),
)


class Article(Model):
    """An article of the site."""

    __tablename__ = 'core_article'

    id = db.Column(BIGINT, primary_key=True, autoincrement=True)
    created_at = db.Column(db.DateTime, nullable=False, default=utcnow)
    updated_at = db.Column(db.DateTime, nullable=False, default=utcnow)
    title = db.Column(db.String(255), unique=True, nullable=False)
    title_h1 = db.Column(db.String(255), nullable=False)
    description = db.Column(db.Text, nullable=True)
    content = db.Column(db.Text, nullable=True)
    image = db.Column(db.String(255), nullable=True)
    read_count = db.Column(db.Integer, nullable=False, default=0)
    slug = db.Column(db.String(150), unique=True, nullable=False)
    user_id = db.Column(BIGINT, db.ForeignKey('core_user.id'), nullable=True)
    is_active = db.Column(db.Boolean, nullable=False, default=False)
    is_approval = db.Column(db.Boolean, nullable=False, default=False)
    approval_user_id = db.Column(BIGINT, db.ForeignKey('core_user.id'), nullable=True)
    is_delete = db.Column(db.Boolean, nullable=False, default=False)

    categories = db.relationship(
        'Category', secondary=article_categories, backref=db.backref('article'),
        collection_class=related_collection('Category'))
    user = db.relationship('User', foreign_keys=[user_id])
    approval_user = db.relationship('User', foreign_keys=[approval_user_id])

    def get_slug(self):
        """Return the slug of the article, unique among the articles."""
        slug = slugify(self.title_h1.replace('ı', 'i'))
        unique = slug
        number = 1

        while type(self).objects.filter(slug=unique).exists():
            unique = '{}-{}'.format(slug, number)
            number += 1

        return unique

    def save(self, commit=True):
        if not self.title_h1:
            self.title_h1 = self.title
        self.updated_at = utcnow()
        self.slug = self.get_slug()

        super().save(commit=commit)

        # An image uploaded before the article had a key is stored in a
        # temporary folder, move it to the folder of the article.
        if self.image and ('/temp/' in self.image or self.image.startswith('temp/')):
            filename = os.path.basename(self.image).strip()
            new_path = 'static/article/{}/{}'.format(self.pk, filename)
            moved = storage.move(self.image, new_path)
            if moved != self.image:
                self.image = moved
                super().save(commit=commit)

        return self

    def __str__(self):
        return self.title

    @property
    def image_url(self):
        """Return the url of the image of the article."""
        if not self.image:
            return None
        return self.image

    @property
    def comments(self):
        """Return the comments of the article."""
        from core.models import Comment, ContentType

        content_type = ContentType.objects.get_for_model(type(self))
        return Comment.objects.filter(
            content_type=content_type, object_id=self.pk)
