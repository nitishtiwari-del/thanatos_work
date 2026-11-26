import { DataSource, DataSourceOptions } from 'typeorm';

import { AppConfig } from '../config/config.service';
import { UserRoles } from '../users/user-role.entity';
import { User } from '../users/user.entity';

/**
 * Builds the TypeORM data source for the configured database.
 *
 * Schema synchronisation and SQL logging are development conveniences and stay
 * switched off everywhere else.
 */
export function createDataSource(config: AppConfig): DataSource {
  const isDevelopment = config.APP_ENV === 'development';

  return new DataSource({
    type: config.DB_TYPE,
    host: config.DB_HOST,
    port: config.DB_PORT,
    username: config.DB_USERNAME,
    password: config.DB_PASSWORD,
    database: config.DB_DATABASE,
    synchronize: isDevelopment,
    logging: isDevelopment,
    entities: [User, UserRoles],
  } as DataSourceOptions);
}
