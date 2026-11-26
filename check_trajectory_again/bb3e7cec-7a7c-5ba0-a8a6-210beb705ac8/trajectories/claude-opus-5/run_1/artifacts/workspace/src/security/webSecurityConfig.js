import { compilePathPattern, matchesAny } from '../web/pathPattern.js';

/**
 * The authorization rules of `WebSecurityConfig#filterChain`:
 *
 *   .requestMatchers("/users/signin", "/users/signup", "/users/refresh", "/users/logout").permitAll()
 *   .requestMatchers("/h2-console/**").permitAll()
 *   .requestMatchers("/v3/api-docs/**", "/swagger-ui/**", "/swagger-ui.html").permitAll()
 *   .anyRequest().authenticated()
 *
 * The matchers run against the parsed path, so they are unaffected by path parameters and see
 * percent-decoded segments. Note what the patterns do *not* cover: `/v3/api-docs.yaml` is a
 * single segment and therefore not matched by `/v3/api-docs/**`, so the YAML document — unlike
 * the JSON one — requires an authenticated caller.
 */
const PERMIT_ALL_PATTERNS = [
  '/users/signin',
  '/users/signup',
  '/users/refresh',
  '/users/logout',
  // Kept from the original configuration: the database console it opened up is a Java servlet
  // application and has no equivalent here, but the rule is part of the public contract.
  '/h2-console/**',
  '/v3/api-docs/**',
  '/swagger-ui/**',
  '/swagger-ui.html',
].map(compilePathPattern);

export function isPermitAll(segments) {
  return matchesAny(PERMIT_ALL_PATTERNS, segments);
}

/** `hasRole('ROLE_X')`: the authority must be among the ones granted to the authentication. */
export function hasAnyRole(authentication, roles) {
  if (authentication === null) {
    return false;
  }
  return authentication.authorities.some((authority) => roles.includes(authority));
}
