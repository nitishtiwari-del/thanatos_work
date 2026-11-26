"""The consolidated schema, with the content types and the categories seeded.

Revision ID: 0001
Revises:
Create Date: 2026-11-13

The content type numbering is frozen: a comment's content_type_id points at
these numbers. The seventeen categories are the site's own, their sort column
left empty the way the raw SQL that inserted them left it.
"""

from datetime import datetime, timezone

from alembic import op
import sqlalchemy as sa


revision = '0001'
down_revision = None
branch_labels = None
depends_on = None


CONTENT_TYPES = [
    ('admin', 'logentry'),
    ('auth', 'permission'),
    ('auth', 'group'),
    ('contenttypes', 'contenttype'),
    ('sessions', 'session'),
    ('authtoken', 'token'),
    ('authtoken', 'tokenproxy'),
    ('core', 'user'),
    ('core', 'category'),
    ('core', 'article'),
    ('core', 'comment'),
    ('core', 'message'),
    ('core', 'slider'),
    ('core', 'pagevisit'),
    ('core', 'activationcode'),
]

CATEGORIES = [
    # (name, title, title_h1, short_name, slug, parent_id)
    ('Programlama', 'Programlama Dilleri', 'Programlama Dilleri Hakkında',
     'Programlama', 'programlama', None),
    ('Veritabanı', 'Veritabanları', 'Veritabanları Hakkında', 'Veritabanı',
     'veritabani', None),
    ('Sistemler / Dağıtımlar', 'Sistemler ve Dağıtımlar',
     'İşletim sistemleri ve dağıtımlar hakkında', 'Sistemler',
     'sistemler-dagitimlar', None),
    ('Haberler', 'Teknoloji Haberleri', 'Teknoloji haberleri hakkında',
     'teknoloji', 'teknoloji-haberleri', None),
    ('Python', 'Python Programlama Dili', 'Python Programlama Dili Hakkında',
     'Python', 'python', 1),
    ('Php', 'Php Programlama Dili', 'Php Programlama Dili Hakkında', 'Php',
     'php', 1),
    ('Go', 'Go Programlama Dili', 'Go Programlama Dili Hakkında', 'Go', 'go',
     1),
    ('C#', 'C# Programlama Dili', 'C# Programlama Dili Hakkında', 'C#',
     'c-sharp', 1),
    ('Java Script', 'Java Script Programlama Dili',
     'Java Script Programlama Frameworkleri', 'Java Script', 'javascript', 1),
    ('Mobil Programlama', 'Mobil Programlama Dilleri', 'Mobil Programlama',
     'Mobil Programlama', 'mobil', 1),
    ('MySql / MariaDb', 'MySql ve MariaDb veritabanları',
     'MySql ve MariaDb Veritabanları Hakkında', 'MySql / MariaDb',
     'mysql-mariadb', 2),
    ('MsSql', 'MsSql Veritabanı', 'MsSql Veritabanı Hakkında', 'MsSql',
     'mssql', 2),
    ('PostgreSql', 'PostgreSql Veritabanı', 'PostgreSql Veritabanı Hakkında',
     'PostgreSql', 'postgresql', 2),
    ('Oracle', 'Oracle Veritabanı', 'Oracle Veritabanı Hakkında', 'Oracle',
     'oracle', 2),
    ('Linux', 'Linux İşletim Sistemleri', 'Debian \\ Ubuntu \\ Pardus vb',
     'Linux', 'linux', 3),
    ('OS', 'MacOs ve Ios', 'MacOs ve Ios İşletim Sistemleri', 'macos',
     'macos-ios', 3),
    ('Windows X', 'Windows İşletim Sistemleri', 'Windows İşletim Sistemi',
     'Windows', 'windows', 3),
]

PRIMARY_KEY = sa.BigInteger().with_variant(sa.Integer(), 'sqlite')
REFERENCE_KEY = sa.BigInteger().with_variant(sa.Integer(), 'sqlite')
TIMESTAMP = sa.DateTime(timezone=True)


def upgrade() -> None:
    """Build the whole schema, then seed the registry and the categories."""
    op.create_table(
        'core_user',
        sa.Column('id', PRIMARY_KEY, primary_key=True),
        sa.Column('password', sa.String(128), nullable=False),
        sa.Column('last_login', TIMESTAMP, nullable=True),
        sa.Column('is_superuser', sa.Boolean(), nullable=False),
        sa.Column('email', sa.String(255), nullable=False),
        sa.Column('username', sa.String(255), nullable=False),
        sa.Column('name', sa.String(255), nullable=False),
        sa.Column('surname', sa.String(255), nullable=False),
        sa.Column('image', sa.String(100), nullable=True),
        sa.Column('about_me', sa.Text(), nullable=False),
        sa.Column('linkedin', sa.String(255), nullable=False),
        sa.Column('github', sa.String(255), nullable=False),
        sa.Column('is_notification_email', sa.Boolean(), nullable=False),
        sa.Column('is_active', sa.Boolean(), nullable=False),
        sa.Column('is_staff', sa.Boolean(), nullable=False),
        sa.Column('is_ban', sa.Boolean(), nullable=False),
        sa.Column('is_delete', sa.Boolean(), nullable=False),
        sa.Column('slug', sa.String(150), nullable=False),
        sa.Column('created_at', TIMESTAMP, nullable=False),
        sa.Column('updated_at', TIMESTAMP, nullable=False),
        sa.UniqueConstraint('email', name='core_user_email_key'),
        sa.UniqueConstraint('username', name='core_user_username_key'),
        sa.UniqueConstraint('slug', name='core_user_slug_key'),
    )

    op.create_table(
        'django_content_type',
        sa.Column('id', PRIMARY_KEY, primary_key=True),
        sa.Column('app_label', sa.String(100), nullable=False),
        sa.Column('model', sa.String(100), nullable=False),
        sa.UniqueConstraint('app_label', 'model',
                            name='django_content_type_app_label_model_key'),
    )

    op.create_table(
        'authtoken_token',
        sa.Column('key', sa.String(40), primary_key=True),
        sa.Column('created', TIMESTAMP, nullable=False),
        sa.Column('user_id', REFERENCE_KEY, nullable=False),
        sa.ForeignKeyConstraint(['user_id'], ['core_user.id'],
                                name='authtoken_token_user_id_fkey'),
        sa.UniqueConstraint('user_id', name='authtoken_token_user_id_key'),
    )

    op.create_table(
        'core_category',
        sa.Column('id', PRIMARY_KEY, primary_key=True),
        sa.Column('created_at', TIMESTAMP, nullable=False),
        sa.Column('updated_at', TIMESTAMP, nullable=False),
        sa.Column('name', sa.String(255), nullable=False),
        sa.Column('title', sa.String(255), nullable=False),
        sa.Column('title_h1', sa.String(255), nullable=False),
        sa.Column('description', sa.Text(), nullable=True),
        sa.Column('content', sa.Text(), nullable=True),
        sa.Column('short_name', sa.String(100), nullable=False),
        sa.Column('slug', sa.String(150), nullable=False),
        sa.Column('sort', sa.SmallInteger(), nullable=True),
        sa.Column('user_id', REFERENCE_KEY, nullable=True),
        sa.Column('parent_category_id', REFERENCE_KEY, nullable=True),
        sa.ForeignKeyConstraint(['user_id'], ['core_user.id'],
                                name='core_category_user_id_fkey'),
        sa.ForeignKeyConstraint(['parent_category_id'], ['core_category.id'],
                                name='core_category_parent_category_id_fkey'),
        sa.UniqueConstraint('name', name='core_category_name_key'),
        sa.UniqueConstraint('title', name='core_category_title_key'),
        sa.UniqueConstraint('slug', name='core_category_slug_key'),
        sa.UniqueConstraint('short_name',
                            name='core_category_short_name_key'),
    )

    op.create_table(
        'core_article',
        sa.Column('id', PRIMARY_KEY, primary_key=True),
        sa.Column('created_at', TIMESTAMP, nullable=False),
        sa.Column('updated_at', TIMESTAMP, nullable=False),
        sa.Column('title', sa.String(255), nullable=False),
        sa.Column('title_h1', sa.String(255), nullable=False),
        sa.Column('description', sa.Text(), nullable=False),
        sa.Column('content', sa.Text(), nullable=False),
        sa.Column('image', sa.String(100), nullable=True),
        sa.Column('read_count', sa.Integer(), nullable=False),
        sa.Column('slug', sa.String(150), nullable=False),
        sa.Column('user_id', REFERENCE_KEY, nullable=True),
        sa.Column('is_active', sa.Boolean(), nullable=False),
        sa.Column('is_approval', sa.Boolean(), nullable=False),
        sa.Column('approval_user_id', REFERENCE_KEY, nullable=True),
        sa.Column('is_delete', sa.Boolean(), nullable=False),
        sa.ForeignKeyConstraint(['user_id'], ['core_user.id'],
                                name='core_article_user_id_fkey'),
        sa.ForeignKeyConstraint(['approval_user_id'], ['core_user.id'],
                                name='core_article_approval_user_id_fkey'),
        sa.UniqueConstraint('title', name='core_article_title_key'),
        sa.UniqueConstraint('slug', name='core_article_slug_key'),
    )

    op.create_table(
        'core_article_categories',
        sa.Column('id', PRIMARY_KEY, primary_key=True),
        sa.Column('article_id', REFERENCE_KEY, nullable=False),
        sa.Column('category_id', REFERENCE_KEY, nullable=False),
        sa.ForeignKeyConstraint(['article_id'], ['core_article.id'],
                                name='core_article_categories_article_id_fkey'),
        sa.ForeignKeyConstraint(['category_id'], ['core_category.id'],
                                name='core_article_categories_category_id_fkey'),
        sa.UniqueConstraint('article_id', 'category_id',
                            name='core_article_categories_article_category_key'),
    )

    op.create_table(
        'core_comment',
        sa.Column('id', PRIMARY_KEY, primary_key=True),
        sa.Column('object_id', sa.Integer(), nullable=False),
        sa.Column('created_at', TIMESTAMP, nullable=False),
        sa.Column('content', sa.Text(), nullable=False),
        sa.Column('email', sa.String(100), nullable=False),
        sa.Column('name', sa.String(50), nullable=False),
        sa.Column('ip', sa.String(100), nullable=False),
        sa.Column('is_active', sa.Boolean(), nullable=False),
        sa.Column('is_delete', sa.Boolean(), nullable=False),
        sa.Column('content_type_id', REFERENCE_KEY, nullable=False),
        sa.Column('user_id', REFERENCE_KEY, nullable=True),
        sa.ForeignKeyConstraint(['content_type_id'],
                                ['django_content_type.id'],
                                name='core_comment_content_type_id_fkey'),
        sa.ForeignKeyConstraint(['user_id'], ['core_user.id'],
                                name='core_comment_user_id_fkey'),
    )

    op.create_table(
        'core_message',
        sa.Column('id', PRIMARY_KEY, primary_key=True),
        sa.Column('created_at', TIMESTAMP, nullable=False),
        sa.Column('subject', sa.String(255), nullable=False),
        sa.Column('content', sa.Text(), nullable=False),
        sa.Column('ip', sa.String(100), nullable=False),
        sa.Column('is_read', sa.Boolean(), nullable=False),
        sa.Column('is_delete', sa.Boolean(), nullable=False),
        sa.Column('is_sender_delete', sa.Boolean(), nullable=False),
        sa.Column('sender_id', REFERENCE_KEY, nullable=True),
        sa.Column('user_id', REFERENCE_KEY, nullable=True),
        sa.ForeignKeyConstraint(['sender_id'], ['core_user.id'],
                                name='core_message_sender_id_fkey'),
        sa.ForeignKeyConstraint(['user_id'], ['core_user.id'],
                                name='core_message_user_id_fkey'),
    )

    op.create_table(
        'core_slider',
        sa.Column('id', PRIMARY_KEY, primary_key=True),
        sa.Column('created_at', TIMESTAMP, nullable=False),
        sa.Column('updated_at', TIMESTAMP, nullable=False),
        sa.Column('title', sa.String(255), nullable=False),
        sa.Column('description', sa.Text(), nullable=True),
        sa.Column('link', sa.String(255), nullable=True),
        sa.Column('image', sa.String(100), nullable=True),
        sa.Column('is_active', sa.Boolean(), nullable=False),
        sa.Column('is_approval', sa.Boolean(), nullable=False),
        sa.Column('is_delete', sa.Boolean(), nullable=False),
        sa.Column('approval_user_id', REFERENCE_KEY, nullable=True),
        sa.Column('user_id', REFERENCE_KEY, nullable=True),
        sa.ForeignKeyConstraint(['approval_user_id'], ['core_user.id'],
                                name='core_slider_approval_user_id_fkey'),
        sa.ForeignKeyConstraint(['user_id'], ['core_user.id'],
                                name='core_slider_user_id_fkey'),
        sa.UniqueConstraint('title', name='core_slider_title_key'),
    )

    op.create_table(
        'core_pagevisit',
        sa.Column('id', PRIMARY_KEY, primary_key=True),
        sa.Column('path', sa.String(255), nullable=False),
        sa.Column('content_id', sa.Integer(), nullable=True),
        sa.Column('timestamp', TIMESTAMP, nullable=False),
        sa.Column('ip_address', sa.CHAR(39), nullable=True),
        sa.Column('user_agent', sa.Text(), nullable=True),
        sa.Column('referrer', sa.String(500), nullable=True),
        sa.Column('method', sa.String(10), nullable=False),
        sa.Column('device_type', sa.String(50), nullable=False),
        sa.Column('language', sa.String(10), nullable=True),
        sa.Column('browser', sa.String(50), nullable=True),
        sa.Column('os', sa.String(50), nullable=True),
        sa.Column('device_brand', sa.String(50), nullable=True),
        sa.Column('device_model', sa.String(50), nullable=True),
        sa.Column('ga_client_id', sa.String(100), nullable=True),
        sa.Column('ga_session_id', sa.String(100), nullable=True),
        sa.Column('gads_id', sa.String(100), nullable=True),
        sa.Column('gpi_uid', sa.String(100), nullable=True),
        sa.Column('user_id', REFERENCE_KEY, nullable=True),
        sa.ForeignKeyConstraint(['user_id'], ['core_user.id'],
                                name='core_pagevisit_user_id_fkey'),
    )

    op.create_table(
        'core_activationcode',
        sa.Column('id', PRIMARY_KEY, primary_key=True),
        sa.Column('code', sa.Uuid(), nullable=False),
        sa.Column('created_at', TIMESTAMP, nullable=False),
        sa.Column('expires_at', TIMESTAMP, nullable=False),
        sa.Column('is_used', sa.Boolean(), nullable=False),
        sa.Column('user_id', REFERENCE_KEY, nullable=False),
        sa.ForeignKeyConstraint(['user_id'], ['core_user.id'],
                                name='core_activationcode_user_id_fkey'),
    )

    seed()


def seed() -> None:
    """Insert the frozen content types and the site's own categories."""
    connection = op.get_bind()

    connection.execute(sa.text(
        'INSERT INTO django_content_type (app_label, model) '
        'VALUES (:app_label, :model)'
    ), [{'app_label': app_label, 'model': model}
        for app_label, model in CONTENT_TYPES])

    now = datetime.now(timezone.utc)

    connection.execute(sa.text(
        'INSERT INTO core_category '
        '(created_at, updated_at, name, title, title_h1, short_name, slug, '
        'sort, parent_category_id) '
        'VALUES (:now, :now, :name, :title, :title_h1, :short_name, :slug, '
        'NULL, :parent_category_id)'
    ), [{'now': now, 'name': name, 'title': title, 'title_h1': title_h1,
         'short_name': short_name, 'slug': slug,
         'parent_category_id': parent_id}
        for name, title, title_h1, short_name, slug, parent_id in CATEGORIES])


def downgrade() -> None:
    op.drop_table('core_activationcode')
    op.drop_table('core_pagevisit')
    op.drop_table('core_slider')
    op.drop_table('core_message')
    op.drop_table('core_comment')
    op.drop_table('core_article_categories')
    op.drop_table('core_article')
    op.drop_table('core_category')
    op.drop_table('authtoken_token')
    op.drop_table('django_content_type')
    op.drop_table('core_user')
