import type { RouteOptions } from '../http/router';
import { PolicyHandler } from './policy-handlers';

/**
 * Attaches policy handlers to a route. The route table stores them and the
 * policy guard runs them against the authenticated user's abilities.
 */
export function CheckPolicies(
  ...handlers: PolicyHandler[]
): Pick<RouteOptions, 'policyHandlers'> {
  return { policyHandlers: handlers };
}
