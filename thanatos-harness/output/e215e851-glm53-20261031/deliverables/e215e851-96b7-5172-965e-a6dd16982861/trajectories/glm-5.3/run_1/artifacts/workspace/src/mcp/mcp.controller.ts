import {
  McpChatRequest,
  McpChatResponse,
  McpInventory,
  McpToolInvocationRequest,
  McpToolInvocationResponse,
} from './mcp.types';

import { BadRequestException } from '../http/exceptions';
import { Reply } from '../http/reply';
import { HttpMethod, RequestContext, Router } from '../http/router';
import { McpGatewayService } from './mcp-gateway.service';
import { McpServerService } from './mcp-server.service';

/** Every method the transport route accepts. */
const TRANSPORT_METHODS: HttpMethod[] = [
  'DELETE',
  'GET',
  'HEAD',
  'OPTIONS',
  'PATCH',
  'POST',
  'PUT',
];

/**
 * MCP Controller
 */
export class McpController {
  constructor(
    private readonly gateway: McpGatewayService,
    private readonly server: McpServerService,
  ) {}

  /** Registers the MCP routes on the application router. */
  register(router: Router): void {
    router.on({
      path: '/api/v1/mcp/inventory',
      method: 'GET',
      isPublic: true,
      handler: (ctx) => this.inventory(ctx.reply),
    });
    router.on({
      path: '/api/v1/mcp/invoke',
      method: 'POST',
      isPublic: true,
      handler: (ctx) => this.invoke(ctx.reply, ctx.body),
    });
    router.on({
      path: '/api/v1/mcp/resource',
      method: 'GET',
      isPublic: true,
      handler: (ctx) => this.resource(ctx.reply, ctx.query),
    });
    router.on({
      path: '/api/v1/mcp/chat',
      method: 'POST',
      isPublic: true,
      handler: (ctx) => this.chat(ctx.reply, ctx.body),
    });

    /**
     * Native MCP Streamable HTTP transport. External MCP clients (Claude
     * Desktop / Code, mcp-cli, etc.) point at this URL and speak the protocol
     * directly. The transport owns the whole response, so this route is
     * marked as raw.
     */
    for (const method of TRANSPORT_METHODS) {
      router.on({
        path: '/api/v1/mcp/transport',
        method,
        isPublic: true,
        rawResponse: true,
        handler: (ctx) => this.transport(ctx),
      });
    }
  }

  private inventory(reply: Reply): void {
    const inventory: McpInventory = this.gateway.inventory();
    reply.send(inventory);
  }

  private async invoke(reply: Reply, body: unknown): Promise<void> {
    const request = body as McpToolInvocationRequest;
    const response = await this.gateway.invokeTool(request);
    reply.status(201).send(response);
  }

  private async resource(
    reply: Reply,
    query: Record<string, string | string[]>,
  ): Promise<void> {
    const serverId = query.serverId;
    const uri = query.uri;
    if (!serverId || !uri) {
      throw new BadRequestException(
        'Both "serverId" and "uri" query parameters are required.',
      );
    }
    const content = await this.gateway.readResource(
      serverId as string,
      uri as string,
    );
    const response: McpToolInvocationResponse = { content };
    reply.send(response);
  }

  private async chat(reply: Reply, body: unknown): Promise<void> {
    const response = await this.gateway.chat(body as McpChatRequest);
    const chat: McpChatResponse = response;
    reply.status(201).send(chat);
  }

  private async transport(ctx: RequestContext): Promise<void> {
    await this.server.handleTransportRequest(ctx.req, ctx.reply.raw, ctx.body);
  }
}
