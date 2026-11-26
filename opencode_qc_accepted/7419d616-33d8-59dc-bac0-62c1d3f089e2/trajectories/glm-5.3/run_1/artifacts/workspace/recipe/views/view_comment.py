"""The comment routes."""

from app import permissions, query
from app.generics import CreateModelMixin, UpdateModelMixin
from core.models import Article, Comment, ContentType
from recipe import serializers
from recipe.views.baseview import BaseViewSet
from recipe.views.filter_param import RulesFilter, Search


class CommentViewSet(BaseViewSet, CreateModelMixin, UpdateModelMixin):
    queryset = Comment
    serializer_class = serializers.CommentSerializer
    permission_classes_by_action = {
        'create': [permissions.AllowAny],
        'list': [permissions.AllowAny],
        'update': [permissions.IsAuthenticatedAndOwner],
        'partial_update': [permissions.IsAuthenticatedAndOwner],
    }

    def get_queryset(self):
        """The comments of one type, active and undeleted, newest first."""
        session = self.request.session
        search = self.request.query_params.get('search')

        article_content_type = ContentType.get_for_model(session, Article)
        comment_content_type = ContentType.get_for_model(session, Comment)

        search_kwargs = {'name__icontains': search}
        rules = [Search(search, **search_kwargs)]

        base_kwargs = {'is_active': True, 'is_delete': False}

        comment_type = self.request.query_params.get('comment_type', 'article')
        parent_id = self.request.query_params.get('parent_id')

        criteria = [
            Comment.is_active.is_(base_kwargs['is_active']),
            Comment.is_delete.is_(base_kwargs['is_delete']),
        ]

        if comment_type == 'article':
            active_articles = query.filter(
                session, Article,
                Article.is_active.is_(True), Article.is_delete.is_(False),
            ).order_by(Article.id)
            criteria.extend([
                Comment.content_type_id == article_content_type.pk,
                Comment.object_id.in_(
                    [article.pk for article in active_articles]),
            ])
        elif comment_type == 'comment':
            criteria.append(
                Comment.content_type_id == comment_content_type.pk
            )
            if parent_id:
                criteria.append(Comment.object_id == int(parent_id))

        for rule in RulesFilter(rules):
            if rule.is_check():
                criteria.append(
                    Comment.name.ilike(
                        '%%%s%%' % rule.get_param()['name__icontains']
                    )
                )

        return query.filter(session, Comment, *criteria).order_by(
            Comment.id.desc()
        )

    def get_object(self):
        """A comment by primary key, the collection's own filters applied.

        The route shows article comments, so a reply is the routed 404 the
        retired stack answered with when the type is left at its default;
        the one row is filtered the way the page is, and the ownership the
        update checks is checked against it the same way.
        """
        obj = self.filter_queryset(
            self.get_queryset()).by(
            pk=self.kwargs.get('pk')).get_object_or_404()
        self.check_object_permissions(self.request, obj)
        return obj

    def perform_create(self, serializer):
        """An anonymous author is stored as ``null``, a signed in one kept."""
        if self.request.user.is_anonymous:
            serializer.save()
        else:
            serializer.save(user=self.request.user)
