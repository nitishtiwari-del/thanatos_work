"""The content types of the generic relations."""
from datetime import datetime, timezone

from app.extensions import db
from core.models.base import Model
from core.queryset import Manager


def utcnow():
    """The current moment, UTC, as the naive value the site stores."""
    return datetime.now(timezone.utc).replace(tzinfo=None)


class ContentTypeManager(Manager):
    """Answers the content types of the models of the project."""

    def get_for_model(self, model):
        """Return the content type of a model, storing it when unknown."""
        return ContentType.get_for_model(model)

    def get_for_id(self, pk):
        """Return the content type of a primary key."""
        return ContentType.get_for_id(pk)


class ContentType(Model):
    """A model the generic relations of the project point at."""

    __tablename__ = 'django_content_type'

    id = db.Column(db.Integer, primary_key=True, autoincrement=True)
    app_label = db.Column(db.String(100), nullable=False)
    model = db.Column(db.String(100), nullable=False)

    class Meta:
        unique_together = (('app_label', 'model'),)

    objects = ContentTypeManager()

    @property
    def name(self):
        """Return the human readable name of the model."""
        return self.model_class()._meta.verbose_name if self.model_class() else None

    @classmethod
    def get_for_model(cls, model):
        """Return the content type of a model, storing it when unknown."""
        if not isinstance(model, type):
            model = type(model)

        app_label = model.__module__.split('.')[0]
        model_name = model.__name__.lower()

        from core.queryset import QuerySet

        existing = QuerySet(cls).filter(
            app_label=app_label, model=model_name).first()
        if existing is not None:
            return existing

        return cls(app_label=app_label, model=model_name).save()

    @classmethod
    def get_for_id(cls, pk):
        """Return the content type of a primary key."""
        return cls.objects.get(pk=pk)

    def model_class(self):
        """Return the model the content type names."""
        from core.models import registry

        for model in registry:
            if model.__module__.split('.')[0] == self.app_label \
                    and model.__name__.lower() == self.model:
                return model
        return None

    def __str__(self):
        return '{} | {}'.format(self.app_label, self.model)
