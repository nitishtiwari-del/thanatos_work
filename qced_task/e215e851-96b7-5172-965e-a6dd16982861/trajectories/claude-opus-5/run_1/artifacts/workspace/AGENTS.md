# Repository notes

TypeScript REST API on **Express 4** + **TypeORM** (MySQL/MariaDB) with JWT auth, CASL
policies, an MCP gateway/transport and a self-hosted OpenAPI surface.

## Layout

| Path                 | Role                                                                     |
| -------------------- | ------------------------------------------------------------------------ |
| `src/main.ts`        | Bootstrap: config → logger → data source → app → `listen`, plus shutdown |
| `src/app.ts`         | Composition root: builds services, wires routers, orders the middleware  |
| `src/http/`          | Framework-level middleware (see below)                                   |
| `src/openapi/`       | OpenAPI document assembly + the Swagger UI templates and routes          |
| `src/config/`        | `.env` + environment loading, validated with joi                         |
| `src/logging/`       | Winston logger factory                                                   |
| `src/database/`      | TypeORM data source factory                                              |
| `src/<feature>/`     | Controller, service, DTOs, `*.routes.ts` and `*.openapi.ts` per feature  |
| `src/testing/`       | Shared test helpers (silent logger, in-memory repositories)              |

## Invariants that are part of the API contract

- **Middleware order** (`src/app.ts`): URL sanitiser → CORS → security headers →
  per-route (rate limit, body parser) → 404 → error handler. CORS deliberately runs
  before helmet so preflights carry only the CORS headers.
- **Header buffering** (`src/http/reply.ts`): application headers are buffered and only
  flushed by `send`/`sendJson`/`writeHead`. Handlers that take over the socket (the MCP
  Streamable HTTP transport) therefore answer without CORS/rate-limit/content headers,
  while the eagerly written security headers are still present and come first.
- **Per-route middleware**: rate limiting and body parsing are attached per route via
  `withPipeline`, never globally. URLs that do not resolve to a route must not consume
  request budget or report `x-ratelimit-*`; their payload is still parsed (so a broken
  payload is reported as such) by the 404 chain.
- **Express settings**: `x-powered-by` and `etag` disabled, strict and case-sensitive
  routing enabled, flat query parser (`src/http/query-parser.ts`, repeated keys become
  arrays, no bracket expansion).
- **Error envelopes**: `HttpException` subclasses render `{ message, error, statusCode }`
  (or `{ message, statusCode }` when no message is supplied); `StatusCodeError` renders
  `{ statusCode, message }`.
- **Keep-alive**: `server.keepAliveTimeout` is 72 s, which is what the `Keep-Alive`
  response header advertises.
- `/api/v1/users/` resolves to a lookup for the empty username, which is why the
  per-username routes use a pattern instead of a named parameter.

## Known, intentionally preserved defects

These are long-standing behaviours clients depend on; the tests pin them.

- `CaslFactory.createForUser` declares a conditional rule but builds the ability without
  a conditions matcher, so it always throws. `DELETE /api/v1/users/:username` therefore
  answers `500` for every authenticated caller.
- `PATCH /api/v1/users` answers `500` for an existing user: the password column is not
  selected, so TypeORM's change detection feeds `undefined` to the password transformer.
- `GET /api/v1/mcp/resource` with an unknown URI answers `500`.
- `POST /api/v1/mcp/invoke` without a payload answers `500`.
- The OpenAPI document advertises `search` on `/api/v1/mcp/transport` but not `trace`,
  while the route answers on `trace` and not on `search`.

## Working on this repo

```bash
npm ci            # offline, from the local npm cache
npm run build     # rimraf dist && tsc -p tsconfig.build.json
npm test          # jest, unit + pipeline integration tests over a real socket
npm run start:prod
```

`npm run lint` does not run: ESLint 9 no longer reads the
`.eslintrc.json` this repo ships (a pre-existing issue). Formatting is enforced with `npm run format`
(Prettier, 80 columns, single quotes, trailing commas).

Required environment variables are documented in `.env.example`; `WEBTOKEN_ENCRYPTION_KEY`
is the only one without a default.
