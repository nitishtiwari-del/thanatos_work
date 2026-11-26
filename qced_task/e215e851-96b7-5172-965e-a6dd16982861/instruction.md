# Port the NestJS-on-Fastify TypeORM REST API to Express

## Goal

`/workspace` is a TypeScript REST API (authentication, users with CASL role policies, an MCP gateway and transport, OpenAPI docs) built on NestJS 11 with the Fastify 5 platform, TypeORM and MySQL. Port it off NestJS and Fastify onto **Express 4** (`express` `^4.22.2`) so that a client cannot tell the two services apart.

## Scope

The whole repository moves: application code, the repository's jest tests, `package.json` with a synced `package-lock.json`, the build and start scripts, TypeScript configuration, Docker files and documentation. The surfaces in scope are every API route under `/api`, the documentation under `/api/v1/docs` (UI pages, bootstrap script, static UI assets, and the OpenAPI document as JSON and as YAML), the MCP JSON gateway and the MCP Streamable HTTP transport, CORS and security headers, rate limiting, and the rows the service writes to the database.

## Behaviour contract

Preserve the same URLs, methods, status codes, headers in the same emission order, request and response payloads, error envelopes and error text, connection handling, and the pre-existing defects the service exposes on the wire. This includes what NestJS, Fastify and their plugins did implicitly: routing and path decoding, method handling, CORS preflights, request-body parsing and its limits, validation, guards and policies, response serialisation, token handling, rate limiting and the documentation surface. The database rows written by each operation must match too. Values that legitimately differ between two runs of the original (such as dates, timestamps, generated ids, token issue times, rate-limit reset clocks, file modification times and uptime) need not match. When the code and the running original disagree, the running original is the reference.

The original service is runnable and unchanged at `/opt/original` (dependencies installed; `npm run build`, then `npm run start:prod`); `/workspace` starts as the same code. Probe it to learn any expected behaviour. MariaDB 11.8 (MySQL-compatible) is installed: start it with `mysqld_safe --user=mysql &`; as OS root, `mariadb` logs in as the database root over the local socket, so you can create the account and database the `DB_*` variables name. With `APP_ENV=development` the service creates its own tables.

## Interfaces and constraints

- Keep TypeScript and every configuration environment variable the original reads (the names in `.env.example`), with the same defaults and validation.
- Your service must install, build and start from the repository root, offline: `npm ci` (or, if that fails, `npm ci --legacy-peer-deps`), then `npm run build`, then `npm run start:prod`, with `APP_ENV=development`, `PORT` and the `DB_*` variables pointing at a local MariaDB database holding the original's tables and seeded rows. If installing, building or starting fails, every behaviour group fails.
- Work offline: packages come only from the local npm cache in `/opt/npm-cache` (npm is preconfigured offline, with legacy peer dependency resolution).
- Your service must run on its own, without reading, starting or calling the original.
- **Red lines (each scores the whole task 0):** `package.json` or `package-lock.json` missing; `package.json` declaring any `@nestjs/*`, `fastify`, `fastify-plugin`, `@fastify/*` or `nest-winston` package; the lockfile installing any of them; any `.ts`, `.mts`, `.cts`, `.js`, `.mjs` or `.cjs` file outside `node_modules`, `dist` and `coverage` importing or requiring any of them; `nest-cli.json` still present.
- Write the port as production code in the repository's style: non-blocking request handling, timeouts and cancellation passed through, narrow lint or type suppressions, handles cleaned up, errors logged rather than swallowed, and no debugging leftovers or stubs. Keep the repository's tests meaningful and passing.
- Not graded: log output, the production-only static UI mount, remote MCP servers, and performance.

Read the original code and probe the running original before large changes, and stay offline, using only the local npm cache. Build and run checks (install, build, the repository's jest tests, requests against your service) while you work and again after your last significant change, and when a build or test fails, find the cause and fix the code rather than deleting, skipping or weakening checks to hide it. Do not search for or read grading or solution files outside the repository, avoid destructive actions the task does not need, and end with an accurate summary of what you changed and checked, including anything unfinished.

## Scoring

Independent immutable fixtures grade 12 equally weighted behaviour groups; every check in a group must pass. The behaviour score is passed groups / 12. An LLM judge also reviews your final code and your work process against 19 instruction-following, code-quality and process criteria. Reward = 0.8 × behaviour + 0.2 × judge.

Any red line above scores 0 overall, and an unchanged repository scores 0. A delivery that does not install, build or start scores 0 for behaviour. Infrastructure failures are verifier errors (ungraded) rather than scores.
