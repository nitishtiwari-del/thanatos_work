<h1 align="center">API Starter</h1>

<p align="center">
  <a href="https://expressjs.com/" target="blank"><img src="https://expressjs.com/images/express-logo-share.png" width="320" alt="Express Logo" /></a>
</p>

<p align="center">A fast, unopinionated, minimalist <a href="http://nodejs.org" target="blank">Node.js</a> web framework for building efficient and scalable server-side applications, paired with TypeORM and a built-in Model Context Protocol (MCP) module for AI workflows.</p>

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
8. [Database](#database)
9. [Testing](#testing)
10. [Open API](#open-api)
11. [TypeORM](#typeorm)
12. [Logs](#logs)
13. [Project Layout](#project-layout)
14. [Contribution](#contribution)

## Description

This boilerplate is made to quickly prototype backend applications. It comes with authentication, authorization, logging, CRUD features, MySQL/MariaDB persistence via TypeORM, and a built-in Model Context Protocol server + client out of the box.

This revision runs on **Express 4**. The application is composed from a small set of framework primitives — a route table, a reply object that owns the response headers, and the body, validation and policy stages of the request pipeline — while Express provides the HTTP plumbing. TypeORM, CASL, Winston, Swagger UI and the MCP SDK are unchanged.

## Stack

| Layer    | Tech                                                                    |
| -------- | ----------------------------------------------------------------------- |
| Runtime  | Node.js 20+                                                             |
| API      | Express 4, TypeORM 0.3, JSON Web Tokens, CASL, Swagger UI              |
| AI / MCP | `@modelcontextprotocol/sdk` 1.x (server + client over Streamable HTTP)  |
| Database | MySQL / MariaDB (TypeORM supports Postgres, SQLite, MSSQL, MongoDB)    |
| Tooling  | TypeScript 5.6, ESLint 9, Prettier 3, Jest 29                          |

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
- Build and start the API: `npm run build && npm run start:prod` (served on http://localhost:3333).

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

The API uses [Express 4](https://expressjs.com/). `src/http/` holds the pieces that shape a request into a response:

- **`router.ts`** — the route table, with the path decoding, the static-over-parameter precedence and the HEAD fallback the API has always exposed.
- **`reply.ts`** — collects response headers with lower-cased names and writes them once the response is sent, which keeps the header order clients depend on and lets the MCP transport own its socket.
- **`body-parser.ts`** — reads and parses request bodies, with the same content types, limits and error envelopes as before.
- **`validation.ts`** — validates a body against its DTO class and strips unknown properties.
- **`cors.ts` / `rate-limit.ts`** — cross-origin handling and the per-client-IP rate limiter.
- **`application.ts`** — assembles the Express app and its request pipeline.
- **`error-handler.ts` / `exceptions.ts`** — the error envelopes the API answers with.

## Database

The boilerplate defaults to **MySQL/MariaDB**. TypeORM supports SQLite, Postgres, MongoDB, and MSSQL — change `DB_TYPE` and install the matching driver (e.g. [pg](https://www.npmjs.com/package/pg) for Postgres).

> For MongoDB, mongoose tends to be a better fit. See the [Mongoose boilerplate](https://github.com/msanvarov/nest-rest-mongo-boilerplate).

## Testing

### Docker

```bash
docker exec -it express-rest-typeorm-api npm run test
```

### Non-Docker

```bash
npm run test
```

## Open API

Swagger UI is served at `/api/v1/docs`, its document as JSON at `/api/v1/docs-json` and as YAML at `/api/v1/docs-yaml`. All three are built in `src/docs/`.

## TypeORM

TypeORM is the persistence layer. See the [official docs](https://typeorm.io/) for advanced usage.

Connection config lives in `src/db/data-source.ts`.

## Logs

Winston is wired up in `src/logger/logger.ts`. In development the API logs to the console with timestamps; in production it adds a JSON error file at `logs/error.log` and a daily-rotated archive under `logs/application-YYYY-MM-DD.log`.

## Project Layout

```
src/
  main.ts                 bootstrap: configuration, logging, database, server
  application.ts          the service graph, the route table and the Express app
  app.controller.ts       the root route
  auth/                   JWT authentication and its routes
  casl/                   the ability factory and the policy guard
  config/                 environment validation
  db/                     the TypeORM data source
  docs/                   the OpenAPI document, the Swagger UI and its assets
  http/                   the request pipeline primitives
  logger/                 Winston logging
  mcp/                    the MCP server, client, gateway and routes
  shared/                 shared types
  users/                  users persistence and routes
```

## Contribution

PRs are appreciated.

## License

MIT licensed. See [LICENSE](LICENSE).

[Author](https://sal-anvarov.com/)
