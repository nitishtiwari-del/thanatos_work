"""The comments of the articles.

Revision ID: 0004_comment
Revises: 0003_article
Create Date: 2026-01-01 00:00

"""
from alembic import op
import sqlalchemy as sa

#: Django stores a big auto number as ``integer`` on the databases that key
#: their rows with one, and as ``bigint`` everywhere else.
BIGINT = sa.BigInteger().with_variant(sa.Integer, 'sqlite')

CONTENT_TYPE_TABLE = sa.table(
    'django_content_type',
    sa.column('id', sa.Integer),
    sa.column('app_label', sa.String),
    sa.column('model', sa.String),
)

# revision identifiers, used by Alembic.
revision = '0004_comment'
down_revision = '0003_article'
branch_labels = None
depends_on = None
CONTENT_TYPE = {'id': 11, 'app_label': 'core', 'model': 'comment'}


def upgrade():
    op.create_table(
        'core_comment',
        sa.Column('id', BIGINT, primary_key=True, autoincrement=True),
        sa.Column('content_type_id', sa.Integer, nullable=True),
        sa.Column('object_id', BIGINT, nullable=False),
        sa.Column('created_at', sa.DateTime, nullable=False),
        sa.Column('content', sa.Text, nullable=True),
        sa.Column('email', sa.String(100), nullable=False),
        sa.Column('name', sa.String(50), nullable=False),
        sa.Column('ip', sa.String(100), nullable=False),
        sa.Column('is_active', sa.Boolean, nullable=False, server_default='0'),
        sa.Column('is_delete', sa.Boolean, nullable=False, server_default='0'),
        sa.Column('user_id', BIGINT, nullable=True),
        sa.ForeignKeyConstraint(['content_type_id'], ['django_content_type.id']),
        sa.ForeignKeyConstraint(['user_id'], ['core_user.id']),
        sa.PrimaryKeyConstraint('id'),
    )

    op.bulk_insert(
        CONTENT_TYPE_TABLE,
        [CONTENT_TYPE]
    )

def downgrade():
    op.drop_table('core_comment')
