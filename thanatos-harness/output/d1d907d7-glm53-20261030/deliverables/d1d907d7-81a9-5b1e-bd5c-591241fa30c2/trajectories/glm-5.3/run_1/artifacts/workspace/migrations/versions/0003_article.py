"""The articles of the site.

Revision ID: 0003_article
Revises: 0002_category
Create Date: 2020-01-17 21:56

"""
from alembic import op
import sqlalchemy as sa

BIGINT = sa.BigInteger().with_variant(sa.Integer, 'sqlite')

# revision identifiers, used by Alembic.
revision = '0003_article'
down_revision = '0002_category'
branch_labels = None
depends_on = None


def upgrade():
    op.create_table(
        'core_article',
        sa.Column('id', BIGINT, primary_key=True, autoincrement=True),
        sa.Column('created_at', sa.DateTime, nullable=False),
        sa.Column('updated_at', sa.DateTime, nullable=False),
        sa.Column('title', sa.String(255), nullable=False),
        sa.Column('title_h1', sa.String(255), nullable=False),
        sa.Column('description', sa.Text, nullable=True),
        sa.Column('content', sa.Text, nullable=True),
        sa.Column('read_count', sa.Integer, nullable=False, server_default='0'),
        sa.Column('is_active', sa.Boolean, nullable=False, server_default='0'),
        sa.Column('is_approval', sa.Boolean, nullable=False, server_default='0'),
        sa.Column('is_delete', sa.Boolean, nullable=False, server_default='0'),
        sa.Column('approval_user_id', BIGINT, nullable=True),
        sa.Column('slug', sa.String(150), nullable=False),
        sa.Column('user_id', BIGINT, nullable=True),
        sa.ForeignKeyConstraint(['approval_user_id'], ['core_user.id']),
        sa.ForeignKeyConstraint(['user_id'], ['core_user.id']),
        sa.PrimaryKeyConstraint('id'),
        sa.UniqueConstraint('title', name='core_article_title_key'),
        sa.UniqueConstraint('slug', name='core_article_slug_key'),
    )

    op.create_table(
        'core_article_categories',
        sa.Column('id', BIGINT, primary_key=True, autoincrement=True),
        sa.Column('article_id', BIGINT, nullable=True),
        sa.Column('category_id', BIGINT, nullable=True),
        sa.ForeignKeyConstraint(['article_id'], ['core_article.id']),
        sa.ForeignKeyConstraint(['category_id'], ['core_category.id']),
        sa.PrimaryKeyConstraint('id'),
    )

    op.bulk_insert(
        sa.table('django_content_type',
                 sa.column('id', sa.Integer),
                 sa.column('app_label', sa.String),
                 sa.column('model', sa.String)),
        [{'id': 10, 'app_label': 'core', 'model': 'article'}])


def downgrade():
    op.drop_table('core_article_categories')
    op.drop_table('core_article')
