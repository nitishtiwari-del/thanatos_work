from typing import Any

from sqlalchemy import select

from app import views
from app.permissions import IsAuthenticated, IsAuthenticatedOrReadOnly
from app.translation import gettext as _
from app.wire import NotFound

from core.models import Slider

from recipe import serializers
from recipe.permissions import IsAuthenticatedAndOwner

from .baseview import BaseViewSet
from .filter_param import Me, RulesFilter, Search


class SliderViewSet(BaseViewSet, views.CreateModelMixin):
    """The banners of the front page."""

    model = Slider
    serializer_class = serializers.SliderSerializer
    permission_classes_by_action = {
        'list': [IsAuthenticatedOrReadOnly],
        'retrieve': [IsAuthenticatedOrReadOnly],
        'create': [IsAuthenticated],
        'update': [IsAuthenticatedAndOwner],
    }

    def get_object(self) -> Slider:
        key = self.kwargs.get('pk')
        return self.request.db.scalars(
            select(Slider).where(Slider.id == key)).one()

    def get_queryset(self) -> Any:
        """ self.action == 'list' """
        search = self.request.query_params.get('search', None)
        me = self.request.query_params.get('me', None)

        rules = [
            Search(search, lambda: Slider.title.ilike(f'%{search}%')),
            Me(me, lambda: Slider.user == self.request.user),
        ]

        conditions = [
            Slider.is_active.is_(True),
            Slider.is_delete.is_(False),
        ]

        rf = RulesFilter(rules)
        for item in rf.get_res():
            if item.is_check():
                conditions.extend(item.get_param())

        queryset = select(Slider).where(
            *conditions
        ).order_by(Slider.id.desc()).distinct()

        if self.request.db.scalars(queryset).first() is None:
            raise NotFound(_('not_found'))

        return queryset
