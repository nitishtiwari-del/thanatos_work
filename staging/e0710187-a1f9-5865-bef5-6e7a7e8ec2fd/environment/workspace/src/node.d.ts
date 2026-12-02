// Minimal ambient declarations for the Node surface this replayer uses. The
// warmed image carries @types/node in its npm cache, but installing it would
// grow a node_modules tree into the migrated workspace that C1-MIGRATION-ABSENCE
// would then have to reason about. Declaring exactly the APIs the CLI touches
// keeps the build self-contained and the migrated tree minimal.

declare const process: {
  argv: string[]
  exit(code: number): never
  stdout: { write(text: string): void }
  stderr: { write(text: string): void }
}

declare module 'fs' {
  export function readFileSync(path: number | string, encoding: string): string
}

declare const module: { exports: unknown }
declare function require(name: string): any
