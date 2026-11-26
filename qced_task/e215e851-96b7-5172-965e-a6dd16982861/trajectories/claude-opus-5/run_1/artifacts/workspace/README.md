<h1 align="center">API Starter</h1>

<p align="center">
  <a href="https://expressjs.com/" target="blank"><img src="https://img.shields.io/badge/Express-4.x-000000?logo=express&logoColor=white" alt="Express" /></a>
</p>

<p align="center">A minimal, fast <a href="http://nodejs.org" target="blank">Node.js</a> REST API built on Express, paired with TypeORM and a built-in Model Context Protocol (MCP) module for AI workflows.</p>

<p align="center">
  <a href="https://www.npmjs.com/package/express"><img src="https://img.shields.io/npm/v/express.svg" alt="NPM Version" /></a>
  <a href="https://www.npmjs.com/package/express"><img src="https://img.shields.io/npm/l/express.svg" alt="Package License" /></a>
  <a href="https://github.com/msanvarov/nest-rest-typeorm-boilerplate/actions"><img src="https://github.com/msanvarov/nest-rest-typeorm-boilerplate/actions/workflows/lint-and-test-merge.yml/badge.svg" alt="Github Actions" /></a>
</p>

## Table of Contents

1. [Description](#description)
2. [Stack](#stack)
3. [Prerequisites](#prerequisites)
4. [Deployment](#deployment)
5. [Environment Configuration](#environment-configuration)
6. [MCP Module](#mcp-module)
7. [Web Framework](#web-framework)
8. [HTTP/2](#http2)
9. [Database](#database)
10. [Testing](#testing)
11. [TypeDocs](#typedocs)
12. [Open API](#open-api)
13. [TypeORM](#typeorm)
14. [Logs](#logs)
15. [Contribution](#contribution)

## Description

This boilerplate is made to quickly prototype backend applications. It comes with authentication, authorization, logging, CRUD features, MySQL/MariaDB persistence via TypeORM, and a built-in Model Context Protocol server + client out of the box.

This revision is a flat, single-project Express app compiled with `tsc`. There is no application framework in between: routers are composed explicitly in `src/app.ts`, and the cross-cutting concerns (security headers, CORS, rate limiting, payload parsing, validation, error envelopes, OpenAPI) live as small, self-contained middleware in `src/http` and `src/openapi`.

## Stack

| Layer    | Tech                                                                            |
| -------- | ------------------------------------------------------------------------------- |
| Runtime  | Node.js 20+                                                                     |
| API      | Express 4, TypeORM 0.3, Passport JWT, CASL, Swagger UI                          |
| AI / MCP | `@modelcontextprotocol/sdk` 1.x (server + client over Streamable HTTP)          |
| Database | MySQL / MariaDB (TypeORM supports Postgres, SQLite, MSSQL, MongoDB)             |
| Tooling  | TypeScript 5.6, ESLint 9, Prettier 3, Jest 29                                   |

## Prerequisites

### Non-Docker

- Node.js 20+ (`brew`, `choco`, `apt-get`, or via [nodejs.org](https://nodejs.org/en/download/)).
- MySQL or MariaDB available locally (XAMPP, Homebrew, Docker, etc.).

### Docker

- [Docker Desktop](https://www.docker.com/products/docker-desktop/) installed and running.

## Deployment

### Manual Deployment without Docker

- Clone the repo: `git clone https://github.com/msanvarov/nest-rest-typeorm-boilerplate`.
- Install dependencies: `npm install`.
- Copy the env template: `cp .env.example .env` and fill in valid values.
- Start the API: `npm run start:dev` (served on http://localhost:3333).

### Deploying with Docker

```bash
docker compose up -d
```

This brings up the API on http://localhost:3333 alongside a MySQL 8 container.

## Environment Configuration

The API reads every env var from `.env`.

- **APP_ENV** — `development` or `production`. Drives logging and `synchronize` behavior in TypeORM.
- **PORT** — HTTP port; defaults to 3333.
- **WEBTOKEN_ENCRYPTION_KEY** — random secret used to sign JWTs.
- **WEBTOKEN_EXPIRATION_TIME** — seconds before a JWT expires (default 2400).
- **DB_TYPE** — TypeORM connection type (`mysql`, `mariadb`, `postgres`).
- **DB_USERNAME / DB_PASSWORD / DB_HOST / DB_PORT / DB_DATABASE** — standard database credentials.
- **MCP_SERVER_NAME / MCP_SERVER_VERSION** — identity reported by the local MCP server.
- **MCP_CLIENT_REMOTES** — comma-separated list of external MCP server endpoints to connect to as a client (Streamable HTTP URLs).

## MCP Module

This project ships with a first-class Model Context Protocol integration so the API can both **expose** itself to AI clients and **consume** other MCP servers.

### What's included

| Piece               | Path                            | Role                                                                              |
| ------------------- | ------------------------------- | --------------------------------------------------------------------------------- |
| `McpServerService`  | `src/mcp/mcp-server.service.ts` | In-process MCP server with TypeORM-backed user tools and schema resources.        |
| `McpClientService`  | `src/mcp/mcp-client.service.ts` | Connects to every endpoint in `MCP_CLIENT_REMOTES` and mirrors their inventory.   |
| `McpGatewayService` | `src/mcp/mcp-gateway.service.ts`| Unifies the local + remote inventory, routes invocations, runs the chat preview. |
| `McpController`     | `src/mcp/mcp.controller.ts`     | REST surface plus the native Streamable HTTP transport.                           |

### Endpoints

| Method | Path                       | Purpose                                                                  |
| ------ | -------------------------- | ------------------------------------------------------------------------ |
| GET    | `/api/v1/mcp/inventory`    | Returns servers + tools + resources + prompts as JSON.                   |
| POST   | `/api/v1/mcp/invoke`       | Body: `{ serverId, name, arguments }` — invokes a tool.                  |
| GET    | `/api/v1/mcp/resource`     | Query: `serverId`, `uri` — reads a resource.                             |
| POST   | `/api/v1/mcp/chat`         | Body: `{ message, toolCall?, history? }` — chat preview entry point.     |
| ANY    | `/api/v1/mcp/transport`    | Native MCP Streamable HTTP endpoint for AI clients.                      |

### Connecting an external MCP client

Point a Streamable-HTTP-aware MCP client (Claude Desktop, Claude Code, mcp-cli, etc.) at `http://localhost:3333/api/v1/mcp/transport`. The server advertises `MCP_SERVER_NAME@MCP_SERVER_VERSION` and exposes the registered tools and resources.

### Consuming external MCP servers

Set `MCP_CLIENT_REMOTES` to a comma-separated list of Streamable HTTP URLs. On startup the API connects to each, mirrors their inventory into `/api/v1/mcp/inventory`, and routes invocations through the same `/api/v1/mcp/invoke` and `/api/v1/mcp/chat` endpoints.

## Web Framework

The API uses [Express](https://expressjs.com/) directly. The middleware chain is assembled in `src/app.ts` and its order is part of the API contract:

1. `urlSanitizerMiddleware` — rejects URLs that cannot be decoded and normalises the rest.
2. `corsMiddleware` — advertises the allowed origin and answers preflights before authentication can refuse them.
3. `securityHeadersMiddleware` — helmet, with `script-src-attr` relaxed for the Swagger UI page.
4. Per-route middleware (`rateLimitMiddleware`, `bodyParserMiddleware`) — attached to each registered route, so URLs that do not resolve to a route neither consume request budget nor report the counters.
5. `notFoundMiddleware` — still parses the payload, then reports the URL as unknown.
6. `errorMiddleware` — the single place that turns a failure into a JSON error envelope.

Response headers that belong to the application are buffered until the response is sent (`src/http/reply.ts`). Handlers that take over the socket themselves — the MCP Streamable HTTP transport — therefore answer without them.

## HTTP/2

Express serves HTTP/1.1. Terminate HTTP/2 in front of the API (nginx, Caddy, a cloud load balancer) if you need it.

## Database

The boilerplate defaults to **MySQL/MariaDB**. TypeORM supports SQLite, Postgres, MongoDB, and MSSQL — change `DB_TYPE` and install the matching driver (e.g. [pg](https://www.npmjs.com/package/pg) for Postgres).

> For MongoDB, mongoose tends to be a better fit. See the [Nest + Mongoose boilerplate](https://github.com/msanvarov/nest-rest-mongo-boilerplate).

## Testing

### Docker

```bash
docker exec -it express-rest-typeorm-api npm run test
```

### Non-Docker

```bash
npm run test
```

## TypeDocs

The documentation site is published on [GitHub Pages](https://msanvarov.github.io/nest-rest-typeorm-boilerplate/).

```bash
npm run typedocs:start
```

## Open API

Swagger UI is served at `/api/v1/docs`, with the raw document at `/api/v1/docs-json` and `/api/v1/docs-yaml`. The document is assembled in `src/openapi/document.ts` from the per-feature descriptions that sit next to the routes they document (`src/app.openapi.ts`, `src/auth/auth.openapi.ts`, `src/users/users.openapi.ts`, `src/mcp/mcp.openapi.ts`). The UI page and its bootstrap script are rendered from the templates in `src/openapi/swagger-ui.ts` and the assets ship with `swagger-ui-dist`.

## TypeORM

TypeORM is the persistence layer. See the [official docs](https://typeorm.io/) for advanced usage.

Connection config lives in `src/database/data-source.ts`.

## Logs

Winston is wired up in `src/logging/logger.ts`. In development the API logs to the console with timestamps; in production it adds a JSON error file at `logs/error.log` and a daily-rotated archive under `logs/application-YYYY-MM-DD.log`.

## Contribution

PRs are appreciated.

## License

This project is [MIT licensed](LICENSE).

[Author](https://sal-anvarov.com/)
