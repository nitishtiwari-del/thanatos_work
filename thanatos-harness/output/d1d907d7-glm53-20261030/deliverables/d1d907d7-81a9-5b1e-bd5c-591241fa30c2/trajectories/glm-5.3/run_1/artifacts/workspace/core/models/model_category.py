"""The categories of the articles."""
from datetime import datetime, timezone

from app.extensions import db
from core.models.base import Model
from core.models.types import BIGINT
from core.text import slugify


def utcnow():
    """The current moment, UTC, as the naive value the site stores."""
    return datetime.now(timezone.utc).replace(tzinfo=None)


class Category(Model):
    """A category the articles of the site are grouped in."""

    __tablename__ = 'core_category'

    id = db.Column(BIGINT, primary_key=True, autoincrement=True)
    created_at = db.Column(db.DateTime, nullable=False, default=utcnow)
    updated_at = db.Column(db.DateTime, nullable=False, default=utcnow)
    name = db.Column(db.String(255), unique=True, nullable=False)
    title = db.Column(db.String(255), unique=True, nullable=False)
    title_h1 = db.Column(db.String(255), nullable=False)
    description = db.Column(db.Text, nullable=True)
    content = db.Column(db.Text, nullable=True)
    short_name = db.Column(db.String(100), unique=True, nullable=False)
    slug = db.Column(db.String(150), unique=True, nullable=False)
    sort = db.Column(db.SmallInteger, nullable=True)
    parent_category_id = db.Column(
        'parent_category_id', BIGINT, db.ForeignKey('core_category.id'),
        nullable=True)
    user_id = db.Column(BIGINT, db.ForeignKey('core_user.id'), nullable=True)

    parent_category = db.relationship(
        'Category', remote_side=[id], backref=db.backref('category_set'))
    user = db.relationship('User', foreign_keys=[user_id])

    def get_slug(self):
        """Return the slug of the category, unique among the categories."""
        slug = slugify(self.name.replace('ı', 'i'))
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
        return super().save(commit=commit)

    @property
    def full_category_name(self):
        """Return the name of the category with the names of its parents."""
        return str(self)

    def __str__(self):
        full_path = [self.name]
        parent = self.parent_category
        while parent is not None:
            full_path.append(parent.name)
            parent = parent.parent_category

        return ' / '.join(full_path[::-1])
