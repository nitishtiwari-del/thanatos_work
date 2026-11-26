import type { Logger } from 'winston';
import { McpClientService } from './mcp-client.service';
import { McpGatewayService } from './mcp-gateway.service';
import { McpServerService } from './mcp-server.service';

const logger = {
  info: jest.fn(),
  warn: jest.fn(),
  error: jest.fn(),
} as unknown as Logger;

/** A local MCP server whose tools are driven by the test. */
function local(overrides: Partial<McpServerService> = {}) {
  return {
    id: 'local',
    name: 'nest-rest-typeorm-mcp',
    version: '1.0.0',
    listTools: () => [
      {
        name: 'list-users',
        description: 'List up to N users from the database.',
        serverId: 'local',
      },
      {
        name: 'get-user',
        description: 'Look up a single user by username.',
        serverId: 'local',
      },
    ],
    listResources: () => [
      {
        uri: 'mcp://nest/schema/users',
        name: 'Users table schema',
        mimeType: 'application/json',
        serverId: 'local',
      },
    ],
    invokeTool: jest.fn(),
    readResource: jest.fn(),
    ...overrides,
  } as unknown as McpServerService;
}

function client() {
  return {
    listConnections: () => [],
    listTools: () => [],
    listResources: () => [],
    listPrompts: () => [],
  } as unknown as McpClientService;
}

describe('McpGatewayService', () => {
  it('lists the local server and its tools', () => {
    const gateway = new McpGatewayService(local(), client(), logger);
    const inventory = gateway.inventory();

    expect(inventory.servers).toEqual([
      {
        id: 'local',
        name: 'nest-rest-typeorm-mcp',
        version: '1.0.0',
        kind: 'local',
        connected: true,
      },
    ]);
    expect(inventory.tools.map((tool) => tool.name)).toEqual([
      'list-users',
      'get-user',
    ]);
    expect(inventory.resources).toHaveLength(1);
    expect(inventory.prompts).toEqual([]);
  });

  it('routes a local tool invocation and wraps its result', async () => {
    const server = local({
      invokeTool: jest.fn().mockResolvedValue('the text'),
    });
    const gateway = new McpGatewayService(server, client(), logger);

    await expect(
      gateway.invokeTool({ serverId: 'local', name: 'list-users' }),
    ).resolves.toEqual({ content: [{ type: 'text', text: 'the text' }] });
  });

  it('reports a failed tool invocation as an error result', async () => {
    const server = local({
      invokeTool: jest.fn().mockRejectedValue(new Error('boom')),
    });
    const gateway = new McpGatewayService(server, client(), logger);

    await expect(
      gateway.invokeTool({ serverId: 'local', name: 'nope' }),
    ).resolves.toEqual({
      isError: true,
      content: [{ type: 'text', text: 'MCP tool execution failed.' }],
    });
    expect(logger.warn).toHaveBeenCalled();
  });

  it('runs the tool a chat message asks for', async () => {
    const server = local({
      invokeTool: jest.fn().mockResolvedValue('["alice"]'),
    });
    const gateway = new McpGatewayService(server, client(), logger);

    const response = await gateway.chat({ message: 'list 5 users' });

    expect(response.reply.role).toBe('tool');
    expect(response.reply.toolCall).toEqual({
      serverId: 'local',
      name: 'list-users',
      arguments: { limit: 5 },
    });
    expect(response.reply.text).toBe('["alice"]');
  });

  it('suggests tools when the message asks for none', async () => {
    const gateway = new McpGatewayService(local(), client(), logger);
    const response = await gateway.chat({ message: 'hello there' });

    expect(response.reply.role).toBe('assistant');
    expect(response.reply.text).toBe(
      'I can run 2 MCP tool(s). Try one of the suggestions below.',
    );
    expect(response.suggestedTools).toHaveLength(2);
  });

  it('uses an explicit tool call and enriches it with the message', async () => {
    const server = local({ invokeTool: jest.fn().mockResolvedValue('{}') });
    const gateway = new McpGatewayService(server, client(), logger);

    const response = await gateway.chat({
      message: '/get-user alice',
      toolCall: { serverId: 'local', name: 'get-user' },
    });

    expect(response.reply.toolCall).toEqual({
      serverId: 'local',
      name: 'get-user',
      arguments: { username: 'alice' },
    });
  });

  it('reads a local resource', async () => {
    const server = local({
      readResource: jest
        .fn()
        .mockResolvedValue({ text: '{}', mimeType: 'application/json' }),
    });
    const gateway = new McpGatewayService(server, client(), logger);

    await expect(
      gateway.readResource('local', 'mcp://nest/schema/users'),
    ).resolves.toEqual([
      {
        type: 'resource',
        resource: {
          uri: 'mcp://nest/schema/users',
          mimeType: 'application/json',
          text: '{}',
        },
      },
    ]);
  });

  it('keeps a unique id per reply', async () => {
    const gateway = new McpGatewayService(local(), client(), logger);
    const first = await gateway.chat({ message: 'hello' });
    const second = await gateway.chat({ message: 'hello' });

    expect(first.reply.id).not.toBe(second.reply.id);
  });
});
