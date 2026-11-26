import express, { Express } from 'express';
import passport from 'passport';
import type { DataSource } from 'typeorm';
import type { Logger } from 'winston';

import { AppConfig } from './config/config.service';
import { bodyParserMiddleware } from './http/body-parser.middleware';
import { corsMiddleware } from './http/cors.middleware';
import { errorMiddleware, notFoundMiddleware } from './http/error.middleware';
import { parseQueryString } from './http/query-parser';
import { rateLimitMiddleware } from './http/rate-limit.middleware';
import { RoutePipeline } from './http/route';
import { securityHeadersMiddleware } from './http/security-headers.middleware';
import { urlSanitizerMiddleware } from './http/url-sanitizer.middleware';
import { buildOpenApiDocument, OPEN_API_ROOT } from './openapi/document';
import { createSwaggerRouter } from './openapi/swagger.routes';

import { AppController } from './app.controller';
import { createAppRouter } from './app.routes';
import { AppService } from './app.service';
import { AuthController } from './auth/auth.controller';
import { createAuthRouter } from './auth/auth.routes';
import { AuthService } from './auth/auth.service';
import { jwtAuthGuard } from './auth/jwt-auth.guard';
import { JwtStrategy } from './auth/jwt.strategy';
import { CaslFactory } from './casl/casl.factory';
import { McpClientService } from './mcp/mcp-client.service';
import { McpGatewayService } from './mcp/mcp-gateway.service';
import { McpServerService } from './mcp/mcp-server.service';
import { McpController } from './mcp/mcp.controller';
import { createMcpRouter } from './mcp/mcp.routes';
import { UserRoles } from './users/user-role.entity';
import { User } from './users/user.entity';
import { UsersController } from './users/users.controller';
import { createUsersRouter } from './users/users.routes';
import { UsersService } from './users/users.service';

/**
 * Path prefix every route of this API lives under. The route files spell the
 * prefix out in their paths so they stay greppable; this constant is the single
 * place that names it for anything else.
 */
export const GLOBAL_PREFIX = 'api';

/** The wired application, together with the resources it owns. */
export interface Application {
  express: Express;
  /** Releases the MCP connections this application opened. */
  close(): Promise<void>;
}

/**
 * Composition root: builds the services, wires the routers and assembles the
 * middleware chain.
 *
 * Chain order matters and is part of the API contract:
 * 1. malformed URLs are rejected before anything else looks at them,
 * 2. CORS answers preflights before authentication can refuse them,
 * 3. security headers are written for every request that reaches a handler,
 * 4. per-route middleware (rate limiting, body parsing) runs only for URLs
 *    that actually resolve to a route,
 * 5. unresolved URLs still get their payload parsed, then become a 404,
 * 6. everything that throws ends up in the central error handler.
 */
export async function createApplication(
  config: AppConfig,
  dataSource: DataSource,
  logger: Logger,
): Promise<Application> {
  const usersService = new UsersService(
    dataSource.getRepository(User),
    dataSource.getRepository(UserRoles),
  );
  const authService = new AuthService(
    {
      secret: config.WEBTOKEN_ENCRYPTION_KEY,
      expiresIn: config.WEBTOKEN_EXPIRATION_TIME,
    },
    usersService,
  );
  const caslFactory = new CaslFactory();

  const mcpServer = new McpServerService(
    config.MCP_SERVER_NAME,
    config.MCP_SERVER_VERSION,
    usersService,
    logger,
  );
  const mcpClient = new McpClientService(config.MCP_CLIENT_REMOTES, logger);
  const mcpGateway = new McpGatewayService(mcpServer, mcpClient, logger);

  await mcpServer.start();
  await mcpClient.start();

  const app = express();
  app.disable('x-powered-by');
  app.disable('etag');
  app.enable('case sensitive routing');
  app.enable('strict routing');
  app.set('query parser', parseQueryString);

  const pipeline: RoutePipeline = {
    rateLimit: rateLimitMiddleware(),
    parseBody: bodyParserMiddleware(),
  };

  app.use(urlSanitizerMiddleware());
  // CORS runs ahead of the security headers so that a preflight - which is
  // answered right here - carries only the CORS headers, exactly as it always
  // has. For every other request the security headers are written eagerly and
  // therefore still appear first on the wire.
  app.use(corsMiddleware());
  app.use(securityHeadersMiddleware());
  app.use(passport.initialize());

  app.use(
    createSwaggerRouter(pipeline, buildOpenApiDocument(), `/${OPEN_API_ROOT}`),
  );
  app.use(createAppRouter(pipeline, new AppController(new AppService(logger))));
  app.use(
    createAuthRouter(pipeline, new AuthController(authService, usersService)),
  );
  app.use(
    createUsersRouter(
      pipeline,
      new UsersController(usersService),
      jwtAuthGuard(
        new JwtStrategy(config.WEBTOKEN_ENCRYPTION_KEY, usersService),
      ),
      caslFactory,
    ),
  );
  app.use(createMcpRouter(pipeline, new McpController(mcpGateway, mcpServer)));

  app.use(pipeline.parseBody, notFoundMiddleware());
  app.use(errorMiddleware(logger));

  return {
    express: app,
    close: async () => {
      await mcpClient.stop();
      await mcpServer.stop();
    },
  };
}
