import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';

import { EXTENSION, t } from 'confy';

/** The configuration used by the ported tests. */
export const exampleConfig = t.struct('ExampleConfig', { name: t.string(), count: t.usize() });

/** The default value of `exampleConfig`. */
export const exampleDefault = { name: '', count: 0 };

/** Run a test function with a temporary config path as fixture. */
export function withConfigPath(testFn) {
  const configDir = fs.mkdtempSync(path.join(os.tmpdir(), 'confy-test-'));
  try {
    // configPath should roughly correspond to the result of
    // `getConfigurationFilePath('example-app', 'example-config')`.
    const configPath = path.join(configDir, 'example-app', `example-config.${EXTENSION}`);
    testFn(configPath);
  } finally {
    fs.rmSync(configDir, { recursive: true, force: true });
  }
}

/** Remove a directory and everything in it, if it is there. */
export function removeDirectory(directory) {
  fs.rmSync(directory, { recursive: true, force: true });
}
