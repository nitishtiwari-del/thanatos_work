"""The image of an article.

Revision ID: 0006_auto_20230818_2043
Revises: 0005_message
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
revision = '0006_auto_20230818_2043'
down_revision = '0005_message'
branch_labels = None
depends_on = None


def upgrade():
    op.add_column('core_article',
                  sa.Column('image', sa.String(255), nullable=True))

def downgrade():
    op.drop_column('core_article', 'image')
