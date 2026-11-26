"""The category routes."""

from app import permissions, query
from app.generics import CreateModelMixin
from core.models import Category
from recipe import serializers
from recipe.views.baseview import BaseViewSet
from recipe.views.filter_param import RulesFilter, Search


class CategoryViewSet(BaseViewSet, CreateModelMixin):
    queryset = Category
    serializer_class = serializers.CategorySerializer
    permission_classes_by_action = {
        'create': [permissions.IsAdminUser],
        'list': [permissions.IsAuthenticatedOrReadOnly],
        'retrieve': [permissions.IsAuthenticatedOrReadOnly],
    }

    def get_object(self):
        """A category by primary key, or by slug when the segment is
        not one."""
        id_or_slug = self.kwargs.get('pk')
        if id_or_slug.isdigit():
            return query.get_row(self.request.session, Category,
                                 pk=id_or_slug)
        return query.get_row(self.request.session, Category, slug=id_or_slug)

    def get_queryset(self):
        """Every category, narrowed by the search, sorted on its full name."""
        search = self.request.query_params.get('search')

        rules = [Search(search, name__icontains=search)]
        kwargs = {}
        for rule in RulesFilter(rules):
            if rule.is_check():
                kwargs.update(rule.get_param())

        results = query.apply_filters(
            query.filter(self.request.session, Category), kwargs
        ).all()

        return sorted(
            results, key=lambda category: category.full_category_name)
