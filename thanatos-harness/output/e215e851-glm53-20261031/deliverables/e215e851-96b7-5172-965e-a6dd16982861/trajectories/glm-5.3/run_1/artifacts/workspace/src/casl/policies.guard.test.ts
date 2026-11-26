import { User } from '../users/user.entity';
import { CaslFactory } from './casl.factory';
import { DeleteUserPolicyHandler } from './policy-handlers';
import { PoliciesGuard } from './policies.guard';

function user(): User {
  return { roles: [{ role: 'SUDO' }] } as unknown as User;
}

describe('PoliciesGuard', () => {
  it('is defined', () => {
    expect(new PoliciesGuard(new CaslFactory())).toBeDefined();
  });

  it('throws while building the ability, like the service always has', () => {
    const guard = new PoliciesGuard(new CaslFactory());
    expect(() =>
      guard.canActivate(user(), [new DeleteUserPolicyHandler()]),
    ).toThrow(/conditionsMatcher/);
  });

  it('throws for any policy handler, because the ability cannot be built', () => {
    const guard = new PoliciesGuard(new CaslFactory());
    expect(() => guard.canActivate(user(), [() => true])).toThrow(
      /conditionsMatcher/,
    );
    expect(() => guard.canActivate(user(), [() => false])).toThrow(
      /conditionsMatcher/,
    );
  });

  it('throws even when no handler is attached', () => {
    const guard = new PoliciesGuard(new CaslFactory());
    expect(() => guard.canActivate(user(), [])).toThrow(/conditionsMatcher/);
  });
});
