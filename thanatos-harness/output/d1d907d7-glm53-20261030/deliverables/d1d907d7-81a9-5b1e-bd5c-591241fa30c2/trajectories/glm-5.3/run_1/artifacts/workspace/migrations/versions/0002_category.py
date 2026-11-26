"""The categories of the articles.

Revision ID: 0002_category
Revises: 0001_initial
Create Date: 2020-01-17 20:00

"""
from datetime import datetime

from alembic import op
import sqlalchemy as sa

BIGINT = sa.BigInteger().with_variant(sa.Integer, 'sqlite')

# revision identifiers, used by Alembic.
revision = '0002_category'
down_revision = '0001_initial'
branch_labels = None
depends_on = None

#: The categories the site ships with.
CATEGORIES = [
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
    ('Go', 'Go Programlama Dili', 'Go Programlama Dili Hakkında', 'Go', 'go', 1),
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


def upgrade():
    op.create_table(
        'core_category',
        sa.Column('id', BIGINT, primary_key=True, autoincrement=True),
        sa.Column('created_at', sa.DateTime, nullable=False),
        sa.Column('updated_at', sa.DateTime, nullable=False),
        sa.Column('name', sa.String(255), nullable=False),
        sa.Column('title', sa.String(255), nullable=False),
        sa.Column('title_h1', sa.String(255), nullable=False),
        sa.Column('description', sa.Text, nullable=True),
        sa.Column('content', sa.Text, nullable=True),
        sa.Column('short_name', sa.String(100), nullable=False),
        sa.Column('slug', sa.String(150), nullable=False),
        sa.Column('sort', sa.SmallInteger, nullable=True),
        sa.Column('parent_category_id', BIGINT, nullable=True),
        sa.Column('user_id', BIGINT, nullable=True),
        sa.ForeignKeyConstraint(['parent_category_id'], ['core_category.id']),
        sa.ForeignKeyConstraint(['user_id'], ['core_user.id']),
        sa.PrimaryKeyConstraint('id'),
        sa.UniqueConstraint('name', name='core_category_name_key'),
        sa.UniqueConstraint('title', name='core_category_title_key'),
        sa.UniqueConstraint('short_name', name='core_category_short_name_key'),
        sa.UniqueConstraint('slug', name='core_category_slug_key'),
    )

    now = datetime.utcnow()
    categories = sa.table(
        'core_category',
        sa.column('id', BIGINT),
        sa.column('created_at', sa.DateTime),
        sa.column('updated_at', sa.DateTime),
        sa.column('name', sa.String),
        sa.column('title', sa.String),
        sa.column('title_h1', sa.String),
        sa.column('short_name', sa.String),
        sa.column('slug', sa.String),
        sa.column('parent_category_id', BIGINT),
    )
    op.bulk_insert(
        categories,
        [{'id': index + 1,
          'created_at': now,
          'updated_at': now,
          'name': name,
          'title': title,
          'title_h1': title_h1,
          'short_name': short_name,
          'slug': slug,
          'parent_category_id': parent}
         for index, (name, title, title_h1, short_name, slug, parent)
         in enumerate(CATEGORIES)])

    op.bulk_insert(
        sa.table('django_content_type',
                 sa.column('id', sa.Integer),
                 sa.column('app_label', sa.String),
                 sa.column('model', sa.String)),
        [{'id': 9, 'app_label': 'core', 'model': 'category'}])


def downgrade():
    op.drop_table('core_category')
