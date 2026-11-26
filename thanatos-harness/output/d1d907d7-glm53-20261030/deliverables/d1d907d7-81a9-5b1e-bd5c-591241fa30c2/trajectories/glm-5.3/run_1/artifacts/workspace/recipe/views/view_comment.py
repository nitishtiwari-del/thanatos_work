"""The comments the API answers with."""
from app.api.permissions import AllowAny
from core.models import Article, Comment
from core.models import ContentType

from recipe import serializers
from recipe.permissions import IsAuthenticatedAndOwner

from app.api.viewsets import CreateModelMixin
from .baseview import BaseViewSet
from .filter_param import RulesFilter, Search


class CommentViewSet(BaseViewSet, CreateModelMixin):
    """The comments of the articles and of the other comments."""

    queryset = Comment.objects.all()
    serializer_class = serializers.CommentSerializer
    permission_classes_by_action = {'create': [AllowAny],
                                    'list': [AllowAny],
                                    'update': [IsAuthenticatedAndOwner],
                                    'partial_update': [IsAuthenticatedAndOwner]}

    def get_queryset(self):
        """Return the comments the request asks for."""
        article_content_type = ContentType.objects.get_for_model(Article)
        comment_content_type = ContentType.objects.get_for_model(Comment)
        search = self.request.query_params.get('search')

        search_kwargs = {
            'name__icontains': search,
        }

        rules = [
            Search(search, **search_kwargs),
        ]

        kwargs = {
            'is_active': True,
            'is_delete': False,
        }

        comment_type = self.request.query_params.get('comment_type', 'article')
        parent_id = self.request.query_params.get('parent_id')

        if comment_type == 'article':
            kwargs.update({
                'content_type': article_content_type,
                'object_id__in': Article.objects.filter(
                    is_active=True,
                    is_delete=False,
                ).all(),
            })
        elif comment_type == 'comment':
            kwargs.update({
                'content_type': comment_content_type,
            })
            if parent_id:
                kwargs['object_id'] = parent_id

        for item in RulesFilter(rules).get_res():
            kwargs.update(item.get_param())

        return self.queryset.filter(**kwargs).all().order_by('-id')

    def perform_create(self, serializer):
        """Save the comment in the name of the user that wrote it."""
        if self.request.user.is_anonymous:
            serializer.save()
        else:
            serializer.save(user=self.request.user)
