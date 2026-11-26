"""The codes the accounts are activated with.

Revision ID: 0010_activationcode
Revises: 0009_pagevisit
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
revision = '0010_activationcode'
down_revision = '0009_pagevisit'
branch_labels = None
depends_on = None
CONTENT_TYPE = {'id': 15, 'app_label': 'core', 'model': 'activationcode'}


def upgrade():
    op.create_table(
        'core_activationcode',
        sa.Column('id', BIGINT, primary_key=True, autoincrement=True),
        sa.Column('code', sa.String(36), nullable=False),
        sa.Column('created_at', sa.DateTime, nullable=False),
        sa.Column('expires_at', sa.DateTime, nullable=False),
        sa.Column('is_used', sa.Boolean, nullable=False, server_default='0'),
        sa.Column('user_id', BIGINT, nullable=False),
        sa.ForeignKeyConstraint(['user_id'], ['core_user.id']),
        sa.PrimaryKeyConstraint('id'),
    )

    op.bulk_insert(
        CONTENT_TYPE_TABLE,
        [CONTENT_TYPE]
    )

def downgrade():
    op.drop_table('core_activationcode')
