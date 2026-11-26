"""The comments."""

from conftest import make_article, make_comment

from core.models import Article, Comment


def test_a_comment_points_at_what_it_was_written_under(session):
    article = make_article(session, 'Bir yazı')
    comment = make_comment(session, Article, article, content='Merhaba')

    assert comment.content_type_id == 10
    assert comment.object_id == article.id
    assert comment.user is None
    assert str(comment) == 'Merhaba'


def test_a_reply_points_at_the_comment_it_answers(session):
    article = make_article(session, 'Bir yazı')
    comment = make_comment(session, Article, article)
    reply = make_comment(session, Comment, comment)

    assert reply.content_type_id == 11
    assert [found.id for found in comment.comments] == [reply.id]
    assert reply.comments == []
