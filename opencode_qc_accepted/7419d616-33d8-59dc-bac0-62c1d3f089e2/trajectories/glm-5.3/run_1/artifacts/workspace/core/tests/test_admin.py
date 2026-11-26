"""The registry the administration site was served from."""

from core import admin, models


class TestAdminRegistry:

    def test_registered_models(self):
        assert admin.REGISTRY.registered_models() == [
            models.User, models.Category, models.Article, models.Comment,
            models.Message, models.PageVisit,
        ]

    def test_find(self):
        assert admin.REGISTRY.find(models.Article) is not None
        assert admin.REGISTRY.find(models.Slider) is None

    def test_the_registry_has_no_http_surface(self):
        """The registry describes rows; it serves nothing."""
        assert not hasattr(admin.REGISTRY, 'urls')
        assert not hasattr(admin.REGISTRY, 'get_urls')

    def test_a_model_admin_only_describes_its_model(self):
        found = admin.REGISTRY.find(models.User)

        assert found.list_display == ('email', 'username', 'name', 'surname',
                                      'created_at', 'updated_at', 'last_login')
        assert found.readonly_fields == ('created_at', 'slug')

    def test_registering_twice_is_refused(self):
        try:
            admin.register(models.Message)
        except RuntimeError:
            pass
        else:
            raise AssertionError(
                'The registry refuses a model registered twice.')
