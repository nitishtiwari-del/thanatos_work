"""The registry the staff interface was served from.

The server rendered administration site is gone, and what stays is the
registry itself: the model admins the project declared, addressable by model
and by name, with no HTTP surface of their own.
"""

from __future__ import annotations


class ModelAdmin:
    """The description one model carries in the registry."""

    def __init__(self, model, **options):
        self.model = model
        self.list_display = options.get('list_display', ())
        self.list_filter = options.get('list_filter', ())
        self.search_fields = options.get('search_fields', ())
        self.readonly_fields = options.get('readonly_fields', ())

    def __str__(self) -> str:
        return '%sAdmin' % self.model.__name__


class AdminRegistry:
    """The registry of the model admins, keyed by model and by name."""

    def __init__(self):
        self._registry = {}

    def register(self, model, admin=None, **options):
        """Register one model, with its admin or with the options alone."""
        if model in self._registry:
            raise RuntimeError(
                'The model %s is already registered.' % model.__name__)
        self._registry[model] = admin or ModelAdmin(model, **options)

    def registered_models(self):
        """The models the registry holds."""
        return list(self._registry)

    def find(self, model):
        """The admin one model is registered with."""
        return self._registry.get(model)


REGISTRY = AdminRegistry()
register = REGISTRY.register
registered_models = REGISTRY.registered_models
find = REGISTRY.find


class UserAdmin(ModelAdmin):
    """The account admin, the fields the site listed and filtered."""

    def __init__(self, model):
        super().__init__(
            model,
            ordering=('id',),
            readonly_fields=('created_at', 'slug'),
            list_display=('email', 'username', 'name', 'surname',
                          'created_at', 'updated_at', 'last_login'),
            list_filter=('email',),
        )


class ArticleAdmin(ModelAdmin):
    """The article admin."""

    def __init__(self, model):
        super().__init__(
            model,
            list_display=('id', 'created_at', 'title', 'title_h1',
                          'is_active', 'is_delete'),
            list_filter=('id', 'title', 'title_h1'),
            search_fields=('id', 'title', 'title_h1'),
        )


class CommentAdmin(ModelAdmin):
    """The comment admin."""

    def __init__(self, model):
        super().__init__(
            model,
            list_display=('id', 'created_at', 'content', 'content_object',
                          'is_active', 'is_delete'),
            list_filter=('id', 'content'),
            search_fields=('id', 'content'),
        )


class PageVisitAdmin(ModelAdmin):
    """The page visit admin, which never offered adding a record."""

    def __init__(self, model):
        super().__init__(
            model,
            list_display=('id', 'user', 'path', 'timestamp', 'ip_address',
                          'user_agent', 'referrer', 'method', 'device_type',
                          'language', 'ga_client_id', 'ga_session_id',
                          'gads_id', 'gpi_uid'),
            list_filter=('id', 'user', 'path', 'device_type', 'method',
                         'timestamp'),
            search_fields=('id', 'user', 'path'),
            readonly_fields=('timestamp',),
        )
        self.add_permission = False


def register_models() -> None:
    """Register the models the retired administration site served."""
    from core import models

    register(models.User, UserAdmin(models.User))
    register(models.Category)
    register(models.Article, ArticleAdmin(models.Article))
    register(models.Comment, CommentAdmin(models.Comment))
    register(models.Message)
    register(models.PageVisit, PageVisitAdmin(models.PageVisit))


register_models()
