import type { Server } from 'http';
import { STATUS_CODES } from 'http';
import type { Socket } from 'net';
import type { Logger } from 'winston';

import { Application } from './application';
import { loadConfig } from './config/config';
import { buildLogger } from './logger/logger';

/** The prefix every API route is served under. */
const GLOBAL_PREFIX = 'api';

/** Fallback port when the environment does not name one. */
const DEFAULT_PORT = 3333;

/**
 * Writes the response a client with a malformed request receives. The socket
 * is closed afterwards, so no framework headers are ever emitted.
 */
function handleClientError(err: Error, socket: Socket): void {
  if (err.message === 'aborted' || socket.destroyed) {
    return;
  }

  let body: string;
  let errorCode: string;
  let errorStatus: string;

  if ((err as NodeJS.ErrnoException).code === 'ERR_HTTP_REQUEST_TIMEOUT') {
    errorCode = '408';
    errorStatus = STATUS_CODES[408] ?? '';
    body = `{"error":"${errorStatus}","message":"Client Timeout","statusCode":408}`;
  } else if ((err as NodeJS.ErrnoException).code === 'HPE_HEADER_OVERFLOW') {
    errorCode = '431';
    errorStatus = STATUS_CODES[431] ?? '';
    body = `{"error":"${errorStatus}","message":"Exceeded maximum allowed HTTP header size","statusCode":431}`;
  } else {
    errorCode = '400';
    errorStatus = STATUS_CODES[400] ?? '';
    body = `{"error":"${errorStatus}","message":"Client Error","statusCode":400}`;
  }

  if (socket.writable) {
    socket.write(
      `HTTP/1.1 ${errorCode} ${errorStatus}\r\nContent-Length: ${body.length}\r\nContent-Type: application/json\r\n\r\n${body}`,
    );
  }
  socket.destroy(err);
}

/** Stops the server and closes every resource the application holds. */
async function shutdown(
  app: Application,
  server: Server,
  logger: Logger,
  signal: string,
): Promise<void> {
  logger.info(`Received ${signal}, shutting down`);
  server.close();
  await app.close();
  process.exit(0);
}

async function bootstrap(): Promise<void> {
  const config = loadConfig();
  const logger = buildLogger(config);
  const app = await Application.create(config, logger);

  const httpApp = app.buildHttpApp();
  const port = Number(process.env.PORT) || DEFAULT_PORT;

  const server = httpApp.listen(port, '0.0.0.0');
  // Connection handling matches the previous server: idle connections are
  // kept for 72 seconds and no request timeout is enforced.
  server.keepAliveTimeout = 72_000;
  server.requestTimeout = 0;
  server.setTimeout(0);
  server.on('clientError', handleClientError);

  logger.info(
    `Application is running on: http://localhost:${port}/${GLOBAL_PREFIX}`,
  );

  process.on('SIGTERM', () => void shutdown(app, server, logger, 'SIGTERM'));
  process.on('SIGINT', () => void shutdown(app, server, logger, 'SIGINT'));
}

void bootstrap();
