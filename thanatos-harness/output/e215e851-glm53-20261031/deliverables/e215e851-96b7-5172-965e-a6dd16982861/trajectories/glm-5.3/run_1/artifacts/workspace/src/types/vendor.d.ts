/**
 * Type declarations for the untyped JavaScript packages the service depends on.
 */

declare module 'swagger-ui-dist/absolute-path.js' {
  /** Returns the absolute path of the bundled Swagger UI assets. */
  export default function absolutePath(): string;
}

declare module 'mime' {
  /** Maps file names and extensions to their media type. */
  export function getType(path: string): string | null;

  /** Maps a media type to its preferred file extension. */
  export function getExtension(type: string): string | null;

  export function define(mapping: Record<string, string>): void;
}
