"""The article routes."""

from sqlalchemy import select

from core.models import ArticleCategory

from app import exceptions, permissions, query, translation, wire
from app.generics import CreateModelMixin
from app.parsers import FormParser, JSONParser, MultiPartParser
from core.models import Article
from recipe import serializers
from recipe.views.baseview import BaseViewSet
from recipe.views.filter_param import Category, Me, RulesFilter, Search


class ArticleViewSet(BaseViewSet, CreateModelMixin):
    queryset = Article
    serializer_class = serializers.ArticleSerializer
    permission_classes_by_action = {
        'list': [permissions.IsAuthenticatedOrReadOnly],
        'retrieve': [permissions.IsAuthenticatedOrReadOnly],
        'create': [permissions.IsAuthenticated],
        'update': [permissions.IsAuthenticatedAndOwner],
        'destroy': [permissions.IsAuthenticatedAndOwnerOrAdmin],
    }
    parser_classes = (MultiPartParser, FormParser, JSONParser)

    def get_object(self):
        """An article by primary key, or by slug when the segment is
        not one."""
        id_or_slug = self.kwargs.get('pk')
        if id_or_slug.isdigit():
            return query.get_row(self.request.session, Article,
                                 pk=id_or_slug)
        return query.get_row(self.request.session, Article, slug=id_or_slug)

    def get_queryset(self):
        """The articles the filters keep, newest first, none missing."""
        session = self.request.session
        search = self.request.query_params.get('search', None)
        categories = self.request.query_params.getlist('category', [])
        is_active = self.request.query_params.get('is_active', None)
        me = self.request.query_params.get('me', None)

        self.serializer_class = serializers.ArticleListSerializer

        search_kwargs = {'title__icontains': search}
        if categories:
            search_kwargs['categories__id__in'] = categories

        me_kwargs = {'user': self.request.user}
        if is_active is not None:
            if is_active in ('true', 'false'):
                me_kwargs['is_active'] = is_active.lower() == 'true'

        rules = [
            Search(search, **search_kwargs),
            Category(categories, **search_kwargs),
            Me(me, **me_kwargs),
        ]

        kwargs = {}
        if not me:
            kwargs['is_active'] = True

        for rule in RulesFilter(rules):
            if rule.is_check():
                kwargs.update(rule.get_param())

        criteria = []
        for name, value in kwargs.items():
            if name == 'is_active':
                criteria.append(Article.is_active.is_(value))
            elif name == 'user':
                criteria.append(Article.user_id == query.owner_key(value))
            elif name == 'title__icontains':
                criteria.append(Article.title.ilike('%%%s%%' % value))
            elif name == 'categories__id__in':
                criteria.append(Article.id.in_(select(
                    ArticleCategory.article_id
                ).where(ArticleCategory.category_id.in_([
                    int(entry) for entry in value
                ]))))
            else:
                raise exceptions.FieldError('Unsupported filter %r.' % name)

        results = query.filter(session, Article, *criteria).order_by(
            Article.id.desc()
        ).all()

        if not results:
            raise exceptions.NotFound(translation.gettext('not_found'))

        return results

    def destroy(self, request, *args, **kwargs):
        """Mark the article deleted, the row itself kept."""
        instance = self.get_object()
        instance.is_delete = True
        instance.save(request.session)
        return wire.no_content()
