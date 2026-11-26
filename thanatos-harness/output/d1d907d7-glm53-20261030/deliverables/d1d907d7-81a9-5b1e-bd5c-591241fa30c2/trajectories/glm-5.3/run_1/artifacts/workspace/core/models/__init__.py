"""The models of the site."""

#: Every model of the project, keyed by the name it is addressed by.
registry = []

from core.models.model_user import User  # noqa: E402,F401
from core.models.model_category import Category  # noqa: E402,F401
from core.models.model_comment import Comment  # noqa: E402,F401
from core.models.model_article import Article  # noqa: E402,F401
from core.models.model_message import Message  # noqa: E402,F401
from core.models.model_slider import Slider  # noqa: E402,F401
from core.models.model_page_visit import PageVisit  # noqa: E402,F401
from core.models.model_activation import ActivationCode  # noqa: E402,F401
from core.models.model_content_type import ContentType  # noqa: E402,F401
from core.models.model_token import Token  # noqa: E402,F401
from core.models.base import Model  # noqa: E402,F401

registry = [User, Category, Comment, Article, Message, Slider, PageVisit,
            ActivationCode, ContentType, Token]


def get_user_model():
    """Return the model the users of the site are stored in."""
    return User


def get_model(name):
    """Return the model a name addresses, ``None`` when there is none."""
    lowered = str(name).lower()
    for model in registry:
        if model.__name__.lower() == lowered:
            return model
    return None
