"""The page visits the admin API answers with."""
import json
import re
from datetime import datetime, timedelta

from user_agents import parse

from app.api.permissions import AllowAny, IsAdminUser
from app.api.response import Response
from app.api.status import HTTP_200_OK
from app.api.viewsets import ModelViewSet, action
from core.aggregates import Avg, Count, ExtractHour, queryset as annotate
from core.models import Article
from core.models.model_page_visit import PageVisit
from core.pagination import CustomPagination
from core.lookups import Q

from user.admin import serializers


class PageVisitViewSet(ModelViewSet):
    """The visits of the pages of the site."""

    queryset = PageVisit.objects.all()
    serializer_class = serializers.PageVisitSerializer
    pagination_class = CustomPagination

    def get_permissions(self):
        """Track and analyse the visits without a user."""
        if self.action in ['track_page_visit', 'visitor_statistics',
                           'content_performance', 'referrer_analysis']:
            permission_classes = [AllowAny]
        else:
            permission_classes = [IsAdminUser]
        return [permission() for permission in permission_classes]

    def _is_bot(self, ua_string, user_agent):
        """Check if the request is from a bot."""
        common_bot_strings = [
            'bot', 'crawler', 'spider', 'ping', 'lighthouse',
            'slurp', 'search', 'surveillance', 'monitoring',
            'analyzer', 'index', 'archive', 'scrape',
            'http', 'python-requests', 'curl', 'wget',
            'phantom', 'headless', 'selenium',
            'mediapartners-google', 'adsbot-google',
        ]
        return any(bot in ua_string.lower() for bot in common_bot_strings) or \
            user_agent.is_bot

    def _get_request_data(self, request):
        """Extract and process request data."""
        ip_address = (
            request.META.get('HTTP_X_FORWARDED_FOR', '') or
            request.META.get('HTTP_X_REAL_IP', '') or
            request.META.get('REMOTE_ADDR', '')
        ).split(',')[0].strip()

        # The requests of the machine the site runs on are not tracked.
        if ip_address in ('127.0.0.1', '::1', 'localhost'):
            return None

        try:
            body_data = json.loads(request.body) if request.body else {}
        except json.JSONDecodeError:
            body_data = {}

        path = body_data.get('path', request.path)
        content_id = None

        match = re.search(r'(.*?)-(\d+)$', path)
        if match:
            content_id = match.group(2)
            Article.objects.filter(pk=content_id).update(
                read_count=Article.read_count + 1)

        return {
            'path': path,
            'content_id': content_id,
            'referrer': body_data.get('referrer',
                                      request.META.get('HTTP_REFERER')),
            'ip_address': ip_address,
            'language': request.META.get('HTTP_ACCEPT_LANGUAGE', 'en')[:10],
            'user_agent': request.META.get('HTTP_USER_AGENT', ''),
            'ga_client_id': request.COOKIES.get('_ga'),
            'ga_session_id': request.COOKIES.get('_ga_369S5MD2X3'),
            'gads_id': request.COOKIES.get('__gads'),
            'gpi_uid': request.COOKIES.get('__gpi'),
        }

    @action(detail=False, methods=['post'])
    def track_page_visit(self, request):
        """Store the visit the request reports."""
        data = self._get_request_data(request)
        if data is None:
            return Response({'status': 'success'}, status=HTTP_200_OK)

        user_agent = parse(data['user_agent'])

        if self._is_bot(data['user_agent'], user_agent):
            return Response(
                {'status': 'ignored', 'reason': 'bot_detected'},
                status=HTTP_200_OK,
            )

        content_owner = None
        if data['content_id']:
            try:
                content = Article.objects.get(id=data['content_id'])
                content_owner = content.user
            except Article.DoesNotExist:
                pass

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

        page_visit.save()
        return Response(
            {'status': 'success'},
            status=HTTP_200_OK,
        )

    def _get_date_range(self, period):
        """Calculate date range for a given period."""
        now = datetime.utcnow()
        if period == 'day':
            start_date = now.replace(hour=0, minute=0, second=0, microsecond=0)
        elif period == 'week':
            start_date = (now - timedelta(days=now.weekday())).replace(
                hour=0, minute=0, second=0, microsecond=0,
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

    def _filter_queryset(self, queryset, request):
        """Filter queryset based on parameters."""
        period = request.query_params.get('period')
        start_date = request.query_params.get('start_date')
        end_date = request.query_params.get('end_date')
        user_id = request.user.id

        if start_date and end_date:
            queryset = queryset.filter(
                timestamp__range=[start_date, end_date])
        elif period:
            start_date, end_date = self._get_date_range(period)
            if start_date and end_date:
                queryset = queryset.filter(
                    timestamp__range=[start_date, end_date])

        if user_id:
            queryset = queryset.filter(user_id=user_id)

        return queryset

    @action(detail=False, methods=['GET'])
    def visitor_statistics(self, request):
        """Visitor statistics."""
        queryset = self._filter_queryset(PageVisit.objects.all(), request)

        stats = {
            'period_info': {
                'period': request.query_params.get('period', 'all'),
                'start_date': request.query_params.get('start_date'),
                'end_date': request.query_params.get('end_date'),
            },
            'total_visits': queryset.count(),
            'device_distribution': list(
                annotate(queryset, PageVisit).values('device_type').annotate(
                    count=Count('id'))),
            'browser_distribution': list(
                annotate(queryset, PageVisit).values('browser').annotate(
                    count=Count('id'),
                )),
            'os_distribution': list(
                annotate(queryset, PageVisit).values('os').annotate(
                    count=Count('id'),
                )),
            'most_visited_pages': list(
                annotate(queryset, PageVisit).values('path').annotate(
                    visit_count=Count('id'),
                ).order_by('-visit_count')[:10]),
            'traffic_by_hour': list(
                annotate(queryset, PageVisit).annotate(
                    hour=ExtractHour('timestamp'),
                ).values('hour').annotate(count=Count('id')).order_by('hour')),
        }
        return Response(stats, status=HTTP_200_OK)

    @action(detail=False, methods=['GET'])
    def content_performance(self, request):
        """Content performance metrics."""
        queryset = self._filter_queryset(
            PageVisit.objects.filter(content_id__isnull=False),
            request,
        )

        performance = list(annotate(queryset, PageVisit).values(
            'content_id',
        ).annotate(
            total_visits=Count('id'),
            unique_visitors=Count('ip_address', distinct=True),
            avg_time_spent=Avg('time_spent'),
            device_breakdown=Count('device_type'),
        ).order_by('-total_visits'))

        return Response({
            'period_info': {
                'period': request.query_params.get('period', 'all'),
                'start_date': request.query_params.get('start_date'),
                'end_date': request.query_params.get('end_date'),
            },
            'performance': performance,
        }, status=HTTP_200_OK)

    @action(detail=False, methods=['GET'])
    def referrer_analysis(self, request):
        """Referrer analysis."""
        queryset = self._filter_queryset(
            PageVisit.objects.exclude(
                Q(referrer__isnull=True) | Q(referrer=''),
            ),
            request,
        )

        referrers = list(annotate(queryset, PageVisit).values('referrer').annotate(
            visit_count=Count('id'),
            unique_visitors=Count('ip_address', distinct=True),
        ).order_by('-visit_count'))

        return Response({
            'period_info': {
                'period': request.query_params.get('period', 'all'),
                'start_date': request.query_params.get('start_date'),
                'end_date': request.query_params.get('end_date'),
            },
            'referrers': referrers,
        }, status=HTTP_200_OK)
