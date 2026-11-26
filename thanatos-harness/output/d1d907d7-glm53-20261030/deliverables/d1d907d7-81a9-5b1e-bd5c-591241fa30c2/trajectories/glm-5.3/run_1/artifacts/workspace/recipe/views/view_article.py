"""The articles the API answers with."""
from app.api.exceptions import NotFound
from app.api.parsers import FormParser, JSONParser, MultiPartParser
from app.api.permissions import (IsAuthenticated, IsAuthenticatedOrReadOnly)
from app.api.response import Response
from app.api.status import HTTP_204_NO_CONTENT
from app.i18n import gettext
from core.models import Article

from recipe import serializers
from recipe.permissions import (IsAuthenticatedAndOwner,
                                IsAuthenticatedAndOwnerOrAdmin)

from app.api.viewsets import CreateModelMixin
from .baseview import BaseViewSet
from .filter_param import Category, Me, RulesFilter, Search


class ArticleViewSet(BaseViewSet, CreateModelMixin):
    """The articles of the site."""

    queryset = Article.objects.all()
    serializer_class = serializers.ArticleSerializer
    permission_classes_by_action = {
        'list': [IsAuthenticatedOrReadOnly],
        'retrieve': [IsAuthenticatedOrReadOnly],
        'create': [IsAuthenticated],
        'update': [IsAuthenticatedAndOwner],
        'destroy': [IsAuthenticatedAndOwnerOrAdmin],
    }
    parser_classes = (MultiPartParser, FormParser, JSONParser)

    def get_object(self):
        """Return the article an id or a slug addresses."""
        id_or_slug = self.kwargs.get('pk')
        if id_or_slug.isdigit():
            return Article.objects.get(pk=id_or_slug)
        return Article.objects.get(slug=id_or_slug)

    def get_queryset(self):
        """Return the articles the request asks for."""
        search = self.request.query_params.get('search', None)
        categories = self.request.query_params.getlist('category', [])
        is_active = self.request.query_params.get('is_active', None)
        me = self.request.query_params.get('me', None)

        search_kwargs = {
            'title__icontains': search,
        }
        if categories:
            search_kwargs['categories__id__in'] = categories

        me_kwargs = {
            'user': self.request.user,
        }
        if is_active is not None and is_active in ('true', 'false'):
            me_kwargs['is_active'] = is_active.lower() == 'true'

        rules = [
            Search(search, **search_kwargs),
            Category(categories, **search_kwargs),
            Me(me, **me_kwargs),
        ]

        kwargs = {}
        if not me:
            kwargs['is_active'] = True

        for item in RulesFilter(rules).get_res():
            kwargs.update(item.get_param())

        queryset = self.queryset.filter(**kwargs).all().order_by('-id').distinct()

        if not queryset.exists():
            raise NotFound(gettext('not_found'))

        return queryset

    def destroy(self, request, *args, **kwargs):
        """Soft delete the article the request addresses."""
        instance = self.get_object()
        instance.is_delete = True
        instance.save()
        return Response(status=HTTP_204_NO_CONTENT)
