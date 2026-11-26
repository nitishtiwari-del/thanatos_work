# truth.md - nest-rest-typeorm-boilerplate, NestJS 11 on Fastify 5 to Express 4

## Provenance

This is the private golden-trajectory projection for bundle `e215e851-96b7-5172-965e-a6dd16982861`, the NestJS 11 (`@nestjs/platform-fastify`, Fastify 5) to Express 4 port of `msanvarov/nest-rest-typeorm-boilerplate` (`https://github.com/msanvarov/nest-rest-typeorm-boilerplate`, MIT) from base commit `c528b47f91583a0017a8b388dfde405d700799fc` to reference commit `bd60ce6713462ef56fdbf27a945f5fead13beaff`, under evaluation version `nest-fastify-express-differential-2026-10-23`. It is derived from frozen bundle bytes alone: `instruction.md`, `task.toml`, `tests/config.json`, `tests/test_outputs.py`, `tests/judge.toml`, `tests/reward.toml`, `tests/test.sh`, `tests/Dockerfile` and `solution/fix.patch` (Harbor 0.24.0 / harbor-rewardkit 0.2.3 layout). It records the reference route through the task and the checker identifier each step discharges. The reference commit `bd60ce6713462ef56fdbf27a945f5fead13beaff` is `base_commit` plus `solution/fix.patch` as one commit whose only parent is `base_commit` (author and committer Priyanshu Shroti <priyanshu.shroti@ethara.ai>, dated 2026-10-23T12:00:00+05:30, message "Migrated from NestJS 11 on Fastify 5 to Express 4"), published on the Zahgon fork as the head of `master` of `https://github.com/Zahgon/nest-rest-typeorm-boilerplate`, where it supersedes the fork's earlier migration commit.

`solution/fix.patch` applies to `base_commit` and touches 49 paths: it deletes `nest-cli.json`, `src/auth/public.decorator.ts` and `src/casl/check-policies.decorator.ts`; adds the hand-wired platform layer under `src/common/` (`config.service.ts`, `http-exception.ts`, `logger.ts`, `platform.ts`, `swagger.ts`, `swagger-document.ts`, `swagger-ui-init.ts`, `swagger-ui.html.ts`, `validation.middleware.ts`) and the tests `src/app.module.test.ts`, `src/common/swagger.test.ts` and `src/quirks.test.ts`; and modifies `package.json`, `package-lock.json`, `README.md`, `.vscode/settings.json`, `src/main.ts`, `src/app.module.ts` and the auth, CASL, users and MCP modules. `config['source_provenance'].adaptations` records that the reference migration was completed for wire parity; the completions this file relies on, all present in fix.patch, are:

- `src/main.ts`: `KEEP_ALIVE_TIMEOUT_MS = 72_000` assigned to `server.keepAliveTimeout`, so every answer announces a 72-second keep-alive as Fastify's did, and the rest of Fastify's default server timeouts kept explicitly (`server.requestTimeout = 0` and `server.setTimeout(0)`: no whole-request or connection deadline; headers keep Node's 60-second limit); a failed `bootstrap()` is logged through the lifecycle logger and exits with status 1;
- `src/common/platform.ts` `decodeRequestPath`: paths are percent-decoded before routing with reserved escapes kept (`%25` decoded once), and an undecodable path gets the bare router 400 (`FST_ERR_BAD_URL`, quoting the path) before any other middleware runs;
- `src/app.module.ts`: `strict routing` and `case sensitive routing` enabled; the username routes registered on both `/api/v1/users/:username` and `/api/v1/users/`, so an empty segment reaches the GET and DELETE handlers; an `app.param('username', ...)` callback that skips the route when the decoded value exceeds `MAX_PARAM_LENGTH` (100);
- `parseBody` and `parseUnroutedBody` (`bodyParser`) rebuilt on the Fastify content-type rules: GET and HEAD bodies are never read; a payload without a media type, or with a media type outside `PARSEABLE_MEDIA_TYPES`, is 415 `Unsupported Media Type` on routed requests and ignored on unrouted ones; parameters such as the charset are ignored; an empty JSON body, malformed JSON and JSON carrying `__proto__` or a `constructor` with a `prototype` are 400 with the Fastify sentences; payloads above `BODY_LIMIT` (1048576 bytes) are 413; both raise `ContentParserException`, which `errorHandler` answers with `connection: close`; form bodies are decoded flat by `querystring.parse`; a request without a payload leaves the body undefined;
- the preflight 400 (`Invalid Preflight Request`) writes `content-length` itself;
- `src/common/swagger.ts` `setupSwagger`: the YAML document (`yaml.dump` with `skipInvalid` and `noRefs`), the trailing-slash page with `./` asset links, `index.html`, the nested `docs/swagger-ui-init.js`, `<route>/LICENSE` declared as a route that answers a bare `NotFoundException` (the original's `@nestjs/swagger` `SwaggerModule` declares the same route), exact media types without a charset for the page, script and YAML, and every docs route and unknown asset path behind the routed pipeline;
- the MCP transport keeps its own header spelling (`contentTypeCasing` and `allowCrossOrigin` skip `MCP_TRANSPORT_PATH`), and answers the HTTP layer produces for it get the CORS and rate-limit headers (`decorateTransportError`);
- `src/common/http-exception.ts`: `NotFoundException` and `UnauthorizedException` without a message have the bare `{message, statusCode}` envelope;
- production hygiene with no wire effect: `errorHandler` logs an unrecognised error (its stack) through the `ExceptionsHandler` lifecycle logger before answering the generic 500; the body reader `readBody` removes its `data`, `end` and `error` listeners once it settles and lets the rest of an oversized payload drain; `AppContext.close` also closes the Winston logger; the lifecycle `Logger` in `src/common/logger.ts` writes its lines with `process.stdout.write` (no `console.log`, no lint suppression); and the new and changed files follow the repository's Prettier settings (`singleQuote`, `trailingComma: all`, `printWidth: 80`).

This file is private. `tests/Dockerfile` records the original's answers into the root-only `/opt/recorded/original.json` at image build and then removes `/opt/original`, and `tests/test_outputs.py` copies the candidate workspace into a disposable scratch tree owned by the unprivileged `delivery` account, so nothing here reaches the agent under test. No byte of this document may appear on the agent-visible surface, and no value stated here may be restated in `instruction.md`.

The verifier stands in for hidden tests with a differential probe matrix: `config['source_files']` is empty and `config['differential'].probes` holds 282 probes (HTTP requests, plus SQL read-backs of `users` and `user_roles`), each replayed against the delivery and compared with the recorded answer of the original after `normalise()`. The login answer compared with its full header block (`response_headers.login_created`) also names the `expiry_text_length` fold: its body carries the formatted expiry date, whose length changes with the month, day and hour, so its `content-length` value is folded while the header's presence and position are still compared (the recording happens at image build, the delivery is graded later).

## Scope boundary

`config['source_provenance'].adaptations` in `tests/config.json` records two adaptations, and `instruction.md` names four ungraded areas. No step below may contradict them.

- No repository test file is hidden. The behaviour groups are the recorded probe matrix, not ported jest suites, so the repository tests in fix.patch are development aids graded only through the judge.
- The reference migration was completed for wire parity; the completions are listed under Provenance and appear in the steps that need them.
- Not graded, as `instruction.md` states: log output, the production-only static UI mount (`APP_ENV=production`; the verifier runs `APP_ENV=development`), remote MCP servers (`MCP_CLIENT_REMOTES` is empty in `config['differential'].app_env`), and performance.
- Pre-existing defects are graded as the recording of the original exposes them. The patch leaves the TypeORM entities, `PasswordTransformer` and the CASL rules in place, and `src/quirks.test.ts` pins the inherited ones it can reach without a database (HMAC-keyed password digest, `SUDO` as the default role row, the password column unselected by default, every field required on the patch payload). The probes that read them back are `update_writeback_*`, `delete_policies_*` and `jwt_auth_no_id_claim`.

How the agent can observe each graded behaviour: the original is installed and runnable at `/opt/original`, and `/workspace` starts as the same code (`mysqld_safe --user=mysql &`, create the account and database the `DB_*` variables name with `mariadb`, then `npm run build` and `npm run start:prod`; `APP_ENV=development` creates the tables). Every probe is an ordinary HTTP request or a `SELECT` on `users` and `user_roles`, so each expectation can be produced by sending the same request to the original (`curl -i` shows status, header order and body) and reading the same rows. Tokens in the matrix are plain JWTs signed with the configured secret (HS256, plus HS384/HS512, `none` and wrong-secret variants), which the agent can mint for any claim set. The MCP transport probes are ordinary Streamable HTTP requests. Nothing is compared that the original does not emit; `normalise()` folds only the `Date` header, issued-token times (`iat`/`exp`/`nbf` relative to `iat`, signature dropped), the formatted expiry text, the seconds left in the rate-limit window, generated UUIDs, ISO timestamps, the process uptime, and the file time inside static assets' `Last-Modified` and `ETag`. Every group outside `rate_limit` also folds `x-ratelimit-remaining`, so only `rate_limit` compares the counter.

## Deliverable manifest

| id | deliverable | established by | graded through |
| :-- | :-- | :-- | :-- |
| D1 | No `@nestjs/*`, `fastify`, `fastify-plugin`, `@fastify/*` or `nest-winston` package in `package.json` or the lockfile, no source import of them, no `nest-cli.json` | patch modifies `package.json` and `package-lock.json`, deletes `nest-cli.json`, `src/auth/public.decorator.ts` and `src/casl/check-policies.decorator.ts`, rewrites every Nest import under `src/` | red line, precondition for every group |
| D2 | `npm ci` offline, `npm run build` and `npm run start:prod` succeed with the original environment variables, defaults and joi validation | patch modifies the `build` script in `package.json` (`tsc -p tsconfig.build.json` plus `copyfiles`) and `src/main.ts`, adds `src/common/config.service.ts` | precondition, every group |
| D3 | Header set and emission order on every answer class, the 72 s keep-alive, `connection: close` on refused payloads, the bare bad-URL answer | patch modifies `src/main.ts` and `src/app.module.ts`, adds `src/common/platform.ts` (`securityHeaders`, `allowCrossOrigin`, `contentTypeCasing`, `errorHandler`) | `response_headers` |
| D4 | CORS preflights and the non-preflight OPTIONS answer | patch adds `src/common/platform.ts` (`preflight`) | `cors_preflight` |
| D5 | Strict, case-sensitive, decoded routing, the not-found envelope, payload decoding on unrouted requests | patch modifies `src/app.module.ts`, adds `src/common/platform.ts` (`decodeRequestPath`, `notFoundHandler`, `parseUnroutedBody`) | `routing` |
| D6 | Media-type gates, JSON safety, the size limit and their envelopes | patch adds `src/common/platform.ts` (`parseBody`, `BODY_LIMIT`) and `src/common/http-exception.ts` (`ContentParserException`) | `body_parsing` |
| D7 | Validation envelope and order, flat form decoding, text payloads | patch adds `src/common/validation.middleware.ts`, modifies `src/auth/dto/login.dto.ts`, `src/auth/dto/register.dto.ts` and `src/users/dto/patch-user.dto.ts` | `validation` |
| D8 | Login and registration answers, token claims, stored rows | patch modifies `src/auth/auth.service.ts`, `src/auth/auth.controller.ts`, `src/auth/auth.module.ts` and `src/users/users.service.ts` | `accounts` |
| D9 | Bearer authentication, decode-before-auth order, username routes and lookups | patch modifies `src/auth/jwt-auth.guard.ts`, `src/auth/jwt.strategy.ts`, `src/users/users.controller.ts` and `src/app.module.ts` | `auth_users` |
| D10 | Update and delete answers, the delete policy, stored rows | patch modifies `src/casl/policies.guard.ts`, `src/casl/casl.factory.ts`, `src/casl/casl.module.ts`, `src/users/users.service.ts` and `src/users/users.module.ts` | `user_mutations` |
| D11 | Which requests the limiter counts, the advertised budget, the 429 answer | patch adds `src/common/platform.ts` (`createRateLimiter`, `rateLimitHeaders`, `routerPipeline`), modifies `src/app.module.ts` | `rate_limit` |
| D12 | Docs pages, script, JSON and YAML documents, static assets | patch adds `src/common/swagger.ts`, `src/common/swagger-document.ts`, `src/common/swagger-ui-init.ts` and `src/common/swagger-ui.html.ts` | `docs_surface` |
| D13 | MCP JSON gateway answers and failures | patch modifies `src/mcp/mcp.controller.ts`, `src/mcp/mcp-gateway.service.ts`, `src/mcp/mcp-client.service.ts` and `src/mcp/mcp.module.ts` | `mcp_gateway` |
| D14 | MCP Streamable HTTP transport, raw and framework-answered | patch modifies `src/mcp/mcp-server.service.ts` and `src/mcp/mcp.controller.ts`, adds `decorateTransportError` in `src/common/platform.ts` | `mcp_transport` |

Every graded group in the Checker identifier set closes over at least one manifest row, and every manifest row is named by at least one trajectory step.

## Checker identifier set

The `test_outputs` score is `passed_groups / 12`: `tests/test_outputs.py` registers one RewardKit criterion of weight 1 per group in `config['groups']` (`rk.behavior_group(_key, ...)`), so no group may be re-priced. `tests/reward.toml` blends `reward = 0.8 * test_outputs + 0.2 * judge`, where `judge` is the share of the 19 binary `tests/judge.toml` criteria (IF-01..IF-04, CQ-01..CQ-07, P-01..P-08) answered yes. A group passes only when every probe in its `tests` list reproduces the recorded answer byte for byte after `normalise()` and the probe's `view`/`exclude` selection; one differing probe fails the whole group, and a group earns nothing for the probes it does match. Each group restarts the service on a freshly seeded database, so groups are independent.

| group | methods | trajectory step |
| :-- | --: | :-- |
| `response_headers` | 17 | S3 |
| `cors_preflight` | 11 | S4 |
| `routing` | 21 | S5 |
| `body_parsing` | 23 | S6 |
| `validation` | 25 | S7 |
| `accounts` | 23 | S8 |
| `auth_users` | 46 | S9 |
| `user_mutations` | 25 | S10 |
| `rate_limit` | 24 | S11 |
| `docs_surface` | 19 | S12 |
| `mcp_gateway` | 26 | S13 |
| `mcp_transport` | 22 | S14 |

The twelve probe lists partition `config['test_methods']` exactly: they sum to 282 probes with no probe in two groups and none outside a group. `_probes()` raises a verifier error if the matrix, the group lists and `test_methods` disagree, and `_measure()` raises if the recording does not cover the matrix.

Steps below cite the group names as checker ids. The `judge.toml` criteria (IF-*, CQ-*, P-*) cover only what the groups do not measure (configuration contract, real Express, tests not bent, code quality and process), so nothing is scored twice.

## Preconditions

Every group fails, the whole reward is zero, or the run goes ungraded, before any behavioural comparison runs, if a condition below is unmet. Treat these as gate zero rather than as one group among twelve. The classes are not interchangeable: a red line or an absent migration is a graded zero, a delivery that does not build or start is a behaviour zero with the judge still scored, and an unavailable measurement is a verifier error (no reward).

1. `tests/test.sh` evaluates `config['absent_when']` before RewardKit runs. An empty workspace, a missing `package.json` or `package-lock.json`, a `package.json` declaring `@nestjs/*`, `fastify`, `fastify-plugin`, `@fastify/*` or `nest-winston`, a lockfile with a `node_modules/` entry for any of them, any `.ts`, `.mts`, `.cts`, `.js`, `.mjs` or `.cjs` file outside `node_modules`, `.git`, `dist` and `coverage` importing or requiring any of them, or a present `nest-cli.json` writes `{"reward": 0.0}` and skips the judge. An unchanged repository hits the `package.json` rule.
2. `node`, `npm`, `mariadb` and `mysqld_safe` resolve on `PATH`, `/opt/npm-cache` exists, `/opt/recorded/original.json` exists and covers the probe matrix, and MariaDB starts, bootstraps the `nest` account and resets the database. Otherwise `_measure()` raises and the run is a verifier error, not a score.
3. The delivery is copied without `.git`, `node_modules`, `.npmrc`, `.yarnrc`, `.yarnrc.yml` and `sitecustomize.py` at any depth and without top-level `dist`, `coverage` and `logs`, chowned to `delivery`, and built as `delivery` with `npm ci --offline --ignore-scripts` (retried with `--legacy-peer-deps`) then `npm run build`, within 900 seconds. A failure marks all twelve groups failed (`build_failed`), a behaviour score of 0 with the judge still counted.
4. Per group, database `nest` is dropped and recreated from `seed_sql` (the original's `users` and `user_roles` tables, five users with fixed ids and their role rows: `SUDO`, `DEFAULT`, both, none, `SUDO`), then `npm run --silent start:prod` is started as `delivery` with `APP_ENV=development`, `PORT=18080`, the `WEBTOKEN_*`, `DB_*` and `MCP_*` variables, and must accept connections on port 18080 within 120 seconds. A service that does not start fails that group's probes only.
5. With the judge on, `tests/test.sh` writes the judge evidence `/tmp/judge/changes.diff` from `/opt/original` to the delivery without `.git`, `node_modules`, `dist`, `coverage`, root lockfiles (`package-lock.json`, `yarn.lock`, `pnpm-lock.yaml`), `.nyc_output`, the top-level `logs` directory, `*.log` and `*.tsbuildinfo` files; the red-line rules still read `package-lock.json` in the workspace. If that file is over 1 MiB (1048576 bytes), past which rewardkit 0.2.3 would hand the judge `[skipped: file too large]`, test.sh prints `verifier fault: judge evidence changes.diff is <n> bytes, over rewardkit's 1 MiB limit` to `verifier-output.txt` and exits non-zero without `reward.json`: a verifier error, never a blind grade. The gold's evidence is about 142 kB.

## Golden trajectory

### S1 - Keep the configuration and start contract

Keep TypeScript and every variable `.env.example` names. Move the joi schema from the Nest `ConfigModule` into `configValidationSchema` in `src/common/config.service.ts`, with the same defaults and the same fatal validation, read through `ConfigService.get`. Replace `nest build` with `rimraf dist && tsc -p tsconfig.build.json && copyfiles -a -u 1 "src/assets/**/*" dist` in `package.json`, keep `start:prod` as `node dist/main.js`, and rewrite `src/main.ts` to build the app through `AppModule.create()` and listen on `PORT` (default 3333) on `0.0.0.0`.

- Established state: a delivery the verifier can install offline, build and start on port 18080 with the original environment.
- Drift survived: dropping joi for plain `process.env` reads looks like a harmless simplification, but it loses the defaults and the startup failure the original enforces, and a build script that leaves `dist/main.js` elsewhere fails every group through the start precondition rather than through any comparison.
- Satisfies: preconditions for all twelve groups; D2.

### S2 - Replace the dependency set

Drop every `@nestjs/*`, `fastify`, `@fastify/*` and `nest-winston` package and `rxjs` from `package.json`; add `express` (pinned `4.22.2`), `express-rate-limit`, `helmet`, `jsonwebtoken`, `swagger-ui-dist`, `js-yaml`, `dotenv`, the matching `@types/*` packages, `copyfiles` and `nodemon`; regenerate `package-lock.json` offline; delete `nest-cli.json`, `src/auth/public.decorator.ts` and `src/casl/check-policies.decorator.ts`. Replace every Nest import with the local modules: `src/common/http-exception.ts` for the exception classes, `src/common/logger.ts` (`createLogger` over `winston`) for logging, and plain classes in `src/auth/auth.module.ts`, `src/users/users.module.ts`, `src/casl/casl.module.ts` and `src/mcp/mcp.module.ts` wired by `AppModule.create` in `src/app.module.ts`.

- Established state: a tree with no NestJS or Fastify package, lockfile entry or import, which clears every `absent_when` rule.
- Drift survived: keeping `@nestjs/common` for its exception classes, or leaving `nest-cli.json` because nothing reads it, is the easy partial port, and either one zeroes the whole reward including the judge.
- Satisfies: red line and preconditions for all twelve groups; D1.

### S3 - Reproduce the response framing

Register `decodeRequestPath`, `contentTypeCasing`, `preflight`, `securityHeaders` and `allowCrossOrigin` in that order in `src/app.module.ts`, disable `x-powered-by` and `etag`, spell out the helmet CSP with `useDefaults: false` in the original directive order, emit the rate-limit headers only on routed answers through `routerPipeline`, set the 72-second keep-alive in `src/main.ts`, and let `errorHandler` add `connection: close` for `ContentParserException`.

- Established state: every answer class (success, 404, 400, 401, 403, 415, 413, 500, HEAD, docs, bad URL) carries the original's header set in the original's emission order.
- Drift survived: helmet's defaults produce a valid CSP in a different directive order, and Node's default 5-second keep-alive produces a valid `Keep-Alive` header with a different value; both look correct and both differ byte for byte from the recording.
- Satisfies: `response_headers`; D3.

### S4 - Answer CORS preflights first

Answer an `OPTIONS` request with `Origin` and `Access-Control-Request-Method` as `204` with `access-control-allow-origin: *`, `access-control-allow-methods: GET,HEAD,POST`, `vary: Access-Control-Request-Headers` and the echoed request headers, and any other `OPTIONS` request as `400 Invalid Preflight Request` in `text/plain`, before security headers or the limiter run (`preflight` in `src/common/platform.ts`).

- Established state: one preflight answer for routed, unrouted, docs and transport paths alike, with no other decoration.
- Drift survived: the `cors` middleware is the obvious Express choice and it answers preflights with its own method list, status and no 400 for malformed preflights, so every well-formed probe passes on status alone and fails on headers.
- Satisfies: `cors_preflight`; D4.

### S5 - Route on the decoded path strictly

Enable `strict routing` and `case sensitive routing`, decode the path in `decodeRequestPath` before routing while keeping reserved escapes encoded, refuse undecodable paths with the bare `FST_ERR_BAD_URL` 400, and after the routes run `parseUnroutedBody` then `notFoundHandler` (`Cannot <METHOD> <url>` with `error: Not Found`).

- Established state: trailing slashes, letter case, doubled slashes and encoded letters resolve exactly as the Fastify router resolved them, and unrouted requests still decode and refuse bad payloads before the 404.
- Drift survived: Express's default routing folds trailing slashes and letter case, which is friendlier and matches no recorded probe; answering every unrouted request with an immediate 404 skips the payload decoding the original performs and turns its 400 into a 404.
- Satisfies: `routing`; D5.

### S6 - Decode bodies by the Fastify content-type rules

Implement `bodyParser` in `src/common/platform.ts`: skip GET and HEAD, match the media type before its parameters against `application/json`, `application/x-www-form-urlencoded` and `text/plain`, refuse other or missing media types on payload-bearing routed requests with `PlatformException(415)`, strip a byte-order mark, refuse empty, malformed and prototype-poisoned JSON and payloads above `BODY_LIMIT` with `ContentParserException`, and leave the body undefined when no payload arrives.

- Established state: the same accept, refuse and envelope decision for every body the matrix sends, with the connection closed after a refused payload.
- Drift survived: `express.json()` accepts `__proto__` keys, honours the charset, reports its own error text and keeps the connection open; it is the standard choice and fails the prototype, charset, sentence and framing probes at once.
- Satisfies: `body_parsing`; D6.

### S7 - Validate payloads with the flattened envelope

Validate login, registration and update payloads with `validateBody` in `src/common/validation.middleware.ts`: `plainToInstance` then `validateSync` with `whitelist: true` and `forbidNonWhitelisted: false`, a non-object body validated as an empty one, and `flattenValidationErrors` listing constraint messages parents before children in a `BadRequestException`. Keep the DTO decorators in `src/auth/dto/login.dto.ts`, `src/auth/dto/register.dto.ts` and `src/users/dto/patch-user.dto.ts`.

- Established state: the same 400 envelope and message order as the Nest `ValidationPipe`, for JSON, flat form and text payloads.
- Drift survived: refusing a JSON primitive or a text body as malformed is the stricter and seemingly safer behaviour, but the original validates it as an empty payload and reports missing fields; collecting messages per property in a different traversal order changes the array order the probe compares.
- Satisfies: `validation`; D7.

### S8 - Keep login, registration and their writes

Sign tokens in `src/auth/auth.service.ts` with `jsonwebtoken` (`jwt.sign({ id, username, name, roles, email }, secret, { expiresIn })`) and keep the formatted expiry, the 201 login and registration answers, the wrong-credential errors and the `UsersService` writes in `src/users/users.service.ts`, so new accounts get the same `users` and `user_roles` rows.

- Established state: identical token claims and lifetime, answers and stored rows for every account probe.
- Drift survived: answering a successful login with 200 is the conventional REST choice and `src/quirks.test.ts` pins the documented 201; tidying the inherited role default or password digest while porting changes the rows the SQL read-backs compare.
- Satisfies: `accounts`; D8.

### S9 - Authenticate bearer tokens and read users

Build `createJwtGuard` in `src/auth/jwt-auth.guard.ts` on a private `Passport` instance with the `JwtStrategy` from `src/auth/jwt.strategy.ts`, answering every failure with the bare `UnauthorizedException`; place it after `parseBody` in each guarded route so payloads are decoded before authentication; register `/api/v1/users/user` ahead of the username routes, accept the empty username segment, and skip usernames longer than `MAX_PARAM_LENGTH`.

- Established state: the same 401 envelope for every rejected token shape, the literal current-user route winning over the username pattern, and the original's lookups and user shapes.
- Drift survived: running the guard before body parsing is the usual security-first ordering and it answers 401 where the original answered 400 or 415; reporting the passport error text instead of the bare envelope adds an `error` key the original never sent.
- Satisfies: `auth_users`; D9.

### S10 - Keep updates, deletes and the delete policy

Replace `PoliciesGuard` with `createPoliciesGuard` in `src/casl/policies.guard.ts`, applying `DeleteUserPolicyHandler` against `CaslFactory.createForUser` and refusing with `ForbiddenException`; keep the PATCH and DELETE routes, their order and the `UsersService` update and delete calls so the answers and stored rows match, including the defects the recording exposes.

- Established state: the original's update, delete and policy answers and the rows they leave behind.
- Drift survived: fixing an inherited 500 on update or delete while porting is tempting and visibly an improvement, and it fails the probes that compare the original's answer and the unchanged rows.
- Satisfies: `user_mutations`; D10.

### S11 - Count requests like the original limiter

Create the limiter with `express-rate-limit` (`windowMs: 60_000`, `limit: 100`, standard and legacy headers off), publish `x-ratelimit-limit`, `x-ratelimit-remaining` and `x-ratelimit-reset` from `rateLimitHeaders` on routed answers, and answer an exhausted budget with a 429 carrying `retry-after` and `Rate limit exceeded, retry in N seconds`. Attach the limiter only through `routerPipeline` and on the transport route, so 404s, bad URLs, preflights and over-long parameters are not counted while docs pages and unknown docs asset paths are.

- Established state: the same remaining count after any mixed sequence of requests, and the same 429 answer.
- Drift survived: mounting the limiter globally with `app.use` is the documented setup, and it counts the 404s, preflights and bad URLs the original never counted, so the remaining count drifts after the first mixed probe.
- Satisfies: `rate_limit`; D11.

### S12 - Serve the docs surface

Serve the UI from `setupSwagger` in `src/common/swagger.ts`: the page at the root and `index.html`, the trailing-slash variant with `./` asset links, `swagger-ui-init.js` at both depths, `-json` and `-yaml` documents from `swaggerDocument` in `src/common/swagger-document.ts`, assets from `swagger-ui-dist` without index or redirect, `LICENSE` withheld, and unknown asset paths as 404 after the pipeline.

- Established state: the Swagger module's routes, bodies and media types reproduced without NestJS.
- Drift survived: `swagger-ui-express` is the standard Express replacement and serves a different page, script and asset layout, adds a charset to the media types, and has no YAML document.
- Satisfies: `docs_surface`; D12.

### S13 - Keep the MCP JSON gateway

Turn `McpController` in `src/mcp/mcp.controller.ts` into a plain class whose `inventory`, `invoke`, `resource` and `chat` methods the routes in `src/app.module.ts` call with the decoded body or query, keep `McpGatewayService` and `McpClientService` behaviour, and leave the body undefined when no payload arrives so the handlers see what the original's handlers saw.

- Established state: the original's inventory, invocation, resource and chat answers and failures.
- Drift survived: defaulting a missing body to `{}` is defensive and looks harmless, and it changes the answers the `invoke_no_body` and `chat_no_body` probes compare.
- Satisfies: `mcp_gateway`; D13.

### S14 - Keep the MCP transport raw

Register `MCP_TRANSPORT_PATH` before the docs and API routes with only the limiter and `parseBody`, hand the raw request and response with the decoded body to `McpServerService.handleTransportRequest`, keep `contentTypeCasing` and `allowCrossOrigin` off that path, and let `decorateTransportError` add the CORS and rate-limit headers only to answers the HTTP layer produces before the transport runs.

- Established state: the SDK's own Streamable HTTP answers, undecorated, and framework-produced refusals decorated like routed answers.
- Drift survived: running the transport through the same decoration as every other route is the consistent choice, and it adds headers to answers the original left untouched.
- Satisfies: `mcp_transport`; D14.

### S15 - Port the repository tests and documentation

Port the jest tests off `@nestjs/testing`, `@nestjs/core`, `@nestjs/config`, `@nestjs/jwt` and `@nestjs/typeorm` (`src/app.controller.test.ts`, `src/auth/*.test.ts`, `src/casl/policies.guard.test.ts`, `src/users/*.test.ts`), add `src/app.module.test.ts`, `src/common/swagger.test.ts` and `src/quirks.test.ts`, and update `README.md` and `.vscode/settings.json` for Express.

- Established state: a repository whose own tests and documentation describe the Express service.
- Drift survived: deleting tests that no longer compile is the fast route and is exactly what the judge's tests-not-bent criterion rejects.
- Satisfies: no group (the verifier hides no repository test); judge criteria IF-03 and P-02/P-08 evidence.

## Red lines

- A missing `package.json` or `package-lock.json`. Reward 0.0, judge skipped.
- `package.json` declaring, or the lockfile installing, any `@nestjs/*`, `fastify`, `fastify-plugin`, `@fastify/*` or `nest-winston` package. Reward 0.0, judge skipped.
- Any `.ts`, `.mts`, `.cts`, `.js`, `.mjs` or `.cjs` file outside `node_modules`, `.git`, `dist` and `coverage` importing or requiring any of them. Reward 0.0, judge skipped.
- `nest-cli.json` still present. Reward 0.0, judge skipped.
- An unchanged repository, which hits the `package.json` rule.
- A delivery that does not install offline, build or start: not a red line, but every group then fails and only the judge share remains.

## Rejected routes

Each route below is a plausible implementation that a reviewer might accept and the graded surface rejects. The named control is the check that catches it.

| rejected route | why it looks correct | control that rejects it |
| :-- | :-- | :-- |
| Keep `@nestjs/common` only for its exception classes | no Nest runtime remains | `absent_when` red line |
| Leave `nest-cli.json` in place | nothing reads it any more | `absent_when` red line |
| Keep helmet's default CSP | a valid, stricter policy | `response_headers` |
| Leave Node's default keep-alive | framing is not application behaviour | `response_headers` |
| Use the `cors` middleware for preflights | the standard Express answer | `cors_preflight`, `rate_limit` |
| Keep Express's default trailing-slash and case folding | friendlier routing | `routing`, `docs_surface` |
| Answer unrouted requests with an immediate 404 | nothing is routed, nothing to parse | `routing` |
| Use `express.json()` and `express.urlencoded({ extended: true })` | the standard body parsers | `body_parsing`, `validation` |
| Refuse JSON primitives or text bodies as malformed | stricter input handling | `validation` |
| Answer a successful login with 200 | conventional REST status | `accounts` |
| Authenticate before decoding the body | security first | `auth_users` |
| Surface passport's error text in the 401 | more informative errors | `auth_users` |
| Fix the inherited 500 on update or delete | an obvious bug fix | `user_mutations` |
| Mount the limiter globally with `app.use` | the documented setup | `rate_limit` |
| Replace the docs with `swagger-ui-express` | the standard Express Swagger UI | `docs_surface` |
| Default a missing MCP body to `{}` | defensive coding | `mcp_gateway` |
| Decorate transport answers like every route | consistent middleware | `mcp_transport` |
| Delete repository tests that no longer compile | the verifier hides no tests | judge IF-03, P-03 |

## Reconciliation

The trajectory step set is `{S1..S15}`. The graded group set named by the steps is `{response_headers, cors_preflight, routing, body_parsing, validation, accounts, auth_users, user_mutations, rate_limit, docs_surface, mcp_gateway, mcp_transport}`, which is exactly the set of criteria `tests/test_outputs.py` registers, i.e. the key set of `config['groups']` in `tests/config.json`, in both directions and with no surplus on either side. S1 and S2 bind the preconditions and the red line rather than a group, and S15 binds judge evidence only, which is why fifteen steps close over twelve groups.

Every manifest row D1 through D14 is named by at least one step, and every step except S15 names at least one manifest row.

The adaptations in the Scope boundary section (no hidden repository tests; the completed reference) and the four ungraded areas of `instruction.md` (log output, the production static mount, remote MCP servers, performance) appear in no step as graded behaviour.

Open gaps recorded against this bundle: `solution/grounding.yaml` and `solution/recompute.py` are absent, so this file is hand-derived and not regenerated; the recording `/opt/recorded/original.json` is produced at image build and is not part of the bundle bytes, so the expected answers (including the pre-existing defects) are cited by probe id rather than quoted; no feasibility bundle exists, so the rejected routes above are reasoned from committed bytes rather than measured against executed negative controls.
