"""The sliders of the front page.

Revision ID: 0007_slider
Revises: 0006_auto_20230818_2043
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
revision = '0007_slider'
down_revision = '0006_auto_20230818_2043'
branch_labels = None
depends_on = None
CONTENT_TYPE = {'id': 13, 'app_label': 'core', 'model': 'slider'}


def upgrade():
    op.create_table(
        'core_slider',
        sa.Column('id', BIGINT, primary_key=True, autoincrement=True),
        sa.Column('created_at', sa.DateTime, nullable=False),
        sa.Column('updated_at', sa.DateTime, nullable=False),
        sa.Column('title', sa.String(255), nullable=False),
        sa.Column('description', sa.Text, nullable=True),
        sa.Column('link', sa.String(255), nullable=True),
        sa.Column('image', sa.String(255), nullable=True),
        sa.Column('is_active', sa.Boolean, nullable=False, server_default='0'),
        sa.Column('is_approval', sa.Boolean, nullable=False, server_default='0'),
        sa.Column('is_delete', sa.Boolean, nullable=False, server_default='0'),
        sa.Column('approval_user_id', BIGINT, nullable=True),
        sa.Column('user_id', BIGINT, nullable=True),
        sa.ForeignKeyConstraint(['approval_user_id'], ['core_user.id']),
        sa.ForeignKeyConstraint(['user_id'], ['core_user.id']),
        sa.PrimaryKeyConstraint('id'),
        sa.UniqueConstraint('title', name='core_slider_title_key'),
    )

    op.bulk_insert(
        CONTENT_TYPE_TABLE,
        [CONTENT_TYPE]
    )

def downgrade():
    op.drop_table('core_slider')
