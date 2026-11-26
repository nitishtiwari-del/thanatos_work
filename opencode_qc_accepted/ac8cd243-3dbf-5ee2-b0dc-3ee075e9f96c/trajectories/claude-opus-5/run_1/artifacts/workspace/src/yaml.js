import { createApi } from './api.js';
import { yamlFormat } from './formats/yaml.js';

const api = createApi(yamlFormat);

export const {
  getConfigurationFilePath,
  load,
  loadOrElse,
  loadPath,
  store,
  storePath,
  storePathPerms,
  storePerms,
} = api;

export { ConfyError } from './errors.js';
export { changeConfigStrategy, ConfigStrategy } from './paths.js';
export { t } from './schema.js';

/** The file name extension of the configuration files this entry point reads and writes. */
export const EXTENSION = yamlFormat.extension;
