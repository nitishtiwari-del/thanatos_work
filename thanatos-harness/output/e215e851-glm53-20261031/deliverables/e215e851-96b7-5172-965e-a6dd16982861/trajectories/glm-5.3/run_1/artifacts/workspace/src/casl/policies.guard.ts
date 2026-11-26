import { User } from '../users/user.entity';
import { AppAbility, CaslFactory } from './casl.factory';
import { PolicyHandler } from './policy-handlers';

/**
 * Applies the policy handlers attached to a route to the authenticated user.
 * Every handler must allow the request, and building the ability itself fails
 * when a rule carries conditions — the pre-existing behaviour the service
 * exposes on the wire.
 */
export class PoliciesGuard {
  constructor(private readonly caslFactory: CaslFactory) {}

  canActivate(user: User, policyHandlers: PolicyHandler[]): boolean {
    const ability = this.caslFactory.createForUser(user);
    return policyHandlers.every((handler) =>
      this.execPolicyHandler(handler, ability),
    );
  }

  private execPolicyHandler(
    handler: PolicyHandler,
    ability: AppAbility,
  ): boolean {
    if (typeof handler === 'function') {
      return handler(ability);
    }
    return handler.handle(ability);
  }
}
