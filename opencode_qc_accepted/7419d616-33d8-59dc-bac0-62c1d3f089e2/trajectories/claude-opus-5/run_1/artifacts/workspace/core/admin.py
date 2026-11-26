"""The registry of the models the project knows about.

The server-rendered administration site is gone.  What is left is the
metadata each model was registered with, which nothing serves over HTTP.
"""

from typing import Any

from app.translation import gettext as _

from core import models


class ModelAdmin:
    """How a model is presented to a member of staff."""

    ordering: Any = None
    readonly_fields: Any = ()
    list_display: Any = ()
    list_filter: Any = ()
    search_fields: Any = ()
    fieldsets: Any = None
    add_fieldsets: Any = None
    inlines: Any = ()

    def __init__(self, model: type):
        self.model = model

    def __repr__(self) -> str:
        return f'<{type(self).__name__}: {self.model.__name__}>'


class UserAdmin(ModelAdmin):
    ordering = ['id']
    readonly_fields = ('created_at', 'slug')
    list_display = ('email', 'username', 'name', 'surname',
                    'created_at', 'updated_at',  'last_login')
    list_filter = ('email',)
    fieldsets = (
        (None, {'fields': ('email', 'password',)}),
        (_('personel_info'), {'fields': ('username', 'name', 'surname',
                              'about_me', 'image',)}),
        (
            _('permissions'),
            {'fields': ('is_notification_email', 'is_staff', 'is_superuser',
                        'is_active', 'is_ban', 'is_delete',)}
        ),
        (
            _('important_dates'),
            {'fields': ('last_login', 'created_at',)}
        ),
    )
    add_fieldsets = (
        (None, {
            'classes': ('wide',),
            'fields': ('email', 'password1', 'password2')
        }),
    )


class CommentInline(ModelAdmin):
    pass


class ArticleAdmin(ModelAdmin):
    list_display = ('id', 'created_at', 'title', 'title_h1', 'is_active',
                    'is_delete')
    list_filter = ('id', 'title', 'title_h1')
    search_fields = ('id', 'title', 'title_h1')
    inlines = [
        CommentInline,
    ]


class CommentAdmin(ModelAdmin):
    list_display = ('id', 'created_at', 'content', 'content_type',
                    'is_active', 'is_delete',)
    list_filter = ('id', 'content')
    search_fields = ('id', 'content')
    inlines = [
        CommentInline,
    ]


class PageVisitAdmin(ModelAdmin):
    list_display = ('id', 'user', 'path', 'timestamp', 'ip_address',
                    'user_agent', 'referrer', 'method', 'device_type',
                    'language', 'ga_client_id', 'ga_session_id', 'gads_id',
                    'gpi_uid')
    list_filter = ('id', 'user', 'path', 'device_type', 'method', 'timestamp')
    search_fields = ('id', 'user', 'path')
    readonly_fields = ['timestamp']


#: The models that are registered, each with how it is presented.
REGISTRY: dict[type, ModelAdmin] = {}


def register(model: type, admin_class: type[ModelAdmin] = ModelAdmin) -> \
        ModelAdmin:
    """Register a model and return how it is presented."""
    REGISTRY[model] = admin_class(model)
    return REGISTRY[model]


def registered_models() -> list[type]:
    """The models that are registered."""
    return list(REGISTRY)


def find(model: type) -> ModelAdmin | None:
    """How a model is presented, or None when it is not registered."""
    return REGISTRY.get(model)


register(models.User, UserAdmin)
register(models.Category)
register(models.Article, ArticleAdmin)
register(models.Comment, CommentAdmin)
register(models.Message)
register(models.PageVisit, PageVisitAdmin)
