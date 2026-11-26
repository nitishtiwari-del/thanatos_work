"""The accounts."""

from conftest import make_user

from core.models import User, avatar_image_file_path, validate_user


def test_create_user_with_email_successful(session):
    user = make_user(session, 'Test@PYTHONTR.com', 'testpass123')

    assert user.email == 'Test@pythontr.com'
    assert user.check_password('testpass123')
    assert session.get(User, user.id) is user


def test_user_without_email_raises(session):
    try:
        make_user(session, '', 'testpass123')
    except ValueError as exc:
        assert str(exc) == 'Users must have an  address'
    else:
        raise AssertionError('an account without an address was recorded')


def test_validate_user_names_the_value_it_was_given():
    try:
        validate_user(email=None)
    except ValueError as exc:
        assert str(exc) == 'Users must have an None address'
    else:
        raise AssertionError('a missing address was accepted')


def test_username_is_taken_from_the_address(session):
    user = make_user(session, 'huseyin@pythontr.com')

    assert user.username == 'huseyin'
    assert user.slug == 'huseyin'


def test_slug_moves_forward_every_time_a_row_is_written(session):
    user = make_user(session, 'ali@pythontr.com', username='ali')

    assert user.slug == 'ali'
    assert user.save(session).slug == 'ali-1'
    assert user.save(session).slug == 'ali'
    assert user.save(session).slug == 'ali-1'


def test_slug_folds_the_dotless_i(session):
    user = make_user(session, 'ispartali@pythontr.com', username='ışık')

    assert user.slug == 'isik'


def test_create_superuser(session):
    user = User.create_superuser(session, 'root@pythontr.com', 'testpass123')

    assert user.is_superuser
    assert user.is_staff
    assert user.is_active


def test_avatar_path_splits_a_filename_in_two(session):
    user = make_user(session)

    assert avatar_image_file_path(user, 'me.jpg') == \
        f'static/avatar/{user.pk}/me.jpg'

    try:
        avatar_image_file_path(user, 'me.photo.jpg')
    except ValueError:
        pass
    else:
        raise AssertionError('a second dot was accepted')


def test_image_url_is_none_without_an_image(session):
    assert make_user(session).image_url is None
