"""The back ends the collections of the API are filtered with."""
import core.lookups as lookups

def _model_of(view):
    """Return the model the view answers with."""
    model = getattr(view, 'model', None)
    if model is not None:
        return model
    queryset = getattr(view, 'queryset', None)
    if queryset is None:
        return None
    return getattr(queryset, 'model', None)


def _is_boolean(column):
    """Return whether a column holds a truth value."""
    from sqlalchemy import types

    return isinstance(column.type, types.Boolean)


def _clauses(queryset, model):
    """Return the statements and joins a query is built of."""
    statement = getattr(queryset, 'statement', None)
    if statement is None and hasattr(queryset, 'statement'):
        statement = queryset.statement()
    joins = getattr(queryset, 'joins', [])
    return statement, joins


class BaseFilterBackend:
    """Base of every filter back end."""

    def filter_queryset(self, request, queryset, view):
        """Return the queryset the request narrows down."""
        raise NotImplementedError('filter_queryset() must be implemented')


class SearchFilter(BaseFilterBackend):
    """Narrows a collection down to the rows a search term matches."""

    search_param = 'search'
    search_title = 'Search'

    def get_search_terms(self, request):
        """Return the search terms of the request, without its null bytes."""
        params = request.query_params.get(self.search_param, '')
        params = params.replace('\x00', '')
        return [term for term in params.replace(',', ' ').split() if term]

    def get_search_fields(self, view):
        """Return the fields a search term is matched against."""
        return getattr(view, 'search_fields', None)

    def filter_queryset(self, request, queryset, view):
        """Return the rows a term matches, in any of the search fields."""
        search_terms = self.get_search_terms(request)
        search_fields = self.get_search_fields(view)
        model = _model_of(view)

        if not search_terms or not search_fields:
            return queryset

        clauses = []
        for term in search_terms:
            term_clauses = [
                lookups.clause(lookups.column(model, field.replace('.', '__')),
                               'icontains', term)
                for field in search_fields
            ]
            if len(term_clauses) == 1:
                clauses.append(term_clauses[0])
            else:
                from sqlalchemy import or_

                clauses.append(or_(*term_clauses))

        return _filtered(queryset, model, clauses)


class FieldFilterBackend(BaseFilterBackend):
    """Narrows a collection down with the parameters a view names."""

    boolean_values = {'true': True, 'false': False, '1': True, '0': False}

    def get_filterset_fields(self, view):
        """Return the fields a request may filter the collection with."""
        return getattr(view, 'filterset_fields', ()) or ()

    def filter_queryset(self, request, queryset, view):
        """Return the rows the parameters of the request name."""
        fields = self.get_filterset_fields(view)
        model = _model_of(view)
        clauses = []

        for field in fields:
            if field not in request.query_params:
                continue

            column = lookups.column(model, field)
            value = request.query_params.get(field)

            if _is_boolean(column):
                if value not in self.boolean_values:
                    from sqlalchemy import false

                    clauses.append(false())
                    continue
                clauses.append(column == self.boolean_values[value])
                continue

            clauses.append(column == value)

        if not clauses:
            return queryset

        return _filtered(queryset, model, clauses)


def _filtered(queryset, model, clauses):
    """Return the query the clauses narrow down, whatever wraps it."""
    from core.queryset import QuerySet

    if isinstance(queryset, QuerySet):
        for clause in clauses:
            queryset = queryset._clone(statement=queryset._statement.where(clause))
        return queryset

    statement = getattr(queryset, 'statement', None)
    if statement is not None:
        from sqlalchemy import select

        new = select(model)
        clause = statement.whereclause
        if clause is not None:
            new = new.where(clause)
        for condition in clauses:
            new = new.where(condition)
        return new

    query = queryset
    return query.filter(*clauses)
