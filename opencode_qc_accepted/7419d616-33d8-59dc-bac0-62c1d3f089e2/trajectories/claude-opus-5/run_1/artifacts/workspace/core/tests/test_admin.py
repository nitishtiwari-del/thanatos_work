"""The registry of the models, which nothing serves over HTTP."""

from core import admin, models


def test_the_models_that_are_registered():
    assert admin.registered_models() == [
        models.User, models.Category, models.Article, models.Comment,
        models.Message, models.PageVisit,
    ]


def test_how_a_model_is_presented():
    found = admin.find(models.User)

    assert isinstance(found, admin.UserAdmin)
    assert found.model is models.User
    assert found.ordering == ['id']
    assert found.readonly_fields == ('created_at', 'slug')
    assert admin.REGISTRY[models.Article].list_display[0] == 'id'
    assert admin.find(models.Token) is None


def test_the_fieldsets_name_their_own_keys():
    assert admin.UserAdmin.fieldsets[1][0] == 'personel_info'
