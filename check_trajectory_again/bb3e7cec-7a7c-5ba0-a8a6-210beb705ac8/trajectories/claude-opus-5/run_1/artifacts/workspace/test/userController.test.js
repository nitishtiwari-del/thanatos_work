import assert from 'node:assert/strict';
import { after, before, describe, test } from 'node:test';

import { createApp, seedDemoUsers } from '../src/app.js';
import { loadProperties } from '../src/config/properties.js';

/**
 * `UserControllerTest`: the integration suite of the service, driven over HTTP against a running
 * instance. It covers signin/signup, the role-protected endpoints and the refresh flow end to
 * end: rotation on every refresh, rejection of a replayed token, revocation of the whole token
 * family after reuse is detected, logout, and the case that matters most — refreshing while the
 * `Authorization` header carries a dead access token.
 */
describe('UserControllerTest', () => {
  const ADMIN_USER = 'admin';
  const ADMIN_PASSWORD = 'admin123456';

  let app;
  let baseUrl;

  before(async () => {
    app = createApp(loadProperties({}));
    await seedDemoUsers(app);
    await new Promise((resolve) => app.server.listen(0, '127.0.0.1', resolve));
    baseUrl = `http://127.0.0.1:${app.server.address().port}`;
  });

  after(() => new Promise((resolve) => app.server.close(resolve)));

  /** Signs in and returns the token pair as {accessToken, refreshToken, ...}. */
  async function signin() {
    const response = await fetch(
      `${baseUrl}/users/signin?username=${ADMIN_USER}&password=${ADMIN_PASSWORD}`,
      { method: 'POST' },
    );
    assert.equal(response.status, 200);
    return response.json();
  }

  function refreshBody(refreshToken) {
    return JSON.stringify({ refreshToken });
  }

  function post(path, { body, headers } = {}) {
    return fetch(`${baseUrl}${path}`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', ...headers },
      body,
    });
  }

  function get(path, headers = {}) {
    return fetch(`${baseUrl}${path}`, { headers });
  }

  test('signin_withValidCredentials_returnsTokenPair', async () => {
    const tokens = await signin();
    assert.ok(tokens.accessToken.length > 20, 'Expected a JWT access token');
    assert.ok(tokens.refreshToken.length > 20, 'Expected a refresh token');
    assert.ok(tokens.expiresIn > 0, 'Expected a positive access token lifetime');
  });

  test('me_withoutToken_returns403', async () => {
    const response = await get('/users/me');
    assert.equal(response.status, 403);
  });

  test('me_withValidToken_returnsUserData', async () => {
    const { accessToken } = await signin();

    const response = await get('/users/me', { Authorization: `Bearer ${accessToken}` });
    assert.equal(response.status, 200);
    const user = await response.json();
    assert.equal(user.username, ADMIN_USER);
    assert.equal(user.email, 'admin@email.com');
    assert.ok(Array.isArray(user.appUserRoles));
  });

  test('refresh_withValidRefreshToken_returnsNewPair', async () => {
    const tokens = await signin();
    const refreshToken = tokens.refreshToken;

    const response = await post('/users/refresh', { body: refreshBody(refreshToken) });
    assert.equal(response.status, 200);

    const refreshed = await response.json();
    assert.ok(refreshed.accessToken.length > 20, 'Expected a new access token');
    assert.notEqual(refreshToken, refreshed.refreshToken, 'Refresh token should rotate');

    // The new access token must actually work.
    const me = await get('/users/me', { Authorization: `Bearer ${refreshed.accessToken}` });
    assert.equal(me.status, 200);
    assert.equal((await me.json()).username, ADMIN_USER);
  });

  test('refresh_worksWithoutAccessToken', async () => {
    // The whole point of a refresh token: it works when the access token is expired or bogus.
    const { refreshToken } = await signin();

    const response = await post('/users/refresh', {
      headers: { Authorization: 'Bearer expired-and-invalid' },
      body: refreshBody(refreshToken),
    });
    assert.equal(response.status, 200);
  });

  test('refresh_reusingRotatedToken_returns401', async () => {
    const { refreshToken } = await signin();

    assert.equal((await post('/users/refresh', { body: refreshBody(refreshToken) })).status, 200);

    // Second use of the same token is a reuse attempt and must be rejected.
    assert.equal((await post('/users/refresh', { body: refreshBody(refreshToken) })).status, 401);
  });

  test('refresh_afterReuseDetection_revokesRemainingTokens', async () => {
    const { refreshToken } = await signin();

    const response = await post('/users/refresh', { body: refreshBody(refreshToken) });
    assert.equal(response.status, 200);
    const rotated = (await response.json()).refreshToken;

    // Replaying the consumed token signals theft, which invalidates the whole family.
    assert.equal((await post('/users/refresh', { body: refreshBody(refreshToken) })).status, 401);

    assert.equal((await post('/users/refresh', { body: refreshBody(rotated) })).status, 401);
  });

  test('refresh_withUnknownToken_returns401', async () => {
    const response = await post('/users/refresh', {
      body: refreshBody('not-a-real-refresh-token'),
    });
    assert.equal(response.status, 401);
  });

  test('refresh_withBlankToken_returns400', async () => {
    const response = await post('/users/refresh', { body: refreshBody('') });
    assert.equal(response.status, 400);
  });

  test('logout_revokesRefreshToken', async () => {
    const { refreshToken } = await signin();

    const logout = await post('/users/logout', { body: refreshBody(refreshToken) });
    assert.equal(logout.status, 204);

    const refresh = await post('/users/refresh', { body: refreshBody(refreshToken) });
    assert.equal(refresh.status, 401);
  });

  test('logout_withUnknownToken_isIdempotent', async () => {
    const response = await post('/users/logout', { body: refreshBody('never-issued') });
    assert.equal(response.status, 204);
  });

  test('signup_returnsTokenPair', async () => {
    const body = JSON.stringify({
      username: 'newuser',
      email: 'newuser@example.com',
      password: 'password12',
      appUserRoles: ['ROLE_CLIENT'],
    });
    const response = await post('/users/signup', { body });
    assert.equal(response.status, 200);

    const tokens = await response.json();
    assert.ok(tokens.accessToken.length > 20, 'Expected a JWT access token');
    assert.ok(tokens.refreshToken.length > 20, 'Expected a refresh token');
  });

  test('signup_duplicateUsername_returns422', async () => {
    const body = JSON.stringify({
      username: 'admin',
      email: 'other@example.com',
      password: 'password12',
      appUserRoles: ['ROLE_CLIENT'],
    });
    const response = await post('/users/signup', { body });
    assert.equal(response.status, 422);
  });

  test('me_withMalformedToken_returns401', async () => {
    const response = await get('/users/me', { Authorization: 'Bearer not-a-valid-jwt' });
    assert.equal(response.status, 401);
  });
});
