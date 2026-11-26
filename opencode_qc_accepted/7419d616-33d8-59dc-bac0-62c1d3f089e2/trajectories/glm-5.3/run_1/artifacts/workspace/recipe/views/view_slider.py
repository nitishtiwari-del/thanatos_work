"""The slider routes."""

from app import exceptions, permissions, query, translation
from app.generics import CreateModelMixin
from core.models import Slider
from recipe import serializers
from recipe.views.baseview import BaseViewSet
from recipe.views.filter_param import Me, RulesFilter, Search


class SliderViewSet(BaseViewSet, CreateModelMixin):
    queryset = Slider
    serializer_class = serializers.SliderSerializer
    permission_classes_by_action = {
        'list': [permissions.IsAuthenticatedOrReadOnly],
        'retrieve': [permissions.IsAuthenticatedOrReadOnly],
        'create': [permissions.IsAuthenticated],
        'update': [permissions.IsAuthenticatedAndOwner],
    }

    def get_object(self):
        """A slider by primary key."""
        return query.get_row(self.request.session, Slider,
                             pk=self.kwargs.get('pk'))

    def get_queryset(self):
        """The active, undeleted sliders, newest first, none missing."""
        session = self.request.session
        search = self.request.query_params.get('search', None)
        me = self.request.query_params.get('me', None)

        search_kwargs = {'title__icontains': search}
        me_kwargs = {'user': self.request.user}

        rules = [
            Search(search, **search_kwargs),
            Me(me, **me_kwargs),
        ]

        kwargs = {'is_active': True, 'is_delete': False}

        for rule in RulesFilter(rules):
            if rule.is_check():
                kwargs.update(rule.get_param())

        criteria = [
            Slider.is_active.is_(kwargs['is_active']),
            Slider.is_delete.is_(kwargs['is_delete']),
        ]
        if kwargs.get('title__icontains') is not None:
            criteria.append(
                Slider.title.ilike('%%%s%%' % kwargs['title__icontains'])
            )
        if 'user' in kwargs:
            criteria.append(
                Slider.user_id == query.owner_key(kwargs['user'])
            )

        results = query.filter(session, Slider, *criteria).order_by(
            Slider.id.desc()
        ).all()

        if not results:
            raise exceptions.NotFound(translation.gettext('not_found'))

        return results
