import 'reflect-metadata';

import { createApplication, GLOBAL_PREFIX } from './app';
import { loadConfig } from './config/config.service';
import { createDataSource } from './database/data-source';
import { createLogger } from './logging/logger';

/** Idle keep-alive window, in milliseconds, granted to pooled connections. */
const KEEP_ALIVE_TIMEOUT_MS = 72_000;

async function bootstrap(): Promise<void> {
  const config = loadConfig();
  const logger = createLogger(config.APP_ENV);

  const dataSource = createDataSource(config);
  await dataSource.initialize();

  const application = await createApplication(config, dataSource, logger);

  const server = application.express.listen(config.PORT, '0.0.0.0', () => {
    logger.info(
      `Application is running on: http://localhost:${config.PORT}/${GLOBAL_PREFIX}`,
      { context: 'Bootstrap' },
    );
  });
  server.keepAliveTimeout = KEEP_ALIVE_TIMEOUT_MS;

  const shutdown = (signal: string): void => {
    logger.info(`Received ${signal}, shutting down`, { context: 'Bootstrap' });
    server.close(() => {
      void application
        .close()
        .then(() => dataSource.destroy())
        .catch((error: unknown) => {
          logger.error(`Shutdown failed: ${String(error)}`, {
            context: 'Bootstrap',
          });
        });
    });
  };

  process.once('SIGINT', () => shutdown('SIGINT'));
  process.once('SIGTERM', () => shutdown('SIGTERM'));
}

bootstrap().catch((error: unknown) => {
  // The logger may not exist yet when configuration or the database fails.
  console.error(error);
  process.exitCode = 1;
});
