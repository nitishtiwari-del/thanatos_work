import { AbilityBuilder, PureAbility } from '@casl/ability';
import type { NextFunction, Request, Response } from 'express';

import { UserActionsEnum, UserRolesEnum } from '../shared/api-types';

import { ForbiddenException } from '../http/exceptions';
import { buildUser } from '../testing/repositories';
import { UserRoles } from '../users/user-role.entity';
import { AppAbility, CaslFactory } from './casl.factory';
import { policiesGuard } from './policies.guard';
import { DeleteUserPolicyHandler, PolicyHandler } from './policy-handlers';

/**
 * Factory that builds a condition-free ability, so the guard's own logic can
 * be exercised against a real CASL ability.
 */
class UnconditionalCaslFactory extends CaslFactory {
  constructor(private readonly action: UserActionsEnum) {
    super();
  }

  override createForUser(): AppAbility {
    const { can, build } = new AbilityBuilder<AppAbility>(PureAbility);
    can(this.action, 'all');
    return build();
  }
}

function runGuard(factory: CaslFactory, handlers: PolicyHandler[]): unknown {
  const guard = policiesGuard(factory, ...handlers);
  const req = {
    user: buildUser({
      roles: [
        Object.assign(new UserRoles(), { id: 1, role: UserRolesEnum.SUDO }),
      ],
    }),
  } as unknown as Request;

  let forwarded: unknown = 'next was not called';
  const next = ((error?: unknown) => {
    forwarded = error;
  }) as NextFunction;

  guard(req, {} as Response, next);
  return forwarded;
}

describe('policiesGuard', () => {
  const allowAll = new UnconditionalCaslFactory(UserActionsEnum.Manage);
  const readOnly = new UnconditionalCaslFactory(UserActionsEnum.Read);

  it('passes the request on when every policy holds', () => {
    expect(runGuard(allowAll, [() => true, () => true])).toBeUndefined();
  });

  it('rejects the request when any policy fails', () => {
    expect(runGuard(allowAll, [() => true, () => false])).toBeInstanceOf(
      ForbiddenException,
    );
  });

  it('passes the request on when no policy is attached', () => {
    expect(runGuard(allowAll, [])).toBeUndefined();
  });

  it('evaluates object-shaped handlers against the caller ability', () => {
    const handler = new DeleteUserPolicyHandler();

    expect(runGuard(allowAll, [handler])).toBeUndefined();
    expect(runGuard(readOnly, [handler])).toBeInstanceOf(ForbiddenException);
  });

  it('surfaces a failure to build the ability instead of silently allowing', () => {
    expect(() => runGuard(new CaslFactory(), [() => true])).toThrow(
      'You need to pass "conditionsMatcher" option in order to restrict access by conditions',
    );
  });
});
