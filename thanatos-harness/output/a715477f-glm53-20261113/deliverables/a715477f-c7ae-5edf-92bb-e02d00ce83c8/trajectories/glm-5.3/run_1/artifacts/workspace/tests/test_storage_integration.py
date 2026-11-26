"""Integration tests for storage layer to catch breaking changes in social-core API.

These tests are designed to catch breaking changes in the social-core storage API that could
go unnoticed without integration testing. The issue that prompted these tests was:

https://github.com/python-social-auth/social-core/pull/986 introduced a breaking change
in the OpenID storage API (specifically in get_association method) that went unnoticed
into release. The error manifested as:

    NotImplementedError: Implement in subclass
    File "social_core/storage.py", line 256, in get_association
        raise NotImplementedError("Implement in subclass")

The breaking change happened when:
1. social-core's OpenIdStore.getAssociation() calls self.assoc.oids()
2. AssociationMixin.oids() calls cls.get(**kwargs)
3. If get() is not properly implemented in the Flask storage layer, it raises NotImplementedError

These integration tests ensure that:
- FlaskAssociationMixin.get() works correctly and returns a lazy result
- FlaskAssociationMixin.oids() properly calls get() and converts results to OpenIdAssociation objects
- OpenIdStore.getAssociation() can successfully retrieve associations through the full call stack
- All OpenID association and nonce storage operations work end-to-end
"""

from __future__ import annotations

import time
from unittest import mock

import pytest
from social_core.store import OpenIdStore
from social_core.strategy import BaseStrategy
from sqlalchemy import select

from social_flask.db import QuerySet, session
from social_flask.models import Association, Code, FlaskStorage, Nonce, User, UserSocialAuth
from social_flask.utils import load_backend, load_strategy


def send_validation_email(strategy, backend, code, partial_token=None):
    """Stand-in for ``SOCIAL_AUTH_EMAIL_VALIDATION_FUNCTION``."""


@pytest.fixture
def store():
    strategy = mock.Mock(spec=BaseStrategy)
    strategy.storage = FlaskStorage
    return OpenIdStore(strategy)


@pytest.mark.usefixtures("app")
class TestStorageIntegration:
    """Test integration between FlaskStorage and social-core's OpenIdStore"""

    def test_openid_store_association_workflow(self, store):
        """Test the full OpenID association workflow through OpenIdStore"""
        # Create a mock OpenID association (using string handle as in real openid library)
        mock_association = mock.Mock()
        mock_association.handle = "test_handle"
        mock_association.secret = b"test_secret"
        mock_association.issued = int(time.time())
        mock_association.lifetime = 3600
        mock_association.assoc_type = "HMAC-SHA1"

        server_url = "https://example.com/openid"

        # Test storeAssociation
        store.storeAssociation(server_url, mock_association)

        # Verify association was stored
        assert len(QuerySet(select(Association))) == 1
        stored = QuerySet(select(Association)).first()
        assert stored.server_url == server_url
        assert stored.handle == "test_handle"

        # Test getAssociation - this is the critical method that was breaking
        retrieved = store.getAssociation(server_url)
        assert retrieved is not None
        assert retrieved.handle == "test_handle"

        # Test getAssociation with handle
        retrieved_with_handle = store.getAssociation(server_url, "test_handle")
        assert retrieved_with_handle is not None
        assert retrieved_with_handle.handle == "test_handle"

        # Test removeAssociation
        store.removeAssociation(server_url, "test_handle")
        assert len(QuerySet(select(Association))) == 0

        # Test getAssociation returns None after removal
        assert store.getAssociation(server_url) is None

    def test_openid_store_association_expiration(self, store):
        """Test that expired associations are handled correctly"""
        # Create an expired association
        mock_association = mock.Mock()
        mock_association.handle = "expired_handle"
        mock_association.secret = b"test_secret"
        mock_association.issued = int(time.time()) - 7200  # 2 hours ago
        mock_association.lifetime = 3600  # 1 hour lifetime, so expired
        mock_association.assoc_type = "HMAC-SHA1"

        server_url = "https://example.com/openid"

        store.storeAssociation(server_url, mock_association)
        assert len(QuerySet(select(Association))) == 1

        # getAssociation should return None for expired associations and clean them up
        retrieved = store.getAssociation(server_url)
        assert retrieved is None
        assert len(QuerySet(select(Association))) == 0

    def test_openid_store_multiple_associations(self, store):
        """Test handling multiple associations for the same server"""
        server_url = "https://example.com/openid"
        current_time = int(time.time())

        # Store multiple associations with different handles
        for i in range(3):
            mock_association = mock.Mock()
            mock_association.handle = f"handle_{i}"
            mock_association.secret = b"test_secret"
            mock_association.issued = current_time + i
            mock_association.lifetime = 3600
            mock_association.assoc_type = "HMAC-SHA1"

            store.storeAssociation(server_url, mock_association)

        assert len(QuerySet(select(Association))) == 3

        # getAssociation should return the most recent one
        retrieved = store.getAssociation(server_url)
        assert retrieved is not None
        assert retrieved.handle == "handle_2"

        # Get specific association by handle
        retrieved_specific = store.getAssociation(server_url, "handle_1")
        assert retrieved_specific is not None
        assert retrieved_specific.handle == "handle_1"

    def test_openid_store_nonce_workflow(self, store):
        """Test the OpenID nonce workflow through OpenIdStore"""
        server_url = "https://example.com/openid"
        timestamp = int(time.time())
        salt = "test_salt"

        # First use should succeed
        assert store.useNonce(server_url, timestamp, salt)
        assert len(QuerySet(select(Nonce))) == 1

        # Second use with same parameters should fail (nonce already used)
        assert not store.useNonce(server_url, timestamp, salt)
        assert len(QuerySet(select(Nonce))) == 1

        # Different salt should succeed
        assert store.useNonce(server_url, timestamp, "different_salt")
        assert len(QuerySet(select(Nonce))) == 2

    def test_openid_store_nonce_timestamp_skew(self, store):
        """Test that nonces with excessive timestamp skew are rejected"""
        server_url = "https://example.com/openid"
        current_time = int(time.time())
        old_timestamp = current_time - 7 * 60 * 60  # 7 hours ago (exceeds 6 hour skew)
        salt = "test_salt"

        # Old timestamp should be rejected
        assert not store.useNonce(server_url, old_timestamp, salt)
        assert len(QuerySet(select(Nonce))) == 0


@pytest.mark.usefixtures("app")
class TestAssociationMixinIntegration:
    """Test FlaskAssociationMixin methods used by social-core"""

    def test_oids_method(self):
        """Test the oids method that is called by OpenIdStore.getAssociation"""
        # Create test associations
        mock_assoc1 = mock.Mock(handle="handle1", secret=b"secret1", issued=1000, lifetime=3600, assoc_type="HMAC-SHA1")
        mock_assoc2 = mock.Mock(handle="handle2", secret=b"secret2", issued=2000, lifetime=3600, assoc_type="HMAC-SHA1")

        server_url = "https://example.com/openid"
        Association.store(server_url, mock_assoc1)
        Association.store(server_url, mock_assoc2)

        # Test oids() method - returns sorted list of (id, association) tuples
        oids_result = list(Association.oids(server_url))
        assert len(oids_result) == 2

        # Should be sorted by issued timestamp (most recent first)
        assert oids_result[0][1].handle == "handle2"
        assert oids_result[1][1].handle == "handle1"

    def test_oids_method_with_handle(self):
        """Test oids method with specific handle filter"""
        mock_assoc1 = mock.Mock(handle="handle1", secret=b"secret1", issued=1000, lifetime=3600, assoc_type="HMAC-SHA1")
        mock_assoc2 = mock.Mock(handle="handle2", secret=b"secret2", issued=2000, lifetime=3600, assoc_type="HMAC-SHA1")

        server_url = "https://example.com/openid"
        Association.store(server_url, mock_assoc1)
        Association.store(server_url, mock_assoc2)

        # Test oids() with handle filter
        oids_result = list(Association.oids(server_url, "handle1"))
        assert len(oids_result) == 1
        assert oids_result[0][1].handle == "handle1"

    def test_get_method(self):
        """Test the get method that is called by oids"""
        mock_assoc = mock.Mock(
            handle="test_handle", secret=b"secret", issued=1000, lifetime=3600, assoc_type="HMAC-SHA1"
        )

        server_url = "https://example.com/openid"
        Association.store(server_url, mock_assoc)

        # Test get() method returns a lazy result
        result = Association.get(server_url=server_url)
        assert result.count() == 1
        assert result.first().handle == "test_handle"

        # Test get() with handle filter
        result_with_handle = Association.get(server_url=server_url, handle="test_handle")
        assert result_with_handle.count() == 1

        # Test get() with non-existent handle
        result_none = Association.get(server_url=server_url, handle="nonexistent")
        assert result_none.count() == 0


@pytest.mark.usefixtures("app")
class TestNonceMixinIntegration:
    """Test FlaskNonceMixin methods used by social-core"""

    def test_use_method(self):
        """Test the use method that is called by OpenIdStore.useNonce"""
        server_url = "https://example.com/openid"
        timestamp = 1234567890
        salt = "test_salt"

        # First use should return True (created)
        assert Nonce.use(server_url, timestamp, salt)
        assert len(QuerySet(select(Nonce))) == 1

        # Second use should return False (already exists)
        assert not Nonce.use(server_url, timestamp, salt)
        assert len(QuerySet(select(Nonce))) == 1

    def test_get_method(self):
        """Test the get method for retrieving nonces"""
        server_url = "https://example.com/openid"
        timestamp = 1234567890
        salt = "test_salt"

        Nonce.use(server_url, timestamp, salt)

        # Test get() method
        nonce = Nonce.get(server_url, salt)
        assert nonce is not None
        assert nonce.server_url == server_url
        assert nonce.salt == salt

    def test_delete_method(self):
        """Test the delete method for nonces"""
        server_url = "https://example.com/openid"
        timestamp = 1234567890
        salt = "test_salt"

        Nonce.use(server_url, timestamp, salt)
        nonce = Nonce.get(server_url, salt)

        # Test delete() method
        Nonce.delete(nonce)
        assert len(QuerySet(select(Nonce))) == 0


@pytest.mark.usefixtures("app")
class TestCodeAndPartialIntegration:
    """Test the code and partial storage through social-core."""

    def test_send_and_validate_email(self, app):
        app.config["SOCIAL_AUTH_EMAIL_VALIDATION_FUNCTION"] = "tests.test_storage_integration.send_validation_email"
        with app.test_request_context("/"):
            strategy = load_strategy()
            backend = load_backend(strategy=strategy, name="facebook", redirect_uri="/")

            code = strategy.send_email_validation(backend, "user@example.com")

            assert code.email == "user@example.com"
            assert len(code.code) == 32
            assert code.verified is False

            assert strategy.validate_email("user@example.com", code.code)
            session.expire_all()
            assert QuerySet(select(Code)).first().verified is True
            # an already verified code is rejected a second time
            assert not strategy.validate_email("user@example.com", code.code)
            assert not strategy.validate_email("other@example.com", code.code)

    def test_refresh_token_tracks_extra_data(self, app):
        with app.test_request_context("/"):
            strategy = load_strategy()
            user = User.create_user("tester")
            social = UserSocialAuth.create_social_auth(user=user, provider="facebook", uid="fb-1")
            social.set_extra_data({"access_token": "stale", "expires": "3600"})
            session.expire_all()

            stored = QuerySet(select(UserSocialAuth)).first()
            with mock.patch(
                "social_core.backends.oauth.BaseOAuth2.refresh_token",
                return_value={"access_token": "fresh"},
            ):
                stored.refresh_token(strategy)

            session.expire_all()
            after = QuerySet(select(UserSocialAuth)).first()
            assert after.access_token == "fresh"
            assert after.extra_data["expires"] == "3600"
