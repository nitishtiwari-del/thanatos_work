import { createApp, seedDemoUsers } from './app.js';
import { ConfigurationError, loadProperties } from './config/properties.js';
import { logger } from './logging.js';

/** Starts the JWT authentication service. */
async function main() {
  let properties;
  try {
    properties = loadProperties();
  } catch (error) {
    if (error instanceof ConfigurationError) {
      // A property that cannot be bound stops the application from starting.
      logger.error(`Application run failed: ${error.message}`);
      process.exit(1);
    }
    throw error;
  }

  const app = createApp(properties);
  await seedDemoUsers(app);

  app.server.listen(properties.port, () => {
    const { port } = app.server.address();
    logger.info(`Started JwtAuthServiceApp on port ${port}`);
  });

  for (const signal of ['SIGINT', 'SIGTERM']) {
    process.on(signal, () => {
      app.server.close(() => process.exit(0));
    });
  }
}

await main();
