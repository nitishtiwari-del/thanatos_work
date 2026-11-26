"""The schema of the project.

Two row sets belong to the schema rather than to any fixture: the frozen
content type numbering a generic relation points at, and the categories the
site was opened with.

Revision ID: 0001
Revises:
Create Date: 2025-01-20 00:00:00.000000

"""

from datetime import datetime, timezone
from typing import Sequence

import sqlalchemy as sa
from alembic import op


revision: str = '0001'
down_revision: str | None = None
branch_labels: str | Sequence[str] | None = None
depends_on: str | Sequence[str] | None = None


#: A primary key that counts up on every backend the project is run on.
PK_TYPE = sa.BigInteger().with_variant(sa.Integer, 'sqlite')

#: The content types a comment points at, in the order they were numbered.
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

#: name, title, title_h1, short_name, slug, parent category
CATEGORIES = [
    ('Programlama', 'Programlama Dilleri', 'Programlama Dilleri Hakkında',
     'Programlama', 'programlama', None),
    ('Veritabanı', 'Veritabanları', 'Veritabanları Hakkında',
     'Veritabanı', 'veritabani', None),
    ('Sistemler / Dağıtımlar', 'Sistemler ve Dağıtımlar',
     'İşletim sistemleri ve dağıtımlar hakkında', 'Sistemler',
     'sistemler-dagitimlar', None),
    ('Haberler', 'Teknoloji Haberleri', 'Teknoloji haberleri hakkında',
     'teknoloji', 'teknoloji-haberleri', None),
    ('Python', 'Python Programlama Dili', 'Python Programlama Dili Hakkında',
     'Python', 'python', 1),
    ('Php', 'Php Programlama Dili', 'Php Programlama Dili Hakkında',
     'Php', 'php', 1),
    ('Go', 'Go Programlama Dili', 'Go Programlama Dili Hakkında',
     'Go', 'go', 1),
    ('C#', 'C# Programlama Dili', 'C# Programlama Dili Hakkında',
     'C#', 'c-sharp', 1),
    ('Java Script', 'Java Script Programlama Dili',
     'Java Script Programlama Frameworkleri', 'Java Script', 'javascript', 1),
    ('Mobil Programlama', 'Mobil Programlama Dilleri', 'Mobil Programlama',
     'Mobil Programlama', 'mobil', 1),
    ('MySql / MariaDb', 'MySql ve MariaDb veritabanları',
     'MySql ve MariaDb Veritabanları Hakkında', 'MySql / MariaDb',
     'mysql-mariadb', 2),
    ('MsSql', 'MsSql Veritabanı', 'MsSql Veritabanı Hakkında',
     'MsSql', 'mssql', 2),
    ('PostgreSql', 'PostgreSql Veritabanı', 'PostgreSql Veritabanı Hakkında',
     'PostgreSql', 'postgresql', 2),
    ('Oracle', 'Oracle Veritabanı', 'Oracle Veritabanı Hakkında',
     'Oracle', 'oracle', 2),
    ('Linux', 'Linux İşletim Sistemleri', 'Debian \\ Ubuntu \\ Pardus vb',
     'Linux', 'linux', 3),
    ('OS', 'MacOs ve Ios', 'MacOs ve Ios İşletim Sistemleri',
     'macos', 'macos-ios', 3),
    ('Windows X', 'Windows İşletim Sistemleri', 'Windows İşletim Sistemi',
     'Windows', 'windows', 3),
]

TABLES = (
    'core_activationcode',
    'core_pagevisit',
    'core_slider',
    'core_message',
    'core_comment',
    'core_article_categories',
    'core_article',
    'core_category',
    'authtoken_token',
    'django_content_type',
    'core_user',
)


def upgrade() -> None:
    op.create_table(
        'core_user',
        sa.Column('id', PK_TYPE, autoincrement=True, nullable=False),
        sa.Column('password', sa.String(128), nullable=False),
        sa.Column('last_login', sa.DateTime(timezone=True), nullable=True),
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
        sa.Column('created_at', sa.DateTime(timezone=True), nullable=False),
        sa.Column('updated_at', sa.DateTime(timezone=True), nullable=False),
        sa.PrimaryKeyConstraint('id'),
        sa.UniqueConstraint('email'),
        sa.UniqueConstraint('username'),
        sa.UniqueConstraint('slug'),
    )

    op.create_table(
        'django_content_type',
        sa.Column('id', PK_TYPE, autoincrement=True, nullable=False),
        sa.Column('app_label', sa.String(100), nullable=False),
        sa.Column('model', sa.String(100), nullable=False),
        sa.PrimaryKeyConstraint('id'),
    )

    op.create_table(
        'authtoken_token',
        sa.Column('key', sa.String(40), nullable=False),
        sa.Column('created', sa.DateTime(timezone=True), nullable=False),
        sa.Column('user_id', PK_TYPE, nullable=False),
        sa.ForeignKeyConstraint(['user_id'], ['core_user.id']),
        sa.PrimaryKeyConstraint('key'),
        sa.UniqueConstraint('user_id'),
    )

    op.create_table(
        'core_category',
        sa.Column('id', PK_TYPE, autoincrement=True, nullable=False),
        sa.Column('created_at', sa.DateTime(timezone=True), nullable=False),
        sa.Column('updated_at', sa.DateTime(timezone=True), nullable=False),
        sa.Column('name', sa.String(255), nullable=False),
        sa.Column('title', sa.String(255), nullable=False),
        sa.Column('title_h1', sa.String(255), nullable=False),
        sa.Column('description', sa.Text(), nullable=True),
        sa.Column('content', sa.Text(), nullable=True),
        sa.Column('short_name', sa.String(100), nullable=False),
        sa.Column('slug', sa.String(150), nullable=False),
        sa.Column('sort', sa.SmallInteger(), nullable=True),
        sa.Column('user_id', PK_TYPE, nullable=True),
        sa.Column('parent_category_id', PK_TYPE, nullable=True),
        sa.ForeignKeyConstraint(['parent_category_id'], ['core_category.id']),
        sa.ForeignKeyConstraint(['user_id'], ['core_user.id']),
        sa.PrimaryKeyConstraint('id'),
        sa.UniqueConstraint('name'),
        sa.UniqueConstraint('short_name'),
        sa.UniqueConstraint('slug'),
        sa.UniqueConstraint('title'),
    )

    op.create_table(
        'core_article',
        sa.Column('id', PK_TYPE, autoincrement=True, nullable=False),
        sa.Column('created_at', sa.DateTime(timezone=True), nullable=False),
        sa.Column('updated_at', sa.DateTime(timezone=True), nullable=False),
        sa.Column('title', sa.String(255), nullable=False),
        sa.Column('title_h1', sa.String(255), nullable=False),
        sa.Column('description', sa.Text(), nullable=False),
        sa.Column('content', sa.Text(), nullable=False),
        sa.Column('image', sa.String(100), nullable=True),
        sa.Column('read_count', sa.Integer(), nullable=False),
        sa.Column('slug', sa.String(150), nullable=False),
        sa.Column('user_id', PK_TYPE, nullable=True),
        sa.Column('is_active', sa.Boolean(), nullable=False),
        sa.Column('is_approval', sa.Boolean(), nullable=False),
        sa.Column('approval_user_id', PK_TYPE, nullable=True),
        sa.Column('is_delete', sa.Boolean(), nullable=False),
        sa.ForeignKeyConstraint(['approval_user_id'], ['core_user.id']),
        sa.ForeignKeyConstraint(['user_id'], ['core_user.id']),
        sa.PrimaryKeyConstraint('id'),
        sa.UniqueConstraint('slug'),
        sa.UniqueConstraint('title'),
    )

    op.create_table(
        'core_article_categories',
        sa.Column('id', PK_TYPE, autoincrement=True, nullable=False),
        sa.Column('article_id', PK_TYPE, nullable=False),
        sa.Column('category_id', PK_TYPE, nullable=False),
        sa.ForeignKeyConstraint(['article_id'], ['core_article.id']),
        sa.ForeignKeyConstraint(['category_id'], ['core_category.id']),
        sa.PrimaryKeyConstraint('id'),
        sa.UniqueConstraint('article_id', 'category_id'),
    )

    op.create_table(
        'core_comment',
        sa.Column('id', PK_TYPE, autoincrement=True, nullable=False),
        sa.Column('object_id', sa.Integer(), nullable=False),
        sa.Column('created_at', sa.DateTime(timezone=True), nullable=False),
        sa.Column('content', sa.Text(), nullable=False),
        sa.Column('email', sa.String(100), nullable=False),
        sa.Column('name', sa.String(50), nullable=False),
        sa.Column('ip', sa.String(100), nullable=False),
        sa.Column('is_active', sa.Boolean(), nullable=False),
        sa.Column('is_delete', sa.Boolean(), nullable=False),
        sa.Column('content_type_id', PK_TYPE, nullable=False),
        sa.Column('user_id', PK_TYPE, nullable=True),
        sa.ForeignKeyConstraint(['content_type_id'],
                                ['django_content_type.id']),
        sa.ForeignKeyConstraint(['user_id'], ['core_user.id']),
        sa.PrimaryKeyConstraint('id'),
    )

    op.create_table(
        'core_message',
        sa.Column('id', PK_TYPE, autoincrement=True, nullable=False),
        sa.Column('created_at', sa.DateTime(timezone=True), nullable=False),
        sa.Column('subject', sa.String(255), nullable=False),
        sa.Column('content', sa.Text(), nullable=False),
        sa.Column('ip', sa.String(100), nullable=False),
        sa.Column('is_read', sa.Boolean(), nullable=False),
        sa.Column('is_delete', sa.Boolean(), nullable=False),
        sa.Column('is_sender_delete', sa.Boolean(), nullable=False),
        sa.Column('sender_id', PK_TYPE, nullable=True),
        sa.Column('user_id', PK_TYPE, nullable=True),
        sa.ForeignKeyConstraint(['sender_id'], ['core_user.id']),
        sa.ForeignKeyConstraint(['user_id'], ['core_user.id']),
        sa.PrimaryKeyConstraint('id'),
    )

    op.create_table(
        'core_slider',
        sa.Column('id', PK_TYPE, autoincrement=True, nullable=False),
        sa.Column('created_at', sa.DateTime(timezone=True), nullable=False),
        sa.Column('updated_at', sa.DateTime(timezone=True), nullable=False),
        sa.Column('title', sa.String(255), nullable=False),
        sa.Column('description', sa.Text(), nullable=True),
        sa.Column('link', sa.String(255), nullable=True),
        sa.Column('image', sa.String(100), nullable=True),
        sa.Column('is_active', sa.Boolean(), nullable=False),
        sa.Column('is_approval', sa.Boolean(), nullable=False),
        sa.Column('is_delete', sa.Boolean(), nullable=False),
        sa.Column('approval_user_id', PK_TYPE, nullable=True),
        sa.Column('user_id', PK_TYPE, nullable=True),
        sa.ForeignKeyConstraint(['approval_user_id'], ['core_user.id']),
        sa.ForeignKeyConstraint(['user_id'], ['core_user.id']),
        sa.PrimaryKeyConstraint('id'),
        sa.UniqueConstraint('title'),
    )

    op.create_table(
        'core_pagevisit',
        sa.Column('id', PK_TYPE, autoincrement=True, nullable=False),
        sa.Column('path', sa.String(255), nullable=False),
        sa.Column('content_id', sa.Integer(), nullable=True),
        sa.Column('timestamp', sa.DateTime(timezone=True), nullable=False),
        sa.Column('ip_address', sa.String(39), nullable=True),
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
        sa.Column('user_id', PK_TYPE, nullable=True),
        sa.ForeignKeyConstraint(['user_id'], ['core_user.id']),
        sa.PrimaryKeyConstraint('id'),
    )
    op.create_index('core_pagevi_timesta_df0357_idx', 'core_pagevisit',
                    ['timestamp'])
    op.create_index('core_pagevi_device__d70e25_idx', 'core_pagevisit',
                    ['device_type'])
    op.create_index('core_pagevi_ip_addr_037b80_idx', 'core_pagevisit',
                    ['ip_address'])

    op.create_table(
        'core_activationcode',
        sa.Column('id', PK_TYPE, autoincrement=True, nullable=False),
        sa.Column('code', sa.Uuid(), nullable=False),
        sa.Column('created_at', sa.DateTime(timezone=True), nullable=False),
        sa.Column('expires_at', sa.DateTime(timezone=True), nullable=False),
        sa.Column('is_used', sa.Boolean(), nullable=False),
        sa.Column('user_id', PK_TYPE, nullable=False),
        sa.ForeignKeyConstraint(['user_id'], ['core_user.id']),
        sa.PrimaryKeyConstraint('id'),
    )

    seed_content_types()
    seed_categories()


def seed_content_types() -> None:
    """Record the content type numbering a generic relation points at."""
    content_type = sa.table(
        'django_content_type',
        sa.column('id', PK_TYPE),
        sa.column('app_label', sa.String),
        sa.column('model', sa.String),
    )
    op.bulk_insert(content_type, [
        {'id': number, 'app_label': app_label, 'model': model}
        for number, (app_label, model) in enumerate(CONTENT_TYPES, start=1)
    ])
    restart_sequence('django_content_type', len(CONTENT_TYPES))


def seed_categories() -> None:
    """Record the categories the site was opened with.

    They were written by raw SQL, which never reached the default of the
    ``sort`` column, so every one of them sorts as nothing.
    """
    category = sa.table(
        'core_category',
        sa.column('id', PK_TYPE),
        sa.column('created_at', sa.DateTime(timezone=True)),
        sa.column('updated_at', sa.DateTime(timezone=True)),
        sa.column('name', sa.String),
        sa.column('title', sa.String),
        sa.column('title_h1', sa.String),
        sa.column('short_name', sa.String),
        sa.column('slug', sa.String),
        sa.column('parent_category_id', PK_TYPE),
    )
    recorded_at = datetime.now(timezone.utc)
    op.bulk_insert(category, [
        {
            'id': number,
            'created_at': recorded_at,
            'updated_at': recorded_at,
            'name': name,
            'title': title,
            'title_h1': title_h1,
            'short_name': short_name,
            'slug': slug,
            'parent_category_id': parent_category_id,
        }
        for number, (name, title, title_h1, short_name, slug,
                     parent_category_id) in enumerate(CATEGORIES, start=1)
    ])
    restart_sequence('core_category', len(CATEGORIES))


def restart_sequence(table: str, last_value: int) -> None:
    """Carry on counting primary keys after the rows that were seeded."""
    if op.get_bind().dialect.name == 'postgresql':
        op.execute(
            "SELECT setval(pg_get_serial_sequence('{}', 'id'), {})".format(
                table, last_value)
        )


def downgrade() -> None:
    op.drop_index('core_pagevi_ip_addr_037b80_idx', 'core_pagevisit')
    op.drop_index('core_pagevi_device__d70e25_idx', 'core_pagevisit')
    op.drop_index('core_pagevi_timesta_df0357_idx', 'core_pagevisit')
    for table in TABLES:
        op.drop_table(table)
