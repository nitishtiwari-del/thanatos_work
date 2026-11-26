"""The users of the site."""
from datetime import datetime, timezone

from app.extensions import db
from core.hashers import check_password as _check_password
from core.hashers import make_password
from core.models.base import Model
from core.models.types import BIGINT
from core.queryset import Manager
from core.storage import avatar_image_file_path as _avatar_image_file_path
from core.text import slugify


def avatar_image_file_path(instance, filename):
    """Return the name the avatar of a user is stored under."""
    return _avatar_image_file_path(instance, filename)


def validate_user(**kwargs):
    """Refuse a user without an email address."""
    for _key, value in kwargs.items():
        if not value:
            raise ValueError('Users must have an {} address'.format(value))


def utcnow():
    """The current moment, UTC, as the naive value the site stores."""
    return datetime.now(timezone.utc).replace(tzinfo=None)


class UserManager(Manager):
    """The manager the users of the site are read and written through."""

    def create_user(self, email, password=None, **extra_fields):
        """Create a user, hashing its password."""
        validate_user(email=email)
        user = self.model(email=self.normalize_email(email), **extra_fields)
        user.set_password(password)
        user.save()
        return user

    def create_superuser(self, email, password):
        """Create a staff user."""
        user = self.create_user(email, password)

        user.is_active = True
        user.is_staff = True
        user.is_superuser = True
        user.save()

        return user

    def normalize_email(self, email):
        """Lower case the domain part of an email address."""
        email = str(email or '')
        if '@' not in email:
            return email
        name, _, domain = email.partition('@')
        return '{}@{}'.format(name, domain.lower())

    def get_by_natural_key(self, username):
        """Return the user a login names."""
        return self.get(**{self.model.USERNAME_FIELD: username})

    def _create_user(self, email, password=None, **extra_fields):
        return self.create_user(email, password, **extra_fields)


class User(Model):
    """A user of the site."""

    __tablename__ = 'core_user'

    USERNAME_FIELD = 'email'
    REQUIRED_FIELDS = []

    id = db.Column(BIGINT, primary_key=True, autoincrement=True)
    password = db.Column(db.String(128), nullable=False)
    last_login = db.Column(db.DateTime, nullable=True)
    email = db.Column(db.String(255), unique=True, nullable=False)
    username = db.Column(db.String(255), unique=True, nullable=False)
    name = db.Column(db.String(255), nullable=True)
    surname = db.Column(db.String(255), nullable=True)
    image = db.Column(db.String(255), nullable=True)
    about_me = db.Column(db.Text, nullable=True)
    linkedin = db.Column(db.String(255), nullable=True)
    github = db.Column(db.String(255), nullable=True)
    is_notification_email = db.Column(db.Boolean, nullable=False, default=True)
    is_active = db.Column(db.Boolean, nullable=False, default=False)
    is_staff = db.Column(db.Boolean, nullable=False, default=False)
    is_superuser = db.Column(db.Boolean, nullable=False, default=False)
    is_ban = db.Column(db.Boolean, nullable=False, default=False)
    is_delete = db.Column(db.Boolean, nullable=False, default=False)
    slug = db.Column(db.String(150), unique=True, nullable=False)
    created_at = db.Column(db.DateTime, nullable=False, default=utcnow)
    updated_at = db.Column(db.DateTime, nullable=False, default=utcnow)

    objects = UserManager()

    def get_slug(self):
        """Return the slug of the user, unique among the users."""
        slug = slugify(self.username.replace('ı', 'i'))
        unique = slug
        number = 1

        while type(self).objects.filter(slug=unique).exists():
            unique = '{}-{}'.format(slug, number)
            number += 1

        return unique

    def save(self, commit=True):
        if not self.username:
            self.username = self.email.split('@')[0]
        self.updated_at = utcnow()
        self.slug = self.get_slug()
        return super().save(commit=commit)

    def set_password(self, raw_password):
        """Hash and store the password of the user."""
        self.password = make_password(raw_password)
        return True

    def check_password(self, raw_password):
        """Return whether ``raw_password`` is the password of the user."""
        return _check_password(raw_password, self.password)

    @property
    def is_authenticated(self):
        """Return whether the user has authenticated itself."""
        return True

    @property
    def is_anonymous(self):
        """Return whether nobody authenticated the user."""
        return False

    @property
    def image_url(self):
        """Return the url of the avatar of the user."""
        if not self.image:
            return None
        return self.image

    def get_username(self):
        """Return the name the user logs in with."""
        return getattr(self, self.USERNAME_FIELD)

    def natural_key(self):
        """Return the key of the user."""
        return (self.get_username(),)

    def __str__(self):
        return self.email or super().__str__()
