"""The categories."""

from core.models import Category


def test_the_seeded_numbering_is_frozen(session):
    assert session.get(Category, 5).name == 'Python'
    assert session.get(Category, 4).short_name == 'teknoloji'
    assert session.get(Category, 8).slug == 'c-sharp'
    assert session.get(Category, 16).short_name == 'macos'
    assert session.query(Category).count() == 17


def test_every_seeded_category_sorts_as_nothing(session):
    assert [row.sort for row in session.query(Category)] == [None] * 17


def test_the_full_name_joins_the_chain(session):
    assert session.get(Category, 5).full_category_name == \
        'Programlama / Python'
    assert session.get(Category, 1).full_category_name == 'Programlama'


def test_the_title_h1_falls_back_to_the_title(session):
    category = Category(name='Rust', title='Rust Dili',
                        short_name='Rust').save(session)

    assert category.title_h1 == 'Rust Dili'
    assert category.slug == 'rust'


def test_the_slug_moves_forward_every_time_a_row_is_written(session):
    python = session.get(Category, 5)

    assert python.save(session).slug == 'python-1'
    assert python.save(session).slug == 'python'


def test_a_category_names_its_children(session):
    assert [child.id for child in session.get(Category, 2).category_set] == \
        [11, 12, 13, 14]
    assert session.get(Category, 11).category_set == []
