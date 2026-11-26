"""Initial revision, the users of the site.

Revision ID: 0001_initial
Revises:
Create Date: 2019-12-23 00:10

"""
from alembic import op
import sqlalchemy as sa

#: Django stores a big auto number as ``integer`` on the databases that key
#: their rows with one, and as ``bigint`` everywhere else.
BIGINT = sa.BigInteger().with_variant(sa.Integer, 'sqlite')

# revision identifiers, used by Alembic.
revision = '0001_initial'
down_revision = None
branch_labels = None
depends_on = None

#: The content types the deployed database numbers.
CONTENT_TYPES = [
    ('admin', 'logentry'),
    ('auth', 'permission'),
    ('auth', 'group'),
    ('contenttypes', 'contenttype'),
    ('sessions', 'session'),
    ('authtoken', 'token'),
    ('authtoken', 'tokenproxy'),
    ('core', 'user'),
]


def upgrade():
    op.create_table(
        'django_content_type',
        sa.Column('id', sa.Integer, primary_key=True, autoincrement=True),
        sa.Column('app_label', sa.String(100), nullable=False),
        sa.Column('model', sa.String(100), nullable=False),
        sa.PrimaryKeyConstraint('id'),
        sa.UniqueConstraint('app_label', 'model',
                            name='django_content_app_label_model_key'),
    )

    op.create_table(
        'core_user',
        sa.Column('id', BIGINT, primary_key=True, autoincrement=True),
        sa.Column('password', sa.String(128), nullable=False),
        sa.Column('last_login', sa.DateTime, nullable=True),
        sa.Column('is_superuser', sa.Boolean, nullable=False,
                  server_default='0'),
        sa.Column('email', sa.String(255), nullable=False),
        sa.Column('username', sa.String(255), nullable=False),
        sa.Column('name', sa.String(255), nullable=True),
        sa.Column('surname', sa.String(255), nullable=True),
        sa.Column('image', sa.String(255), nullable=True),
        sa.Column('about_me', sa.Text, nullable=True),
        sa.Column('linkedin', sa.String(255), nullable=True),
        sa.Column('is_notification_email', sa.Boolean, nullable=False,
                  server_default='1'),
        sa.Column('is_active', sa.Boolean, nullable=False, server_default='0'),
        sa.Column('is_staff', sa.Boolean, nullable=False, server_default='0'),
        sa.Column('is_ban', sa.Boolean, nullable=False, server_default='0'),
        sa.Column('is_delete', sa.Boolean, nullable=False, server_default='0'),
        sa.Column('slug', sa.String(150), nullable=False),
        sa.Column('created_at', sa.DateTime, nullable=False),
        sa.Column('updated_at', sa.DateTime, nullable=False),
        sa.PrimaryKeyConstraint('id'),
        sa.UniqueConstraint('email', name='core_user_email_key'),
        sa.UniqueConstraint('username', name='core_user_username_key'),
        sa.UniqueConstraint('slug', name='core_user_slug_key'),
    )

    op.create_table(
        'authtoken_token',
        sa.Column('key', sa.String(40), primary_key=True),
        sa.Column('created', sa.DateTime, nullable=True),
        sa.Column('user_id', BIGINT, nullable=False),
        sa.ForeignKeyConstraint(['user_id'], ['core_user.id']),
        sa.PrimaryKeyConstraint('key'),
        sa.UniqueConstraint('user_id', name='authtoken_token_user_id_key'),
    )

    op.bulk_insert(
        sa.table('django_content_type',
                 sa.column('id', sa.Integer),
                 sa.column('app_label', sa.String),
                 sa.column('model', sa.String)),
        [{'id': index + 1, 'app_label': app_label, 'model': model}
         for index, (app_label, model) in enumerate(CONTENT_TYPES)])


def downgrade():
    op.drop_table('authtoken_token')
    op.drop_table('core_user')
    op.drop_table('django_content_type')
