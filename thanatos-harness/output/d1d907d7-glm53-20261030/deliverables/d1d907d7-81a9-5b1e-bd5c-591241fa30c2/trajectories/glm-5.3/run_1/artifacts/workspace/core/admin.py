"""The admin pages the staff of the site answers on."""
from flask_admin import Admin
from flask_admin.contrib.sqla import ModelView
from flask_login import current_user

from app.extensions import db


class SecureModelView(ModelView):
    """A page of the admin only the staff of the site may use."""

    def is_accessible(self):
        """Answer the staff of the site only."""
        user = current_user if current_user.is_authenticated else None
        return bool(user and user.is_staff)


class UserModelView(SecureModelView):
    """The page of the users of the site."""

    column_list = ('email', 'name', 'surname', 'created_at', 'updated_at')
    form_columns = ('email', 'name', 'surname', 'about_me', 'is_staff',
                    'is_active', 'is_ban')
    column_searchable_list = ('email',)


def register(app):
    """Add the admin pages of the models of the site to an application."""
    from core.models import (Article, Category, Comment, Message, PageVisit,
                              User)

    admin = Admin(app, name='Pythontr', url='/admin', template_mode='bootstrap3')

    admin.add_view(UserModelView(
        User, db.session, name='Users', endpoint='core_user', url='core/user'))
    admin.add_view(SecureModelView(
        Category, db.session, name='Categories', endpoint='core_category',
        url='core/category'))
    admin.add_view(SecureModelView(
        Article, db.session, name='Articles', endpoint='core_article',
        url='core/article'))
    admin.add_view(SecureModelView(
        Comment, db.session, name='Comments', endpoint='core_comment',
        url='core/comment'))
    admin.add_view(SecureModelView(
        Message, db.session, name='Messages', endpoint='core_message',
        url='core/message'))
    admin.add_view(SecureModelView(
        PageVisit, db.session, name='Page visits', endpoint='core_pagevisit',
        url='core/pagevisit'))

    return admin
