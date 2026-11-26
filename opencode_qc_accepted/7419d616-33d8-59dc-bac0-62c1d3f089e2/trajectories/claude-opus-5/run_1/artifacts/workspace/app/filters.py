"""Narrowing a collection by what the query string asks for."""

from typing import Any

from sqlalchemy import or_


class SearchFilter:
    """Narrow a collection by a word in any of the searched columns."""

    search_param = 'search'

    def filter_queryset(self, request: Any, queryset: Any,
                        view: Any) -> Any:
        term = request.query_params.get(self.search_param)
        search_fields = getattr(view, 'search_fields', ())
        if not term or not search_fields:
            return queryset
        return queryset.where(or_(*[
            getattr(view.model, name).ilike(f'%{term}%')
            for name in search_fields
        ]))


class FieldFilter:
    """Narrow a collection by the flags the query string names."""

    TRUE_VALUES = ('true', 'True', '1')
    FALSE_VALUES = ('false', 'False', '0')

    def filter_queryset(self, request: Any, queryset: Any,
                        view: Any) -> Any:
        for name in getattr(view, 'filterset_fields', ()):
            given = request.query_params.get(name)
            if given in self.TRUE_VALUES:
                queryset = queryset.where(getattr(view.model, name).is_(True))
            elif given in self.FALSE_VALUES:
                queryset = queryset.where(getattr(view.model, name).is_(False))
        return queryset
