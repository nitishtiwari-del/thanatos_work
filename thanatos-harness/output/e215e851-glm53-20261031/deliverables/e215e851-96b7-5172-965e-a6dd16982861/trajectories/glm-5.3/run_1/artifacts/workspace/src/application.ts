import type { Request, Express } from 'express';
import type { DataSource } from 'typeorm';
import type { Logger } from 'winston';

import { join } from 'path';

import { AppController } from './app.controller';
import { AppService } from './app.service';
import { AuthService } from './auth/auth.service';
import { AuthController } from './auth/auth.controller';
import { extractBearerToken } from './auth/jwt-auth.guard';
import { CaslFactory } from './casl/casl.factory';
import { PoliciesGuard } from './casl/policies.guard';
import { AppConfig } from './config/config';
import { buildDataSource } from './db/data-source';
import { DocsController } from './docs/docs.controller';
import { swaggerAssetsPath } from './docs/swagger-assets-path';
import { createApp } from './http/application';
import { RateLimiter } from './http/rate-limit';
import { Router } from './http/router';
import { McpClientService } from './mcp/mcp-client.service';
import { McpController } from './mcp/mcp.controller';
import { McpGatewayService } from './mcp/mcp-gateway.service';
import { McpServerService } from './mcp/mcp-server.service';
import { User } from './users/user.entity';
import { UserRoles } from './users/user-role.entity';
import { UsersService } from './users/users.service';
import { UsersController } from './users/users.controller';

/**
 * The application: configuration, database connection, the service graph, the
 * route table and the Express server that fronts them.
 */
export class Application {
  private readonly router = new Router();
  private readonly rateLimiter = new RateLimiter();
  private readonly policiesGuard = new PoliciesGuard(new CaslFactory());

  private readonly usersService: UsersService;
  private readonly authService: AuthService;
  private readonly mcpServer: McpServerService;
  private readonly mcpClient: McpClientService;

  private constructor(
    private readonly config: AppConfig,
    private readonly logger: Logger,
    private readonly dataSource: DataSource,
  ) {
    this.usersService = new UsersService(
      dataSource.getRepository(User),
      dataSource.getRepository(UserRoles),
    );
    this.authService = new AuthService(this.usersService, config);
    this.mcpServer = new McpServerService(config, this.usersService, logger);
    this.mcpClient = new McpClientService(config.MCP_CLIENT_REMOTES, logger);
  }

  /**
   * Validates nothing further (the configuration is already validated) and
   * wires the whole service graph: database, MCP servers and routes.
   */
  static async create(config: AppConfig, logger: Logger): Promise<Application> {
    const dataSource = buildDataSource(config);
    await dataSource.initialize();

    const application = new Application(config, logger, dataSource);
    await application.mcpServer.onInit();
    await application.mcpClient.onInit();
    application.registerRoutes();
    return application;
  }

  /** Builds the Express application with its request pipeline. */
  buildHttpApp(): Express {
    return createApp({
      router: this.router,
      rateLimiter: this.rateLimiter,
      logger: this.logger,
      uiRoot: this.config.APP_ENV === 'production' ? uiRootPath() : undefined,
      authenticate: (req: Request) => this.authenticate(req),
      checkPolicies: (user, handlers) =>
        this.policiesGuard.canActivate(user as User, handlers),
    });
  }

  /** Closes the MCP transports and clients and the database connection. */
  async close(): Promise<void> {
    await this.mcpServer.onDestroy();
    await this.mcpClient.onDestroy();
    await this.dataSource.destroy();
  }

  private registerRoutes(): void {
    const gateway = new McpGatewayService(
      this.mcpServer,
      this.mcpClient,
      this.logger,
    );

    new AppController(new AppService(this.logger)).register(this.router);
    new AuthController(this.authService, this.usersService).registerRoutes(
      this.router,
    );
    new UsersController(this.usersService).register(this.router);
    new McpController(gateway, this.mcpServer).register(this.router);
    new DocsController().register(this.router, swaggerAssetsPath());
  }

  private async authenticate(req: Request): Promise<object> {
    return this.authService.verify(
      extractBearerToken(req.headers.authorization) ?? '',
    );
  }
}

/**
 * Directory holding the front-end build output next to the compiled server.
 * The directory is optional: requests it cannot answer fall through to the API.
 */
function uiRootPath(): string {
  return join(__dirname, '..', 'ui');
}
