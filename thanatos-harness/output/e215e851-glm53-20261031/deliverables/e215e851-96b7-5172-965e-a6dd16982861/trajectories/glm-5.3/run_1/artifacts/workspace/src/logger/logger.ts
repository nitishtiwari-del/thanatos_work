import * as winston from 'winston';
import DailyRotateFile from 'winston-daily-rotate-file';

import { AppConfig } from '../config/config';

/**
 * Builds the process-wide logger. Development logs to the console in a simple
 * format; production also archives to rotating files. Log output is not part
 * of the service contract, only the configuration is.
 */
export function buildLogger(config: AppConfig): winston.Logger {
  const transports: winston.transport[] = [new winston.transports.Console()];

  if (config.APP_ENV === 'production') {
    transports.push(
      new winston.transports.File({
        filename: 'logs/error.log',
        level: 'error',
      }),
      new DailyRotateFile({
        filename: 'logs/application-%DATE%.log',
        datePattern: 'YYYY-MM-DD',
        zippedArchive: true,
        maxSize: '20m',
        maxFiles: '14d',
      }),
    );
  }

  return winston.createLogger({
    level: 'info',
    defaultMeta: { service: 'nest-typeorm-service' },
    format:
      config.APP_ENV === 'development'
        ? winston.format.combine(
            winston.format.timestamp(),
            winston.format.simple(),
          )
        : winston.format.combine(
            winston.format.timestamp(),
            winston.format.json(),
          ),
    transports,
  });
}
