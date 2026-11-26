"""The comments of the articles and of the other comments."""
from datetime import datetime, timezone

from app.extensions import db
from core.models.base import Model
from core.models.types import BIGINT


def utcnow():
    """The current moment, UTC, as the naive value the site stores."""
    return datetime.now(timezone.utc).replace(tzinfo=None)


class Comment(Model):
    """A comment on an article or on another comment."""

    __tablename__ = 'core_comment'

    id = db.Column(BIGINT, primary_key=True, autoincrement=True)
    content_type_id = db.Column(db.Integer, db.ForeignKey('django_content_type.id'))
    object_id = db.Column(BIGINT, nullable=False)
    created_at = db.Column(db.DateTime, nullable=False, default=utcnow)
    content = db.Column(db.Text, nullable=True)
    email = db.Column(db.String(100), nullable=False)
    name = db.Column(db.String(50), nullable=False)
    ip = db.Column(db.String(100), nullable=False)
    user_id = db.Column(BIGINT, db.ForeignKey('core_user.id'), nullable=True)
    is_active = db.Column(db.Boolean, nullable=False, default=False)
    is_delete = db.Column(db.Boolean, nullable=False, default=False)

    content_type = db.relationship('ContentType', foreign_keys=[content_type_id])
    user = db.relationship('User', foreign_keys=[user_id])

    def _content_object_get(self):
        """Return the row the comment was written on."""
        if self.content_type is None or self.object_id is None:
            return None
        model = self.content_type.model_class()
        if model is None:
            return None
        return model.objects.filter(pk=self.object_id).first()

    def _content_object_set(self, value):
        """Point the comment at the row it was written on."""
        from core.models import ContentType

        if value is None:
            self.content_type = None
            self.object_id = None
            return

        self.content_type = ContentType.objects.get_for_model(value)
        self.object_id = value.pk

    content_object = property(_content_object_get, _content_object_set)

    def __str__(self):
        return self.content
