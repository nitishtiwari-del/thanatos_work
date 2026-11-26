import * as winston from 'winston';
import DailyRotateFile from 'winston-daily-rotate-file';

import { AppEnv } from '../config/config.service';

const SERVICE_NAME = 'nest-typeorm-service';

/**
 * Creates the application logger.
 *
 * Development logs stay human readable on the console; production logs are
 * structured and additionally persisted, with errors kept in a dedicated file
 * and everything rotated daily.
 */
export function createLogger(appEnv: AppEnv): winston.Logger {
  if (appEnv === 'development') {
    return winston.createLogger({
      level: 'info',
      format: winston.format.combine(
        winston.format.timestamp(),
        winston.format.simple(),
      ),
      defaultMeta: { service: SERVICE_NAME },
      transports: [new winston.transports.Console()],
    });
  }

  return winston.createLogger({
    level: 'info',
    format: winston.format.combine(
      winston.format.timestamp(),
      winston.format.json(),
    ),
    defaultMeta: { service: SERVICE_NAME },
    transports: [
      new winston.transports.Console(),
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
    ],
  });
}
