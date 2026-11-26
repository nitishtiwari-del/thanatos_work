"""The tests of the admin API of the users and of the page visits."""
from app.api.test import APIClient, TestCase
from core.models import Article, PageVisit, get_user_model
from core.urls import reverse


class UserAdminAPITests(TestCase):
    """The users the staff of the site answers for."""

    def setUp(self):
        self.client = APIClient()
        self.admin_user = get_user_model().objects.create_superuser(
            email='admin@example.com',
            password='testpass123',
        )
        self.client.force_authenticate(user=self.admin_user)

        self.regular_user = get_user_model().objects.create_user(
            email='user@example.com',
            password='testpass123',
            name='Test User',
            is_staff=False,
            is_superuser=False,
        )

    def test_list_users(self):
        url = reverse('user:admin:users-list')
        res = self.client.get(url)

        self.assertEqual(res.status_code, 200)
        self.assertTrue(len(res.data) >= 2)

    def test_user_detail(self):
        url = reverse('user:admin:users-detail',
                       args=[self.regular_user.id])
        res = self.client.get(url)

        self.assertEqual(res.status_code, 200)
        self.assertEqual(res.data['email'], self.regular_user.email)
        self.assertEqual(res.data['name'], self.regular_user.name)

    def test_update_user(self):
        url = reverse('user:admin:users-detail',
                       args=[self.regular_user.id])
        payload = {
            'is_active': True,
        }
        res = self.client.patch(url, payload)

        self.assertEqual(res.status_code, 200)
        self.regular_user.refresh_from_db()
        self.assertTrue(self.regular_user.is_active)

    def test_delete_user(self):
        url = reverse('user:admin:users-detail',
                       args=[self.regular_user.id])
        res = self.client.delete(url)

        self.assertEqual(res.status_code, 204)
        self.regular_user.refresh_from_db()
        self.assertTrue(self.regular_user.is_delete)

    def test_the_staff_of_the_site_only(self):
        client = APIClient()
        client.force_authenticate(user=self.regular_user)

        url = reverse('user:admin:users-list')
        res = client.get(url)

        self.assertEqual(res.status_code, 403)


class PageVisitAdminApiTests(TestCase):
    """The page visits the site tracks."""

    def setUp(self):
        self.client = APIClient()
        self.admin_user = get_user_model().objects.create_superuser(
            email='admin@example.com',
            password='testpass123',
        )

    def test_track_page_visit(self):
        url = reverse('user:admin:page-visits-track-page-visit')
        res = self.client.post(url, {
            'path': '/articles/python-nasil-ogrenilir-5',
            'referrer': 'https://www.google.com',
        }, format='json', headers={'X-Forwarded-For': '10.0.0.5',
                                   'User-Agent': 'Mozilla/5.0 (Windows NT 10.0; Win64; x64)'})

        self.assertEqual(res.status_code, 200)
        self.assertEqual(res.data['status'], 'success')

        visit = PageVisit.objects.filter(path='/articles/python-nasil-ogrenilir-5').first()
        self.assertIsNotNone(visit)
        self.assertEqual(visit.ip_address, '10.0.0.5')
        self.assertEqual(visit.device_type, 'desktop')
        self.assertIsNotNone(visit.browser)
        self.assertIsNotNone(visit.os)

    def test_track_page_visit_credits_the_author_of_the_article(self):
        user = get_user_model().objects.create_user('author@example.com', '123qwe')
        article = Article.objects.create(
            user=user, title='Nasil ogrenilir', title_h1='Nasil', is_active=True)

        url = reverse('user:admin:page-visits-track-page-visit')
        res = self.client.post(url, {
            'path': '/articles/python-nasil-ogrenilir-{}'.format(article.id),
        }, format='json', headers={'X-Forwarded-For': '10.0.0.6',
                                   'User-Agent': 'Mozilla/5.0 (Windows NT 10.0; Win64; x64)'})

        self.assertEqual(res.data['status'], 'success')
        visit = PageVisit.objects.filter(content_id=article.id).first()
        self.assertIsNotNone(visit)
        self.assertEqual(int(visit.content_id), article.id)
        self.assertEqual(visit.user_id, user.id)
        self.assertEqual(visit.user.id, user.id)

        article.refresh_from_db()
        self.assertEqual(article.read_count, 1)

    def test_track_page_visit_ignores_a_bot(self):
        url = reverse('user:admin:page-visits-track-page-visit')
        res = self.client.post(url, {
            'path': '/articles',
        }, format='json', headers={'X-Forwarded-For': '10.0.0.7',
                                   'User-Agent': 'Googlebot/2.1'})

        self.assertEqual(res.status_code, 200)
        self.assertEqual(res.data['status'], 'ignored')
        self.assertEqual(res.data['reason'], 'bot_detected')
        self.assertEqual(PageVisit.objects.count(), 0)

    def test_track_page_visit_ignores_the_loopback(self):
        url = reverse('user:admin:page-visits-track-page-visit')
        res = self.client.post(url, {'path': '/articles'}, format='json',
                               headers={'User-Agent': 'Mozilla/5.0'})

        self.assertEqual(res.status_code, 200)
        self.assertEqual(res.data['status'], 'success')
        self.assertEqual(PageVisit.objects.count(), 0)

    def test_visitor_statistics(self):
        url = reverse('user:admin:page-visits-visitor-statistics')
        res = self.client.get(url)

        self.assertEqual(res.status_code, 200)
        self.assertIn('period_info', res.data)
        self.assertIn('total_visits', res.data)
        self.assertIn('device_distribution', res.data)
        self.assertIn('browser_distribution', res.data)
        self.assertIn('os_distribution', res.data)
        self.assertIn('most_visited_pages', res.data)
        self.assertIn('traffic_by_hour', res.data)

    def test_referrer_analysis(self):
        url = reverse('user:admin:page-visits-referrer-analysis')
        res = self.client.get(url)

        self.assertEqual(res.status_code, 200)
        self.assertIn('period_info', res.data)
        self.assertIn('referrers', res.data)

    def test_the_page_visits_of_the_site_answer_the_staff_only(self):
        url = reverse('user:admin:page-visits-list')
        res = self.client.get(url)

        self.assertEqual(res.status_code, 403)

        self.client.force_authenticate(user=self.admin_user)
        res = self.client.get(url)
        self.assertEqual(res.status_code, 200)
