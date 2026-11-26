from typing import Any

from sqlalchemy import select

from app import views
from app.permissions import AllowAny

from core.models import Article, Comment, ContentType

from recipe import serializers
from recipe.permissions import IsAuthenticatedAndOwner

from .baseview import BaseViewSet
from .filter_param import RulesFilter, Search


class CommentViewSet(
    BaseViewSet,
    views.CreateModelMixin,
    views.UpdateModelMixin,
):
    """What readers wrote under an article or under another comment."""

    model = Comment
    serializer_class = serializers.CommentSerializer
    permission_classes_by_action = {'create': [AllowAny],
                                    'list': [AllowAny],
                                    'update': [IsAuthenticatedAndOwner],
                                    'partial_update': [IsAuthenticatedAndOwner]
                                    }

    def get_queryset(self) -> Any:
        session = self.request.db
        article_content_type = ContentType.get_for_model(session, Article)
        comment_content_type = ContentType.get_for_model(session, Comment)
        search = self.request.query_params.get('search')

        rules = [
            Search(search, lambda: Comment.name.ilike(f'%{search}%'))
        ]

        conditions = [
            Comment.is_active.is_(True),
            Comment.is_delete.is_(False),
        ]

        comment_type = self.request.query_params.get('comment_type', 'article')
        parent_id = self.request.query_params.get('parent_id')

        if comment_type == 'article':
            conditions += [
                Comment.content_type_id == article_content_type.id,
                Comment.object_id.in_(
                    select(Article.id).where(
                        Article.is_active.is_(True),
                        Article.is_delete.is_(False),
                    )
                ),
            ]
        elif comment_type == 'comment':
            conditions.append(
                Comment.content_type_id == comment_content_type.id)

            if parent_id:
                conditions.append(Comment.object_id == parent_id)

        rf = RulesFilter(rules)
        for item in rf.get_res():
            if item.is_check():
                conditions.extend(item.get_param())

        return select(Comment).where(
            *conditions
        ).order_by(Comment.id.desc())

    def perform_create(self, serializer: Any) -> None:
        if self.request.user.is_anonymous:
            # save anyone
            serializer.save()
        else:
            serializer.save(user=self.request.user)
