"""The articles."""

from conftest import make_article, make_comment

from core.models import Article, Category, Comment, ContentType, \
    article_image_file_path


def test_the_title_h1_and_the_slug_are_derived(session):
    article = Article(title='Python ile veritabanı').save(session)

    assert article.title_h1 == 'Python ile veritabanı'
    assert article.slug == 'python-ile-veritabani'
    assert article.read_count == 0
    assert article.is_active is False
    assert article.description == ''


def test_the_slug_comes_from_the_title_h1(session):
    article = Article(title='Bir yazı', title_h1='Başka başlık').save(session)

    assert article.slug == 'baska-baslik'


def test_the_slug_moves_forward_every_time_a_row_is_written(session):
    article = make_article(session, 'Bir yazı')

    assert article.slug == 'bir-yazi'
    assert article.save(session).slug == 'bir-yazi-1'
    assert article.save(session).slug == 'bir-yazi'


def test_an_article_carries_its_categories_and_comments(session):
    article = make_article(session, 'Bir yazı')
    article.categories.append(session.get(Category, 5))
    session.commit()
    comment = make_comment(session, Article, article)
    make_comment(session, Comment, comment)

    assert [category.id for category in article.categories] == [5]
    assert [found.id for found in article.comments] == [comment.id]
    assert len(article.comments[0].comments) == 1


def test_the_article_content_type_is_the_tenth(session):
    assert ContentType.get_for_model(session, Article).id == 10
    assert ContentType.get_for_model(session, Comment).id == 11


def test_the_image_path_splits_a_filename_in_two(session):
    article = make_article(session, 'Bir yazı')

    assert article_image_file_path(article, 'resim.webp') == \
        f'static/article/{article.pk}/resim.webp'
    assert article_image_file_path(Article(), 'resim.webp') == \
        'static/article/temp/resim.webp'

    try:
        article_image_file_path(article, 'resim.ek.webp')
    except ValueError:
        pass
    else:
        raise AssertionError('a second dot was accepted')
