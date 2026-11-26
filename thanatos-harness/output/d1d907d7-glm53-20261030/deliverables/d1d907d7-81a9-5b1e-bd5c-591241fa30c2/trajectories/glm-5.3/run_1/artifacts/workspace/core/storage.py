"""The files the API stores, the images of the articles and the avatars."""
import io
import os
import shutil

from core.hashers import get_random_string


def media_root(name=None):
    """Return the directory the files are stored in, with ``name`` under it."""
    from app.settings import BASE_DIR

    if name is None:
        return BASE_DIR
    return os.path.join(BASE_DIR, name)


def _path(name):
    return media_root(name) if not os.path.isabs(name) else name


def exists(name):
    """Return whether ``name`` is stored."""
    if not name:
        return False
    return os.path.exists(_path(name))


def get_available_name(name):
    """Return a name that is not stored yet.

    A name already taken gets an underscore and seven random alphanumerics
    added in front of its extension, until the name is free.
    """
    if not exists(name):
        return name

    root, extension = os.path.splitext(name)
    while True:
        candidate = '{}_{}{}'.format(
            root, get_random_string(7, 'abcdefghijklmnopqrstuvwxyz0123456789'),
            extension)
        if not exists(candidate):
            return candidate


def save(name, content):
    """Store ``content`` under ``name``, returning the name it was stored as."""
    if content is None:
        return None

    path = _path(name)
    directory = os.path.dirname(path)
    if directory:
        os.makedirs(directory, exist_ok=True)

    if hasattr(content, 'read'):
        with open(path, 'wb') as stored:
            while True:
                chunk = content.read(1024 * 1024)
                if not chunk:
                    break
                stored.write(chunk if isinstance(chunk, bytes)
                             else str(chunk).encode('utf-8'))
    elif isinstance(content, bytes):
        with open(path, 'wb') as stored:
            stored.write(content)
    else:
        with open(path, 'wb') as stored:
            stored.write(str(content).encode('utf-8'))

    return name


def delete(name):
    """Remove ``name``, an empty or missing name changes nothing."""
    if not name:
        return False

    path = _path(name)
    if not os.path.exists(path):
        return False

    if os.path.isdir(path):
        shutil.rmtree(path, ignore_errors=True)
        return True

    os.remove(path)
    return True


def move(old_name, new_name):
    """Move ``old_name`` to ``new_name``, returning the name it is stored as."""
    if not old_name or not new_name:
        return old_name

    source = _path(old_name)
    target = _path(new_name)

    if not os.path.exists(source):
        return old_name
    if os.path.abspath(source) == os.path.abspath(target):
        return new_name

    directory = os.path.dirname(target)
    if directory:
        os.makedirs(directory, exist_ok=True)

    shutil.move(source, target)
    return new_name


class ContentFile(io.BytesIO):
    """A file in memory, holding the content it was built with."""

    def __init__(self, content, name=None):
        if isinstance(content, str):
            content = content.encode('utf-8')
        super().__init__(content)
        self.name = name
        self.size = len(content)

    def __str__(self):
        return self.name or ''


def persist(instance, value, upload_to):
    """Store the uploaded file of ``instance``, returning the name it got.

    ``None`` and the plain names of already stored files are returned as they
    are, since the column of the model already holds them.
    """
    if value is None:
        return None

    if isinstance(value, str):
        return value

    if isinstance(value, ContentFile) and not value.name:
        return None

    name = getattr(value, 'filename', None) or getattr(value, 'name', None)
    if not name or not hasattr(value, 'read'):
        return None

    target = upload_to(instance, name)
    return save(target, value)


def avatar_image_file_path(instance, filename):
    """Return the name an avatar is stored under."""
    return image_file_path(instance, filename, 'static/avatar/')


def article_image_file_path(instance, filename):
    """Return the name the image of an article is stored under."""
    return image_file_path(instance, filename, 'static/article/')


def image_file_path(instance, filename, root):
    """Return the name an uploaded image is stored under."""
    from core.text import slugify

    filename = str(filename)
    name, separator, extension = filename.rpartition('.')
    if not separator:
        name, extension = filename, ''
    allowed = 'abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789-._'
    sanitized = ''.join(character for character in name if character in allowed).strip()
    folder = instance.pk if instance.pk else 'temp'
    return '{}/{}/{}.{}'.format(root.rstrip('/'), folder, slugify(sanitized), extension)
