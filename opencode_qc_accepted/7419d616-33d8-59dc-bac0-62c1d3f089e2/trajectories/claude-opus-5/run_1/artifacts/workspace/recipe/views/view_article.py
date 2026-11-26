from typing import Any

from sqlalchemy import select

from app import views, wire
from app.parsers import FormParser, JSONParser, MultiPartParser
from app.permissions import IsAuthenticated, IsAuthenticatedOrReadOnly
from app.translation import gettext as _
from app.wire import NotFound, Response

from core.models import Article, Category as CategoryModel

from recipe import serializers
from recipe.permissions import IsAuthenticatedAndOwner, \
    IsAuthenticatedAndOwnerOrAdmin

from .baseview import BaseViewSet
from .filter_param import Category, Me, RulesFilter, Search


class ArticleViewSet(BaseViewSet, views.CreateModelMixin):
    """The published texts."""

    model = Article
    serializer_class = serializers.ArticleSerializer
    permission_classes_by_action = {
        'list': [IsAuthenticatedOrReadOnly],
        'retrieve': [IsAuthenticatedOrReadOnly],
        'create': [IsAuthenticated],
        'update': [IsAuthenticatedAndOwner],
        'destroy': [IsAuthenticatedAndOwnerOrAdmin],
    }

    parser_classes = (MultiPartParser, FormParser, JSONParser)

    def get_object(self) -> Article:
        id_or_slug = self.kwargs.get('pk')
        if id_or_slug.isdigit():
            return self.request.db.scalars(
                select(Article).where(Article.id == int(id_or_slug))).one()
        return self.request.db.scalars(
            select(Article).where(Article.slug == id_or_slug)).one()

    def get_queryset(self) -> Any:
        """ self.action == 'list' """
        params = self.request.query_params
        search = params.get('search', None)
        categories = params.getlist('category')
        is_active = params.get('is_active', None)
        me = params.get('me', None)
        self.serializer_class = serializers.ArticleListSerializer

        me_conditions = [lambda: Article.user == self.request.user]

        if is_active is not None:
            if is_active in ["true", "false"]:
                me_conditions.append(
                    lambda: Article.is_active.is_(is_active == "true"))

        rules = [
            Search(search, lambda: Article.title.ilike(f'%{search}%')),
            Category(categories or None, lambda: Article.categories.any(
                CategoryModel.id.in_([int(key) for key in categories]))),
            Me(me, *me_conditions),
        ]

        conditions = []

        if not me:
            conditions.append(Article.is_active.is_(True))

        rf = RulesFilter(rules)
        for item in rf.get_res():
            if item.is_check():
                conditions.extend(item.get_param())

        queryset = select(Article).where(
            *conditions
        ).order_by(Article.id.desc()).distinct()

        if self.request.db.scalars(queryset).first() is None:
            raise NotFound(_('not_found'))

        return queryset

    def destroy(self, request: Any, *args: Any, **kwargs: Any) -> Response:
        instance = self.get_object()
        # Soft delete
        instance.is_delete = True
        instance.save(request.db)
        return Response(status=wire.HTTP_204_NO_CONTENT)
