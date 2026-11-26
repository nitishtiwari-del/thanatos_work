"""The github page of a user.

Revision ID: 0008_user_github
Revises: 0007_slider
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
revision = '0008_user_github'
down_revision = '0007_slider'
branch_labels = None
depends_on = None


def upgrade():
    op.add_column('core_user',
                  sa.Column('github', sa.String(255), nullable=True))

def downgrade():
    op.drop_column('core_user', 'github')
