from typing import Any

from sqlalchemy import select

from app import views
from app.permissions import IsAdminUser, IsAuthenticatedOrReadOnly

from core.models import Category

from recipe import serializers

from .baseview import BaseViewSet
from .filter_param import RulesFilter, Search


class CategoryViewSet(BaseViewSet, views.CreateModelMixin):
    """The subjects articles are filed under."""

    model = Category
    serializer_class = serializers.CategorySerializer
    permission_classes_by_action = {'create': [IsAdminUser],
                                    'list': [IsAuthenticatedOrReadOnly],
                                    'retrieve': [IsAuthenticatedOrReadOnly]}

    def get_object(self) -> Category:
        id_or_slug = self.kwargs.get('pk')
        if id_or_slug.isdigit():
            return self.request.db.scalars(
                select(Category).where(Category.id == int(id_or_slug))).one()
        return self.request.db.scalars(
            select(Category).where(Category.slug == id_or_slug)).one()

    def get_queryset(self) -> Any:
        search = self.request.query_params.get('search')

        rules = [
            Search(search, lambda: Category.name.ilike(f'%{search}%')),
        ]

        conditions = []

        rf = RulesFilter(rules)

        for item in rf.get_res():
            if item.is_check():
                conditions.extend(item.get_param())

        queryset = select(Category).where(*conditions)
        return sorted(self.get_items(queryset),
                      key=lambda x: x.full_category_name)
