"""The categories the API answers with."""
from app.api.permissions import IsAdminUser, IsAuthenticatedOrReadOnly
from app.i18n import gettext
from core.models import Category

from recipe import serializers

from app.api.viewsets import CreateModelMixin
from .baseview import BaseViewSet
from .filter_param import RulesFilter, Search


class CategoryViewSet(BaseViewSet, CreateModelMixin):
    """The categories of the site."""

    queryset = Category.objects.all()
    serializer_class = serializers.CategorySerializer
    permission_classes_by_action = {'create': [IsAdminUser],
                                    'list': [IsAuthenticatedOrReadOnly],
                                    'retrieve': [IsAuthenticatedOrReadOnly]}

    def get_object(self):
        """Return the category an id or a slug addresses."""
        id_or_slug = self.kwargs.get('pk')
        if id_or_slug.isdigit():
            return Category.objects.get(pk=id_or_slug)
        return Category.objects.get(slug=id_or_slug)

    def get_queryset(self):
        """Return the categories the request asks for, sorted by their name."""
        search = self.request.query_params.get('search')

        search_kwargs = {
            'name__icontains': search,
        }

        rules = [
            Search(search, **search_kwargs),
        ]

        kwargs = {}
        for item in RulesFilter(rules).get_res():
            kwargs.update(item.get_param())

        queryset = self.queryset.filter(**kwargs).all()
        return sorted(queryset, key=lambda category: category.full_category_name)
