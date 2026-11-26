import json
import re

from datetime import datetime, timedelta
from typing import Any

from sqlalchemy import Integer, cast, distinct, func, or_, select, update
from user_agents import parse

from app import views, wire
from app.permissions import AllowAny, IsAdminUser
from app.utils import make_aware, now
from app.wire import Response

from core.models.model_article import Article
from core.models.model_page_visit import PageVisit

from user.admin import serializers


class PageVisitViewSet(views.ModelViewSet):
    """The requests visitors made to the site."""

    model = PageVisit
    serializer_class = serializers.PageVisitSerializer

    def get_queryset(self) -> Any:
        return select(PageVisit).order_by(PageVisit.timestamp.desc())

    def get_permissions(self) -> list[Any]:
        if self.action in ['track_page_visit', 'visitor_statistics',
                           'content_performance', 'referrer_analysis']:
            permission_classes = [AllowAny]
        else:
            permission_classes = [IsAdminUser]
        return [permission() for permission in permission_classes]

    def _is_bot(self, ua_string: str, user_agent: Any) -> bool:
        """Check if the request is from a bot"""
        common_bot_strings = [
            'bot', 'crawler', 'spider', 'ping', 'lighthouse',
            'slurp', 'search', 'surveillance', 'monitoring',
            'analyzer', 'index', 'archive', 'scrape',
            'http', 'python-requests', 'curl', 'wget',
            'phantom', 'headless', 'selenium',
            'mediapartners-google', 'adsbot-google'
        ]
        return any(bot in ua_string.lower() for bot in common_bot_strings) or \
            user_agent.is_bot

    def _get_request_data(self, request: Any) -> dict[str, Any] | None:
        """Extract and process request data"""

        ip_address = (
            request.headers.get('x-forwarded-for', '') or
            request.headers.get('x-real-ip', '') or
            request.client_host or ''
        ).split(',')[0].strip()

        if ip_address in ('127.0.0.1', '::1', 'localhost'):
            return None

        try:
            body_data = json.loads(request.body) if request.body else {}
        except json.JSONDecodeError:
            body_data = {}

        path = body_data.get('path', request.path)
        content_id = None

        if match := re.search(r'(.*?)-(\d+)$', path):
            content_id = match.group(2)
            request.db.execute(
                update(Article)
                .where(Article.id == int(content_id))
                .values(read_count=Article.read_count + 1)
            )
            request.db.commit()

        return {
            'path': path,
            'content_id': content_id,
            'referrer': body_data.get('referrer',
                                      request.headers.get('referer')),
            'ip_address': ip_address,
            'language': request.headers.get('accept-language', 'en')[:10],
            'user_agent': request.headers.get('user-agent', ''),
            'ga_client_id': request.COOKIES.get('_ga'),
            'ga_session_id': request.COOKIES.get('_ga_369S5MD2X3'),
            'gads_id': request.COOKIES.get('__gads'),
            'gpi_uid': request.COOKIES.get('__gpi')
        }

    @views.action(detail=False, methods=['post'])
    def track_page_visit(self, request: Any, *args: Any,
                         **kwargs: Any) -> Response:
        """Record the request a visitor made."""
        data = self._get_request_data(request)
        user_agent = parse(data['user_agent'])

        if self._is_bot(data['user_agent'], user_agent):
            return Response(
                {'status': 'ignored', 'reason': 'bot_detected'},
                status=wire.HTTP_200_OK
            )

        content_owner = None
        if data['content_id']:
            content = request.db.get(Article, int(data['content_id']))
            if content is not None:
                content_owner = content.user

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
            gpi_uid=data['gpi_uid']
        )

        page_visit.save(request.db)
        return Response(
            {'status': 'success'},
            status=wire.HTTP_200_OK
        )

    def _get_date_range(self, period: str) -> tuple[Any, Any]:
        """Calculate date range for a given period"""
        moment = now()
        if period == 'day':
            start_date = moment.replace(hour=0, minute=0, second=0,
                                        microsecond=0)
        elif period == 'week':
            # Get the start of the current week (Monday)
            start_date = (moment - timedelta(days=moment.weekday())).replace(
                hour=0, minute=0, second=0, microsecond=0
            )
        elif period == 'month':
            start_date = (moment - timedelta(days=30)).replace(
                hour=0, minute=0, second=0, microsecond=0)
        elif period == 'year':
            start_date = (moment - timedelta(days=365)).replace(
                hour=0, minute=0, second=0, microsecond=0)
        else:  # all time
            return None, None
        return start_date, moment

    def _filter_conditions(self, request: Any) -> list[Any]:
        """Work out the conditions the query string asks for"""
        period = request.query_params.get('period')
        start_date = request.query_params.get('start_date')
        end_date = request.query_params.get('end_date')
        user_id = request.user.id
        conditions = []

        # Date filter
        if start_date and end_date:
            conditions.append(PageVisit.timestamp.between(
                self._as_moment(start_date), self._as_moment(end_date)))
        elif period:
            start_date, end_date = self._get_date_range(period)
            if start_date and end_date:
                conditions.append(
                    PageVisit.timestamp.between(start_date, end_date))

        # User filter
        if user_id:
            conditions.append(PageVisit.user_id == user_id)

        return conditions

    def _as_moment(self, given: str) -> datetime:
        """Read a moment the query string names."""
        return make_aware(datetime.fromisoformat(given))

    def _period_info(self, request: Any) -> dict[str, Any]:
        return {
            'period': request.query_params.get('period', 'all'),
            'start_date': request.query_params.get('start_date'),
            'end_date': request.query_params.get('end_date'),
        }

    def _counted_by(self, request: Any, column: Any,
                    label: str) -> list[dict[str, Any]]:
        """Count the visits of each value of a column."""
        rows = request.db.execute(
            select(column, func.count(PageVisit.id).label('count'))
            .where(*self._filter_conditions(request))
            .group_by(column)
        )
        return [{label: value, 'count': count} for value, count in rows]

    @views.action(detail=False, methods=['GET'])
    def visitor_statistics(self, request: Any, *args: Any,
                           **kwargs: Any) -> Response:
        """Visitor statistics"""
        conditions = self._filter_conditions(request)

        pages = request.db.execute(
            select(PageVisit.path,
                   func.count(PageVisit.id).label('visit_count'))
            .where(*conditions)
            .group_by(PageVisit.path)
            .order_by(func.count(PageVisit.id).desc())
            .limit(10)
        )
        hour = cast(func.extract('hour', PageVisit.timestamp), Integer)
        hours = request.db.execute(
            select(hour.label('hour'), func.count(PageVisit.id).label('count'))
            .where(*conditions)
            .group_by(hour)
            .order_by(hour)
        )

        stats = {
            'period_info': self._period_info(request),
            'total_visits': request.db.scalar(
                select(func.count(PageVisit.id)).where(*conditions)),
            'device_distribution': self._counted_by(
                request, PageVisit.device_type, 'device_type'),
            'browser_distribution': self._counted_by(
                request, PageVisit.browser, 'browser'),
            'os_distribution': self._counted_by(
                request, PageVisit.os, 'os'),
            'most_visited_pages': [
                {'path': path, 'visit_count': visit_count}
                for path, visit_count in pages
            ],
            'traffic_by_hour': [
                {'hour': moment, 'count': count} for moment, count in hours
            ],
        }
        return Response(stats, status=wire.HTTP_200_OK)

    @views.action(detail=False, methods=['GET'])
    def content_performance(self, request: Any, *args: Any,
                            **kwargs: Any) -> Response:
        """Content performance metrics"""
        conditions = self._filter_conditions(request)
        conditions.append(PageVisit.content_id.is_not(None))

        rows = request.db.execute(
            select(
                PageVisit.content_id,
                func.count(PageVisit.id).label('total_visits'),
                func.count(distinct(PageVisit.ip_address)).label(
                    'unique_visitors'),
                func.avg(PageVisit.time_spent).label('avg_time_spent'),
                func.count(PageVisit.device_type).label('device_breakdown'),
            )
            .where(*conditions)
            .group_by(PageVisit.content_id)
            .order_by(func.count(PageVisit.id).desc())
        )

        performance = [
            {
                'content_id': row.content_id,
                'total_visits': row.total_visits,
                'unique_visitors': row.unique_visitors,
                'avg_time_spent': row.avg_time_spent,
                'device_breakdown': row.device_breakdown,
            }
            for row in rows
        ]

        return Response({
            'period_info': self._period_info(request),
            'performance': performance
        }, status=wire.HTTP_200_OK)

    @views.action(detail=False, methods=['GET'])
    def referrer_analysis(self, request: Any, *args: Any,
                          **kwargs: Any) -> Response:
        """Referrer analysis"""
        conditions = self._filter_conditions(request)
        conditions.append(
            ~or_(PageVisit.referrer.is_(None), PageVisit.referrer == ''))

        rows = request.db.execute(
            select(
                PageVisit.referrer,
                func.count(PageVisit.id).label('visit_count'),
                func.count(distinct(PageVisit.ip_address)).label(
                    'unique_visitors'),
            )
            .where(*conditions)
            .group_by(PageVisit.referrer)
            .order_by(func.count(PageVisit.id).desc())
        )

        referrers = [
            {
                'referrer': row.referrer,
                'visit_count': row.visit_count,
                'unique_visitors': row.unique_visitors,
            }
            for row in rows
        ]

        return Response({
            'period_info': self._period_info(request),
            'referrers': referrers
        }, status=wire.HTTP_200_OK)
