"""The page visits, their tracking and the analytics over them."""

from datetime import timedelta

from conftest import authorize, make_article, make_visit

from app.utils import now
from core.models import Article, PageVisit

VISITS_URL = '/api/user/admin/page-visits/'
TRACK_URL = f'{VISITS_URL}track_page_visit/'
STATISTICS_URL = f'{VISITS_URL}visitor_statistics/'
REFERRERS_URL = f'{VISITS_URL}referrer_analysis/'
PERFORMANCE_URL = f'{VISITS_URL}content_performance/'

BROWSER = ('Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) '
           'AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0 Safari/537.36')


def test_an_empty_collection_is_a_clean_page(client, session, staff_user):
    authorize(client, session, staff_user)

    res = client.get(VISITS_URL)

    assert res.status_code == 200
    assert res.json() == {
        'count': 0, 'first_page': None, 'last_page': None, 'next': None,
        'previous': None, 'last_page_number': 1, 'current_page': 1,
        'results': [],
    }


def test_a_populated_collection_raises(client, session, staff_user):
    make_visit(session)
    authorize(client, session, staff_user)

    assert client.get(VISITS_URL).status_code == 500


def test_the_metadata_of_the_collection_raises(client, session, staff_user):
    authorize(client, session, staff_user)

    assert client.options(VISITS_URL).status_code == 500


def test_a_visit_that_is_not_there_is_not_found(client, session, staff_user):
    authorize(client, session, staff_user)

    res = client.get(f'{VISITS_URL}4242/')

    assert res.status_code == 404
    assert res.json() == {
        'detail': 'No PageVisit matches the given query.',
    }


def test_a_visit_is_deleted(client, session, staff_user):
    visit = make_visit(session)
    authorize(client, session, staff_user)

    res = client.delete(f'{VISITS_URL}{visit.id}/')

    assert res.status_code == 204
    assert session.query(PageVisit).count() == 0


def test_tracking_a_loopback_address_raises(client):
    res = client.post(TRACK_URL, json={'path': '/python-1'},
                      headers={'X-Forwarded-For': '127.0.0.1'})

    assert res.status_code == 500


def test_a_robot_is_ignored(client, session):
    res = client.post(TRACK_URL, json={'path': '/python-1'}, headers={
        'X-Forwarded-For': '203.0.113.5',
        'User-Agent': 'Googlebot/2.1',
    })

    assert res.status_code == 200
    assert res.json() == {'status': 'ignored', 'reason': 'bot_detected'}
    assert session.query(PageVisit).count() == 0


def test_a_visit_is_recorded_for_the_owner_of_the_article(client, session,
                                                          user):
    article = make_article(session, 'Bir yazı', is_active=True,
                           user_id=user.id)

    res = client.post(TRACK_URL, json={
        'path': f'/python-{article.id}',
        'referrer': 'https://pythontr.com/',
    }, headers={
        'X-Forwarded-For': '203.0.113.5, 10.0.0.1',
        'User-Agent': BROWSER,
        'Accept-Language': 'tr-TR,tr;q=0.9,en;q=0.8',
    })

    assert res.status_code == 200
    assert res.json() == {'status': 'success'}

    visit = session.query(PageVisit).one()
    assert visit.path == f'/python-{article.id}'
    assert visit.content_id == article.id
    assert visit.ip_address == '203.0.113.5'
    assert visit.referrer == 'https://pythontr.com/'
    assert visit.method == 'POST'
    assert visit.device_type == 'desktop'
    assert visit.browser == 'Chrome'
    assert visit.os == 'Mac OS X'
    assert visit.language == 'tr-TR,tr;q'
    assert visit.user_id == user.id

    session.expire_all()
    assert session.get(Article, article.id).read_count == 1


def test_anonymous_analytics_see_every_row(client, session, user):
    make_visit(session, device_type='desktop', browser='Chrome', os='Linux')
    make_visit(session, device_type='mobile', browser='Chrome', os='iOS',
               user_id=user.id)

    document = client.get(STATISTICS_URL).json()

    assert list(document) == [
        'period_info', 'total_visits', 'device_distribution',
        'browser_distribution', 'os_distribution', 'most_visited_pages',
        'traffic_by_hour',
    ]
    assert document['period_info'] == {'period': 'all', 'start_date': None,
                                       'end_date': None}
    assert document['total_visits'] == 2
    assert document['most_visited_pages'] == [
        {'path': '/python-1', 'visit_count': 2},
    ]
    assert document['traffic_by_hour'][0]['count'] == 2
    assert {row['count'] for row in document['device_distribution']} == {1}


def test_an_identified_caller_sees_only_their_own_rows(client, session,
                                                       user):
    make_visit(session)
    make_visit(session, user_id=user.id)
    authorize(client, session, user)

    document = client.get(STATISTICS_URL).json()

    assert document['total_visits'] == 1


def test_a_window_leaves_an_older_visit_outside(client, session):
    make_visit(session, timestamp=now() - timedelta(days=10))
    make_visit(session)
    start = (now() - timedelta(days=1)).isoformat()
    end = (now() + timedelta(days=1)).isoformat()

    document = client.get(STATISTICS_URL, params={'start_date': start,
                                                  'end_date': end}).json()

    assert document['total_visits'] == 1
    assert document['period_info']['start_date'] == start


def test_the_referrer_analysis_leaves_out_what_has_none(client, session):
    make_visit(session, referrer='https://pythontr.com/')
    make_visit(session, referrer='https://pythontr.com/')
    make_visit(session, referrer='')
    make_visit(session)

    document = client.get(REFERRERS_URL).json()

    assert list(document) == ['period_info', 'referrers']
    assert document['referrers'] == [
        {'referrer': 'https://pythontr.com/', 'visit_count': 2,
         'unique_visitors': 1},
    ]


def test_the_content_performance_raises(client, session):
    assert client.get(PERFORMANCE_URL).status_code == 500

    make_visit(session, content_id=1)

    assert client.get(PERFORMANCE_URL).status_code == 500
