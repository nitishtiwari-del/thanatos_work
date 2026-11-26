# Node JWT

[![CI](https://github.com/murraco/spring-boot-jwt/actions/workflows/ci.yml/badge.svg)](https://github.com/murraco/spring-boot-jwt/actions/workflows/ci.yml)

A JWT authentication service built with Node.js, using short-lived access tokens paired with rotating, revocable refresh tokens.

## Stack

![](https://img.shields.io/badge/node_24-✓-blue.svg)
![](https://img.shields.io/badge/jwt-✓-blue.svg)
![](https://img.shields.io/badge/refresh_tokens-✓-blue.svg)
![](https://img.shields.io/badge/bcrypt-✓-blue.svg)
![](https://img.shields.io/badge/openapi_3-✓-blue.svg)
![](https://img.shields.io/badge/swagger_ui-✓-blue.svg)

## Introduction (https://jwt.io)

Just to throw some background in, we have a wonderful introduction, courtesy of **jwt.io**! Let’s take a look:

### What is JSON Web Token?

JSON Web Token (JWT) is an open standard (RFC 7519) that defines a compact and self-contained way for securely transmitting information between parties as a JSON object. This information can be verified and trusted because it is digitally signed. JWTs can be signed using a secret (with the HMAC algorithm) or a public/private key pair using RSA.

Let's explain some concepts of this definition further.

**Compact**: Because of their smaller size, JWTs can be sent through a URL, POST parameter, or inside an HTTP header. Additionally, the smaller size means transmission is fast.

**Self-contained**: The payload contains all the required information about the user, avoiding the need to query the database more than once.

### When should you use JSON Web Tokens?

Here are some scenarios where JSON Web Tokens are useful:

**Authentication**: This is the most common scenario for using JWT. Once the user is logged in, each subsequent request will include the JWT, allowing the user to access routes, services, and resources that are permitted with that token. Single Sign On is a feature that widely uses JWT nowadays, because of its small overhead and its ability to be easily used across different domains.

**Information Exchange**: JSON Web Tokens are a good way of securely transmitting information between parties. Because JWTs can be signed—for example, using public/private key pairs—you can be sure the senders are who they say they are. Additionally, as the signature is calculated using the header and the payload, you can also verify that the content hasn't been tampered with.

### What is the JSON Web Token structure?

JSON Web Tokens consist of three parts separated by dots **(.)**, which are:

1. Header
2. Payload
3. Signature

Therefore, a JWT typically looks like the following.

`xxxxx`.`yyyyy`.`zzzzz`

Let's break down the different parts.

**Header**

The header typically consists of two parts: the type of the token, which is JWT, and the hashing algorithm being used, such as HMAC SHA256 or RSA.

For example:

```json
{
  "alg": "HS256",
  "typ": "JWT"
}
```

Then, this JSON is Base64Url encoded to form the first part of the JWT.

**Payload**

The second part of the token is the payload, which contains the claims. Claims are statements about an entity (typically, the user) and additional metadata. There are three types of claims: reserved, public, and private claims.

- **Reserved claims**: These are a set of predefined claims which are not mandatory but recommended, to provide a set of useful, interoperable claims. Some of them are: iss (issuer), exp (expiration time), sub (subject), aud (audience), and others.

> Notice that the claim names are only three characters long as JWT is meant to be compact.

- **Public claims**: These can be defined at will by those using JWTs. But to avoid collisions they should be defined in the IANA JSON Web Token Registry or be defined as a URI that contains a collision resistant namespace.

- **Private claims**: These are the custom claims created to share information between parties that agree on using them.

An example of payload could be:

```json
{
  "sub": "1234567890",
  "name": "John Doe",
  "admin": true
}
```

The payload is then Base64Url encoded to form the second part of the JSON Web Token.

**Signature**

To create the signature part you have to take the encoded header, the encoded payload, a secret, the algorithm specified in the header, and sign that.

For example if you want to use the HMAC SHA256 algorithm, the signature will be created in the following way:

```
HMACSHA256(
  base64UrlEncode(header) + "." +
  base64UrlEncode(payload),
  secret)
```

The signature is used to verify that the sender of the JWT is who it says it is and to ensure that the message wasn't changed along the way.
Putting all together

The output is three Base64 strings separated by dots that can be easily passed in HTML and HTTP environments, while being more compact when compared to XML-based standards such as SAML.

The following shows a JWT that has the previous header and payload encoded, and it is signed with a secret. Encoded JWT

![](https://camo.githubusercontent.com/a56953523c443d6a97204adc5e39b4b8c195b453/68747470733a2f2f63646e2e61757468302e636f6d2f636f6e74656e742f6a77742f656e636f6465642d6a7774332e706e67)

### How do JSON Web Tokens work?

In authentication, when the user successfully logs in using their credentials, a JSON Web Token will be returned and must be saved locally (typically in local storage, but cookies can be also used), instead of the traditional approach of creating a session in the server and returning a cookie.

Whenever the user wants to access a protected route or resource, the user agent should send the JWT, typically in the Authorization header using the Bearer schema. The content of the header should look like the following:

`Authorization: Bearer <token>`

This is a stateless authentication mechanism as the user state is never saved in server memory. The server's protected routes will check for a valid JWT in the Authorization header, and if it's present, the user will be allowed to access protected resources. As JWTs are self-contained, all the necessary information is there, reducing the need to query the database multiple times.

This allows you to fully rely on data APIs that are stateless and even make requests to downstream services. It doesn't matter which domains are serving your APIs, so Cross-Origin Resource Sharing (CORS) won't be an issue as it doesn't use cookies.

The following diagram shows this process:

![](https://camo.githubusercontent.com/5871e9f0234542cd89bab9b9c100b20c9eb5b789/68747470733a2f2f63646e2e61757468302e636f6d2f636f6e74656e742f6a77742f6a77742d6469616772616d2e706e67) 

## JWT authentication summary

Token based authentication schema's became immensely popular in recent times, as they provide important benefits when compared to sessions/cookies:

- CORS
- No need for CSRF protection
- Better integration with mobile
- Reduced load on authorization server
- No need for distributed session store

Some trade-offs have to be made with this approach:

- More vulnerable to XSS attacks
- Access token can contain outdated authorization claims (e.g when some of the user privileges are revoked)
- Access tokens can grow in size in case of increased number of claims
- File download API can be tricky to implement
- True statelessness and revocation are mutually exclusive

That last trade-off is the one this project takes a position on: the access token is fully stateless and cannot be revoked, so it is kept short-lived, while the **refresh token is stateful and revocable**. Statelessness is preserved where it matters for throughput — ordinary API requests hit no database for authentication — and given up only on the comparatively rare refresh call. See [Refresh token design](#refresh-token-design).

**JWT Authentication flow is very simple**

1. User obtains Refresh and Access tokens by providing credentials to the Authorization server
2. User sends Access token with each request to access protected API resource
3. Access token is signed and contains user identity (e.g. user id) and authorization claims.

It's important to note that authorization claims will be included with the Access token. Why is this important? Well, let's say that authorization claims (e.g user privileges in the database) are changed during the life time of Access token. Those changes will not become effective until new Access token is issued. In most cases this is not big issue, because Access tokens are short-lived. Otherwise go with the opaque token pattern.

## File structure

```
node-jwt/
 │
 ├── src/
 │   ├── config/
 │   │   └── properties.js          # configuration: JWT secret, token lifetimes, HTTP port
 │   │
 │   ├── controller/
 │   │   ├── errorController.js     # the /error endpoint the container dispatched to
 │   │   └── userController.js      # the /users routes
 │   │
 │   ├── dto/
 │   │   ├── authResponseDTO.js
 │   │   ├── refreshRequestDTO.js
 │   │   ├── userDataDTO.js
 │   │   ├── userResponseDTO.js
 │   │   └── validation.js          # the constraints the request bodies are validated against
 │   │
 │   ├── exception/
 │   │   ├── customException.js
 │   │   ├── dataIntegrityViolationError.js
 │   │   ├── globalExceptionHandler.js
 │   │   └── webExceptions.js
 │   │
 │   ├── model/
 │   │   ├── appUser.js
 │   │   ├── appUserRole.js
 │   │   └── refreshToken.js
 │   │
 │   ├── openapi/
 │   │   ├── apiDocs.js             # the generated OpenAPI document
 │   │   ├── openApiConfig.js       # info block and bearerAuth security scheme
 │   │   ├── serialize.js           # JSON and YAML rendering of the document
 │   │   └── swaggerResources.js    # /v3/api-docs, /swagger-ui.html and the Swagger UI assets
 │   │
 │   ├── repository/
 │   │   ├── refreshTokenRepository.js
 │   │   └── userRepository.js
 │   │
 │   ├── security/
 │   │   ├── jwtTokenFilter.js
 │   │   ├── jwtTokenProvider.js
 │   │   ├── myUserDetails.js
 │   │   ├── passwordEncoder.js
 │   │   └── webSecurityConfig.js   # which routes are public and which role each one needs
 │   │
 │   ├── service/
 │   │   ├── refreshTokenService.js
 │   │   └── userService.js
 │   │
 │   ├── web/
 │   │   ├── dispatcher.js          # routing, argument binding, content negotiation
 │   │   ├── json.js                # JSON reading/binding
 │   │   ├── mediaType.js
 │   │   ├── pathPattern.js
 │   │   ├── requestPath.js         # request target parsing and validation
 │   │   └── servletResponse.js     # response headers and error responses
 │   │
 │   ├── app.js                     # wiring: beans, filter chain, HTTP server
 │   ├── logging.js
 │   └── main.js                    # entry point
 │
 ├── test/
 │   └── userController.test.js
 │
 ├── .github/workflows/ci.yml
 ├── .gitignore
 ├── .npmrc
 ├── Dockerfile
 ├── LICENSE
 ├── README.md
 ├── package.json
 └── package-lock.json
```

## Architecture overview

This is a REST API using the **access token + refresh token** pattern. Signin returns a pair:

- a short-lived **access token** — a stateless JWT sent as `Authorization: Bearer <token>` on every request;
- a long-lived **refresh token** — an opaque random string, stored server-side, used only to obtain a new access token.

The endpoints `/users/signin`, `/users/signup`, `/users/refresh` and `/users/logout` are public; all other endpoints require a valid access token. The roles `ROLE_ADMIN` and `ROLE_CLIENT` are enforced per route.

```mermaid
sequenceDiagram
  participant Client
  participant Filter as jwtTokenFilter
  participant Provider as jwtTokenProvider
  participant Controller
  participant Service
  participant Refresh as refreshTokenService

  Note over Client,Refresh: Signin (no token)
  Client->>Controller: POST /users/signin
  Controller->>Service: signin(username, password)
  Service->>Refresh: issue(username)
  Refresh->>Service: opaque refresh token (hash stored)
  Service->>Client: accessToken + refreshToken

  Note over Client,Service: Protected request
  Client->>Filter: GET /users/me + Bearer JWT
  Filter->>Provider: resolveToken, validateToken
  Provider->>Provider: getAuthentication (load user)
  Filter->>Controller: authentication set, request continues
  Controller->>Service: whoami(request)
  Service->>Client: user data

  Note over Client,Refresh: Access token expired
  Client->>Controller: POST /users/refresh {refreshToken}
  Controller->>Service: refresh(refreshToken)
  Service->>Refresh: rotate(refreshToken)
  Refresh->>Refresh: verify, revoke old, issue new
  Service->>Client: new accessToken + refreshToken
```

### API

| Method | Path | Who may call it |
|--------|------|-----------------|
| `POST` | `/users/signin` | anyone |
| `POST` | `/users/signup` | anyone |
| `POST` | `/users/refresh` | anyone |
| `POST` | `/users/logout` | anyone |
| `GET`  | `/users/me` | an authenticated `ROLE_ADMIN` or `ROLE_CLIENT` |
| `GET`  | `/users/{username}` | an authenticated `ROLE_ADMIN` |
| `DELETE` | `/users/{username}` | an authenticated `ROLE_ADMIN` |
| `GET`  | `/v3/api-docs` | anyone |
| `GET`  | `/v3/api-docs.yaml` | any authenticated user |
| `GET`  | `/swagger-ui.html`, `/swagger-ui/**` | anyone |

### JWT flow in this project

1. **Obtain tokens:** Send `POST /users/signin` with `username` and `password` (query or form parameters). The response is a JSON object with `accessToken`, `refreshToken`, `tokenType` and `expiresIn`.
2. **Call protected APIs:** Send the access token in the header: `Authorization: Bearer <accessToken>`.
3. **Filter chain:** `jwtTokenFilter` reads the header, verifies the token through `jwtTokenProvider`, loads the user through `myUserDetails` and attaches the authentication to the request.
4. **Authorization:** Each route declares the roles it needs, so only users holding one of them get through.
5. **Renew:** When the access token expires (401), send `POST /users/refresh` with the refresh token. No access token is required — that endpoint is deliberately outside the token filter, since the whole point is that it works once the access token is dead.
6. **Sign out:** `POST /users/logout` revokes the refresh token.

Core modules: `jwtTokenFilter`, `jwtTokenProvider`, `refreshTokenService`, `myUserDetails`, `webSecurityConfig` and `openApiConfig`.

### Refresh token design

The access token stays stateless — no store lookup on ordinary requests. Revocability is confined to the refresh token, which is checked against the store each time it is used. Three properties are worth calling out:

- **Opaque, not a JWT.** Refresh tokens are 256 bits from the platform CSPRNG (`crypto.randomBytes`), Base64url-encoded. They carry no claims; their only meaning is the record they point at, which is what makes them revocable.
- **Hashed at rest.** Only the SHA-256 hash is stored (`RefreshToken.tokenHash`), so a store leak does not hand out usable tokens — the same reasoning as password hashing.
- **Single-use, with reuse detection.** Every refresh consumes the presented token and returns a replacement. If a token that was already consumed is presented again, that means two parties hold it — the legitimate client and someone who copied it — so **every** refresh token for that user is revoked and the request is rejected. The user must sign in again; the thief is locked out too.

Tuning the two lifetimes is the main knob: a short `JWT_EXPIRE_MS` narrows the window in which a stolen access token is useful (it cannot be revoked before it expires), at the cost of more refresh round trips.

## Implementation details

### Data store

Users and refresh tokens live in an in-memory store (`src/repository`), which starts empty on every start except for the two demo accounts created at startup. Ids are handed out by a per-table counter the way an identity column would: an insert rejected by a uniqueness constraint still consumes its id.

Swapping in a real database means replacing those two repositories; nothing above them depends on how they store their records.

### Core code

1. `jwtTokenFilter` — authenticates a request from its access token
2. `jwtTokenProvider` — creates and verifies HMAC-SHA256 tokens
3. `refreshTokenService` — issue / rotate / revoke
4. `myUserDetails` — loads the user behind a username
5. `webSecurityConfig` — which routes are public, which roles a route needs
6. `openApiConfig` — the hand-written part of the OpenAPI document

**jwtTokenFilter**

The filter runs for every request except the unauthenticated endpoints: `/users/signin`, `/users/signup`, `/users/refresh` and `/users/logout`. Those are skipped rather than merely being public, because a client refreshing an expired session usually still has the stale `Authorization` header attached — and the filter rejects invalid tokens outright, which would make refreshing impossible exactly when it is needed.

This filter has the following responsibilities:

1. Check for an access token in the `Authorization` header. If one is found, delegate verification to `jwtTokenProvider`; a token that cannot be accepted ends the request with a 401
2. Attach the resulting authentication to the request, so the routes can check the roles it carries

```js
const token = jwtTokenProvider.resolveToken(request);
if (token !== null && jwtTokenProvider.validateToken(token)) {
  return jwtTokenProvider.getAuthentication(token);
}
return null;
```

**jwtTokenProvider**

The provider has the following responsibilities:

1. Verify the access token's signature
2. Extract the identity from the token and use it to load the user
3. Reject a token that is malformed, expired, compressed with an unknown algorithm or not signed with the expected key and algorithm

The signing key is the SHA-256 digest of the configured secret, so any secret length yields a key strong enough for `HS256`.

**refreshTokenService**

Owns the lifecycle of refresh tokens:

1. `issue(username)` — generates an opaque token, stores its SHA-256 hash with an expiry, returns the raw value (which is never persisted)
2. `rotate(rawToken)` — validates the token, revokes it and issues a replacement; reusing an already-consumed token revokes every token for that user
3. `revoke(rawToken)` — used by logout; idempotent, so unknown tokens are silently accepted
4. `deleteAllForUser(username)` — cleanup when an account is deleted

Note that reuse detection revokes the user's tokens and *then* rejects the request: the revocation is kept, otherwise the stolen tokens would stay usable.

**myUserDetails**

Looks a user up by username for both the token filter and the sign-in flow, and reports a missing user as such — sign-in turns that into the same answer as a wrong password, so the endpoint does not tell an attacker which usernames exist.

**webSecurityConfig**

Holds the two authorization rules of the service: the set of public routes, and the role check each protected route applies. Requests without a valid access token get a 403 from the entry point; passwords are hashed with bcrypt at a cost of 12.

```js
const PERMIT_ALL_PATTERNS = [
  '/users/signin',
  '/users/signup',
  '/users/refresh',
  '/users/logout',
  '/h2-console/**',
  '/v3/api-docs/**',
  '/swagger-ui/**',
  '/swagger-ui.html',
].map(compilePathPattern);
```

## Quick start

### Configuration

For **production**, set the JWT secret via environment variables. The default `secret-key` is for local development only and must not be used in production.

| Variable | Description | Default |
|----------|--------------|---------|
| `JWT_SECRET` | Secret key used to sign JWT tokens. Use a long, random value (e.g. 256+ bits). | `secret-key` (dev only) |
| `JWT_EXPIRE_MS` | Access token validity in milliseconds. Keep it short — an access token cannot be revoked before it expires. | `300000` (5 minutes) |
| `JWT_REFRESH_EXPIRE_MS` | Refresh token validity in milliseconds. Determines how long a client can stay signed in without re-entering credentials. | `604800000` (7 days) |
| `SERVER_PORT` | Port the HTTP server listens on. | `8080` |

Each of them can also be set under its canonical property name — `SECURITY_JWT_TOKEN_SECRET_KEY`, `SECURITY_JWT_TOKEN_EXPIRE_LENGTH`, `SECURITY_JWT_REFRESH_TOKEN_EXPIRE_LENGTH` — which takes precedence over the short form. A value that is not a number stops the service from starting.

Example: `export JWT_SECRET=your-secure-random-secret` before running the application.

**Quick start:** After running the app, two demo users exist (created idempotently on startup if missing): `admin` / `admin123456` and `client` / `client123456`. The store is in memory, so everything but those two accounts is gone after a restart.

**Docker:** Build and run with `docker build -t node-jwt .` then `docker run -p 8080:8080 node-jwt`. For production, pass `-e JWT_SECRET=your-secret`.

### Setup

1. Install **Node.js 24 or newer**

2. Fork this repository and clone it

```
$ git clone https://github.com/<your-user>/spring-boot-jwt
```

3. Navigate into the folder

```
$ cd spring-boot-jwt
```

4. Install dependencies

```
$ npm ci
```

5. Run the project

```
$ npm start
```

6. Open **Swagger UI**: **`http://localhost:8080/swagger-ui.html`** (redirects to `/swagger-ui/index.html`). OpenAPI JSON: **`http://localhost:8080/v3/api-docs`**. Click **Authorize**, select the scheme **`bearerAuth`**, and enter `Bearer <your_jwt>`. The default port is **8080**.

7. Make a GET request to `/users/me` to check you're not authenticated. You should receive a `403` since you haven't set your valid JWT token yet

```
$ curl -X GET http://localhost:8080/users/me
```

8. Make a POST request to `/users/signin` with the default admin user we programmatically created to get a token pair

```
$ curl -X POST 'http://localhost:8080/users/signin?username=admin&password=admin123456'
```

```json
{
  "accessToken": "eyJhbGciOiJIUzI1NiJ9...",
  "refreshToken": "7-prsdY5Dcpup-zgr9tUiDAAPvqmpcvIm4vwSbdNFmg",
  "tokenType": "Bearer",
  "expiresIn": 300
}
```

To **sign up** a new user (also returns a token pair):

```
$ curl -X POST http://localhost:8080/users/signup -H "Content-Type: application/json" -d '{"username":"newuser","email":"new@example.com","password":"password8","appUserRoles":["ROLE_CLIENT"]}'
```

9. Add the access token as a header parameter and make the initial GET request to `/users/me` again

```
$ curl -X GET http://localhost:8080/users/me -H 'Authorization: Bearer <ACCESS_TOKEN>'
```

10. And that's it, congrats! You should get a similar response to this one, meaning that you're now authenticated

```json
{
  "id": 1,
  "username": "admin",
  "email": "admin@email.com",
  "appUserRoles": [
    "ROLE_ADMIN"
  ]
}
```

11. After `expiresIn` seconds the access token stops working and `/users/me` returns `401`. Exchange the refresh token for a fresh pair — note that no `Authorization` header is needed

```
$ curl -X POST http://localhost:8080/users/refresh -H "Content-Type: application/json" -d '{"refreshToken":"<REFRESH_TOKEN>"}'
```

The response has the same shape as signin. **The refresh token you just sent is now dead** — store the new one and use it for the next refresh. Replaying the old one returns `401` and revokes every refresh token for that user (see [Refresh token design](#refresh-token-design)).

12. To sign out, revoke the refresh token

```
$ curl -X POST http://localhost:8080/users/logout -H "Content-Type: application/json" -d '{"refreshToken":"<REFRESH_TOKEN>"}'
```

Returns `204 No Content`. The matching access token remains valid until it expires — that is the inherent trade-off of stateless access tokens, and the reason to keep `JWT_EXPIRE_MS` short.

## Testing

Run the suite with:

```bash
$ npm test
```

The tests use the built-in test runner, start the application on an ephemeral port and drive it over HTTP.

`test/userController.test.js` covers signin/signup, the role-protected endpoints, and the refresh flow end to end: rotation on every refresh, rejection of a replayed token, revocation of the whole token family after reuse is detected, logout, and the case that matters most — refreshing while the `Authorization` header carries a dead access token.

## Version notes

This project targets **Node.js 24**, ES modules, and the platform's own HTTP server and crypto primitives. The only runtime dependencies are `bcryptjs`, for password hashing, and `swagger-ui-dist`, for the documentation UI. Authentication uses short-lived JWT access tokens paired with rotating, revocable refresh tokens.

## Breaking changes

If you are updating an existing fork, the auth endpoints changed shape:

| Before | Now |
|--------|-----|
| `POST /users/signin` returned the JWT as a bare string | Returns JSON: `{accessToken, refreshToken, tokenType, expiresIn}` |
| `POST /users/signup` returned the JWT as a bare string | Returns the same JSON token pair |
| `GET /users/refresh` required a **valid** access token and returned a new one | Replaced by `POST /users/refresh`, which takes `{"refreshToken": "..."}` and requires no access token |
| — | New `POST /users/logout` revokes a refresh token |

The old `GET /users/refresh` was a sliding-session endpoint: because it required a valid access token, it only worked while that token was still valid, and stopped working at exactly the moment a client needs to renew. It has been removed rather than kept alongside the new endpoint.

Clients need two changes: parse the signin response as JSON, and store the refresh token, replacing it after each refresh (tokens are single-use).

## Migration from the Spring Boot version

This service used to run on Java 17 and Spring Boot 3.5 (Spring Security, Spring Data JPA over an in-memory H2 database, springdoc-openapi, JJWT). It now runs on Node.js, and the HTTP API is unchanged — the same paths, the same token format and lifetimes, the same validation rules and the same status codes.

What changed for a developer working on it:

| Then | Now |
|------|-----|
| `mvn install`, `mvn spring-boot:run`, `./mvnw test` | `npm ci`, `npm start`, `npm test` |
| JPA entities and repositories over H2 | the in-memory repositories in `src/repository` |
| Spring Security filter chain and `@PreAuthorize` | `src/security` plus the role list each route declares |
| Bean validation annotations on the DTOs | the constraints in `src/dto/validation.js` |
| springdoc generating the OpenAPI document by reflection | the document in `src/openapi/apiDocs.js` |
| The H2 web console at `/h2-console` | gone; the store has no console. The route stays public, as it was |

## Contribution

- Report issues
- Open pull request with improvements
- Spread the word
- Reach out to me directly at <mauriurraco@gmail.com>

## License

Released under the [MIT License](LICENSE).

## Support

If this project helped you, consider buying me a coffee ☕️

[![ko-fi](https://ko-fi.com/img/githubbutton_sm.svg)](https://ko-fi.com/murraco)
