/**
 * Marks a route as reachable without a bearer token. The route table carries
 * this flag through to the authentication guard.
 */
export const IS_PUBLIC_KEY = 'isPublic';

export interface PublicMetadata {
  [IS_PUBLIC_KEY]: true;
}

export const Public = (): PublicMetadata => ({ [IS_PUBLIC_KEY]: true });
