"""The page visit routes, open tracking and the staff analytics."""

from __future__ import annotations

import json
import re
from datetime import timedelta

from sqlalchemy import func
from user_agents import parse as parse_user_agent

from app import permissions, query, wire
from app.generics import (
    CreateModelMixin, DestroyModelMixin, GenericViewSet, ListModelMixin,
    RetrieveModelMixin, UpdateModelMixin,
)
from app.router import action
from core.models import Article, PageVisit
from user.admin import serializers

CONTENT_ID_RE = re.compile(r'(.*?)-(\d+)$')
BOT_STRINGS = (
    'bot', 'crawler', 'spider', 'ping', 'lighthouse',
    'slurp', 'search', 'surveillance', 'monitoring',
    'analyzer', 'index', 'archive', 'scrape',
    'http', 'python-requests', 'curl', 'wget',
    'phantom', 'headless', 'selenium',
    'mediapartners-google', 'adsbot-google',
)
LOOPBACK_ADDRESSES = ('127.0.0.1', '::1', 'localhost')


class PageVisitViewSet(GenericViewSet, ListModelMixin, CreateModelMixin,
                       RetrieveModelMixin, UpdateModelMixin,
                       DestroyModelMixin):
    """The page visits the staff reads and the open tracking writes."""

    queryset = PageVisit
    serializer_class = serializers.PageVisitSerializer

    def get_permissions(self):
        """Tracking and the analytics are open, the rest staff only."""
        if self.action in ('track_page_visit', 'visitor_statistics',
                           'content_performance', 'referrer_analysis'):
            permission_classes = [permissions.AllowAny]
        else:
            permission_classes = [permissions.IsAdminUser]
        return [permission() for permission in permission_classes]

    def get_object(self):
        """A visit by primary key, a miss answered as the routed 404."""
        return query.get_object_or_404(self.request.session, PageVisit,
                                       pk=self.kwargs.get('pk'))

    def filter_queryset(self, results):
        """The visits, newest first."""
        return query.filter(self.request.session, PageVisit).order_by(
            PageVisit.timestamp.desc()
        ).all()

    # -- the open tracking --------------------------------------------------

    @staticmethod
    def _is_bot(ua_string: str, user_agent) -> bool:
        """True when the request looks like a bot."""
        return any(bot in ua_string.lower() for bot in BOT_STRINGS) or \
            user_agent.is_bot

    def _get_request_data(self, request):
        """Extract and process the data a visit is recorded from."""
        ip_address = (
            request.meta.get('HTTP_X_FORWARDED_FOR', '') or
            request.meta.get('HTTP_X_REAL_IP', '') or
            request.meta.get('REMOTE_ADDR', '')
        ).split(',')[0].strip()

        if ip_address in LOOPBACK_ADDRESSES:
            return None

        try:
            body_data = json.loads(request.body) if request.body else {}
        except json.JSONDecodeError:
            body_data = {}

        path = body_data.get('path', request.path)
        content_id = None

        match = CONTENT_ID_RE.search(path)
        if match:
            content_id = match.group(2)
            session = request.session
            article = query.lookup(session, Article, pk=content_id).first()
            if article is not None:
                article.read_count += 1
                article.save(session)

        return {
            'path': path,
            'content_id': content_id,
            'referrer': body_data.get('referrer',
                                      request.meta.get('HTTP_REFERER')),
            'ip_address': ip_address,
            'language': request.meta.get('HTTP_ACCEPT_LANGUAGE', 'en')[:10],
            'user_agent': request.meta.get('HTTP_USER_AGENT', ''),
            'ga_client_id': request.cookies.get('_ga'),
            'ga_session_id': request.cookies.get('_ga_369S5MD2X3'),
            'gads_id': request.cookies.get('__gads'),
            'gpi_uid': request.cookies.get('__gpi'),
        }

    @action(['POST'], detail=False)
    def track_page_visit(self, request, **kwargs):
        """Record a visit, refusing one from a bot."""
        data = self._get_request_data(request)
        user_agent = parse_user_agent(data['user_agent'])

        if self._is_bot(data['user_agent'], user_agent):
            return wire.json_response(
                {'status': 'ignored', 'reason': 'bot_detected'}
            )

        content_owner = None
        if data['content_id']:
            article = query.lookup(request.session, Article,
                                   pk=data['content_id']).first()
            if article is not None:
                content_owner = article.user

        page_visit = PageVisit(
            user=content_owner,
            path=data['path'],
            content_id=data['content_id'],
            ip_address=data['ip_address'],
            user_agent=data['user_agent'],
            referrer=data['referrer'],
            method=request.method,
            language=data['language'],
            device_type=('mobile' if user_agent.is_mobile else
                         'tablet' if user_agent.is_tablet else 'desktop'),
            browser=user_agent.browser.family,
            os=user_agent.os.family,
            device_brand=user_agent.device.brand,
            device_model=user_agent.device.model,
            ga_client_id=data['ga_client_id'],
            ga_session_id=data['ga_session_id'],
            gads_id=data['gads_id'],
            gpi_uid=data['gpi_uid'],
        )
        page_visit.save(request.session)
        return wire.json_response({'status': 'success'})

    # -- the analytics -----------------------------------------------------

    @staticmethod
    def _get_date_range(period):
        """The window a period names."""
        from core.models.base import utcnow

        now = utcnow()
        if period == 'day':
            start_date = now.replace(hour=0, minute=0, second=0,
                                     microsecond=0)
        elif period == 'week':
            start_date = (now - timedelta(days=now.weekday())).replace(
                hour=0, minute=0, second=0, microsecond=0
            )
        elif period == 'month':
            start_date = (now - timedelta(days=30)).replace(
                hour=0, minute=0, second=0, microsecond=0)
        elif period == 'year':
            start_date = (now - timedelta(days=365)).replace(
                hour=0, minute=0, second=0, microsecond=0)
        else:
            return None, None
        return start_date, now

    def _filter_queryset(self, request):
        """The visits the period or the window and the caller narrow on."""
        session = request.session
        period = request.query_params.get('period')
        start_date = request.query_params.get('start_date')
        end_date = request.query_params.get('end_date')
        user_id = request.user.id

        criteria = []
        if start_date and end_date:
            criteria.append(PageVisit.timestamp.between(
                _as_datetime(start_date), _as_datetime(end_date)))
        elif period:
            window_start, window_end = self._get_date_range(period)
            if window_start and window_end:
                criteria.append(PageVisit.timestamp.between(
                    window_start, window_end))

        if user_id:
            criteria.append(PageVisit.user_id == user_id)

        return query.filter(session, PageVisit, *criteria)

    @action(['GET'], detail=False)
    def visitor_statistics(self, request, **kwargs):
        """Visitor statistics over the window the request names."""
        lookup = self._filter_queryset(request)

        return wire.json_response({
            'period_info': {
                'period': request.query_params.get('period', 'all'),
                'start_date': request.query_params.get('start_date'),
                'end_date': request.query_params.get('end_date'),
            },
            'total_visits': lookup.count(),
            'device_distribution': _distribution(
                lookup, PageVisit.device_type),
            'browser_distribution': _distribution(lookup, PageVisit.browser),
            'os_distribution': _distribution(lookup, PageVisit.os),
            'most_visited_pages': _ranked(lookup, PageVisit.path,
                                          'visit_count', 10),
            'traffic_by_hour': _traffic_by_hour(lookup),
        })

    @action(['GET'], detail=False)
    def content_performance(self, request, **kwargs):
        """Content performance metrics, the time spent averaged."""
        lookup = self._filter_queryset(request).filter(
            PageVisit.content_id.isnot(None)
        )

        time_spent = query.model_column(PageVisit, 'time_spent')
        performance = [
            {'content_id': content_id, 'total_visits': visits,
             'unique_visitors': visitors, 'avg_time_spent': average,
             'device_breakdown': breakdown}
            for content_id, visits, visitors, average, breakdown in
            lookup.session.execute(
                lookup.select_columns(
                    PageVisit.content_id,
                    func.count(PageVisit.id).label('total_visits'),
                    func.count(func.distinct(PageVisit.ip_address))
                    .label('unique_visitors'),
                    func.avg(time_spent).label('avg_time_spent'),
                    func.count(PageVisit.device_type)
                    .label('device_breakdown'))
                .group_by(PageVisit.content_id)
                .order_by(func.count(PageVisit.id).desc())
            ).all()
        ]

        return wire.json_response({
            'period_info': {
                'period': request.query_params.get('period', 'all'),
                'start_date': request.query_params.get('start_date'),
                'end_date': request.query_params.get('end_date'),
            },
            'performance': performance,
        })

    @action(['GET'], detail=False)
    def referrer_analysis(self, request, **kwargs):
        """Referrer analysis, a visit with no referrer left out."""
        lookup = self._filter_queryset(request).filter(
            PageVisit.referrer.isnot(None),
            PageVisit.referrer != '',
        )

        return wire.json_response({
            'period_info': {
                'period': request.query_params.get('period', 'all'),
                'start_date': request.query_params.get('start_date'),
                'end_date': request.query_params.get('end_date'),
            },
            'referrers': _referrer_counts(lookup),
        })


def _distribution(lookup, column):
    """The rows of one column with their counts."""
    return [
        {column.name: entry, 'count': count}
        for entry, count in lookup.session.execute(
            lookup.select_columns(column, func.count(PageVisit.id))
            .group_by(column)
        ).all()
    ]


def _ranked(lookup, column, label, limit):
    """The rows of one column, ranked by how often they were visited."""
    return [
        {column.name: entry, label: count}
        for entry, count in lookup.session.execute(
            lookup.select_columns(column, func.count(PageVisit.id))
            .group_by(column)
            .order_by(func.count(PageVisit.id).desc())
            .limit(limit)
        ).all()
    ]


def _traffic_by_hour(lookup):
    """The visits bucketed by the hour of their timestamp."""
    hour = func.extract('hour', PageVisit.timestamp)
    return [
        {'hour': entry, 'count': count}
        for entry, count in lookup.session.execute(
            lookup.select_columns(hour, func.count(PageVisit.id))
            .group_by(hour).order_by(hour)
        ).all()
    ]


def _referrer_counts(lookup):
    """The referrers with their visits and unique visitors."""
    return [
        {'referrer': entry, 'visit_count': visits,
         'unique_visitors': visitors}
        for entry, visits, visitors in lookup.session.execute(
            lookup.select_columns(
                PageVisit.referrer,
                func.count(PageVisit.id).label('visit_count'),
                func.count(func.distinct(PageVisit.ip_address))
                .label('unique_visitors'))
            .group_by(PageVisit.referrer)
            .order_by(func.count(PageVisit.id).desc())
        ).all()
    ]


def _as_datetime(value):
    """The instant a request names, read as the retired stack read it."""
    from datetime import datetime

    try:
        return datetime.fromisoformat(value)
    except (TypeError, ValueError):
        return None
