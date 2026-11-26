import { DataSource } from 'typeorm';

import { AppConfig } from '../config/config';
import { UserRoles } from '../users/user-role.entity';
import { User } from '../users/user.entity';

/**
 * Creates the TypeORM connection. In development the schema is synchronised
 * from the entities and SQL is logged, mirroring the service's own migrations
 * behaviour; in production the existing tables are used as they are.
 */
export function buildDataSource(config: AppConfig): DataSource {
  return new DataSource({
    type: config.DB_TYPE,
    host: config.DB_HOST,
    port: config.DB_PORT,
    username: config.DB_USERNAME,
    password: config.DB_PASSWORD,
    database: config.DB_DATABASE,
    synchronize: config.APP_ENV === 'development',
    entities: [User, UserRoles],
    logging: config.APP_ENV === 'development',
  });
}
