"""The sliders the API answers with."""
from app.api.exceptions import NotFound
from app.api.permissions import IsAuthenticated, IsAuthenticatedOrReadOnly
from app.i18n import gettext
from core.models import Slider

from recipe import serializers
from recipe.permissions import IsAuthenticatedAndOwner

from app.api.viewsets import CreateModelMixin
from .baseview import BaseViewSet
from .filter_param import Me, RulesFilter, Search


class SliderViewSet(BaseViewSet, CreateModelMixin):
    """The sliders of the front page."""

    queryset = Slider.objects.all()
    serializer_class = serializers.SliderSerializer
    permission_classes_by_action = {
        'list': [IsAuthenticatedOrReadOnly],
        'retrieve': [IsAuthenticatedOrReadOnly],
        'create': [IsAuthenticated],
        'update': [IsAuthenticatedAndOwner],
    }

    def get_object(self):
        """Return the slider an id addresses."""
        return Slider.objects.get(pk=self.kwargs.get('pk'))

    def get_queryset(self):
        """Return the sliders the request asks for."""
        search = self.request.query_params.get('search', None)
        me = self.request.query_params.get('me', None)

        search_kwargs = {
            'title__icontains': search,
        }

        me_kwargs = {
            'user': self.request.user,
        }

        rules = [
            Search(search, **search_kwargs),
            Me(me, **me_kwargs),
        ]

        kwargs = {
            'is_active': True,
            'is_delete': False,
        }

        for item in RulesFilter(rules).get_res():
            kwargs.update(item.get_param())

        queryset = self.queryset.filter(**kwargs).all().order_by('-id').distinct()

        if not queryset.exists():
            raise NotFound(gettext('not_found'))

        return queryset
