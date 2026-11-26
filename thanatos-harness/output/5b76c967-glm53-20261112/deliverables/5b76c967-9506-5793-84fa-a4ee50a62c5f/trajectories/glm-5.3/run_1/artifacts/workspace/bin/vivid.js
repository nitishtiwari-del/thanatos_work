#!/usr/bin/env node
// vivid: generate LS_COLORS from a theme.

import path from 'node:path';
import { fileURLToPath } from 'node:url';

import { main } from '../src/main.js';

// The bundled database (`config/filetypes.yml`) and the bundled themes
// (`themes/`) are found relative to the program.
const programDir = path.dirname(fileURLToPath(import.meta.url));
const root = path.resolve(programDir, '..');

main(process.stdout, process.stderr, root);
