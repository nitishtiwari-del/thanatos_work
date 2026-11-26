import * as winston from 'winston';

/**
 * Logger for tests: a real winston logger whose output is discarded, so the
 * code under test exercises the same logging paths as production without
 * polluting the test output.
 */
export function createSilentLogger(): winston.Logger {
  return winston.createLogger({
    silent: true,
    transports: [new winston.transports.Console({ silent: true })],
  });
}
