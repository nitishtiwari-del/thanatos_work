"""The visits of the pages.

Revision ID: 0009_pagevisit
Revises: 0008_user_github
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
revision = '0009_pagevisit'
down_revision = '0008_user_github'
branch_labels = None
depends_on = None
CONTENT_TYPE = {'id': 14, 'app_label': 'core', 'model': 'pagevisit'}


def upgrade():
    op.create_table(
        'core_pagevisit',
        sa.Column('id', BIGINT, primary_key=True, autoincrement=True),
        sa.Column('path', sa.String(255), nullable=False),
        sa.Column('content_id', sa.Integer, nullable=True),
        sa.Column('timestamp', sa.DateTime, nullable=False),
        sa.Column('ip_address', sa.String(39), nullable=True),
        sa.Column('user_agent', sa.Text, nullable=True),
        sa.Column('referrer', sa.String(500), nullable=True),
        sa.Column('method', sa.String(10), nullable=False),
        sa.Column('device_type', sa.String(50), nullable=False,
                  server_default='unknown'),
        sa.Column('language', sa.String(10), nullable=True,
                  server_default='en'),
        sa.Column('browser', sa.String(50), nullable=True),
        sa.Column('os', sa.String(50), nullable=True),
        sa.Column('device_brand', sa.String(50), nullable=True),
        sa.Column('device_model', sa.String(50), nullable=True),
        sa.Column('ga_client_id', sa.String(100), nullable=True),
        sa.Column('ga_session_id', sa.String(100), nullable=True),
        sa.Column('gads_id', sa.String(100), nullable=True),
        sa.Column('gpi_uid', sa.String(100), nullable=True),
        sa.Column('user_id', BIGINT, nullable=True),
        sa.ForeignKeyConstraint(['user_id'], ['core_user.id']),
        sa.PrimaryKeyConstraint('id'),
    )

    op.create_index('core_pagevi_timesta_df0357_idx', 'core_pagevisit',
                    ['timestamp'])
    op.create_index('core_pagevi_device__d70e25_idx', 'core_pagevisit',
                    ['device_type'])
    op.create_index('core_pagevi_ip_addr_037b80_idx', 'core_pagevisit',
                    ['ip_address'])

    op.bulk_insert(
        CONTENT_TYPE_TABLE,
        [CONTENT_TYPE]
    )

def downgrade():
    op.drop_table('core_pagevisit')
