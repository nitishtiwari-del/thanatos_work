import { UserRolesEnum } from '../shared/api-types';

import { buildUser } from '../testing/repositories';
import { UserRoles } from '../users/user-role.entity';
import { CaslFactory } from './casl.factory';

function withRole(role: UserRolesEnum) {
  return buildUser({
    roles: [Object.assign(new UserRoles(), { id: 1, role })],
  });
}

describe('CaslFactory', () => {
  const factory = new CaslFactory();

  it('is constructible without dependencies', () => {
    expect(factory).toBeDefined();
  });

  /**
   * The factory grants a conditional "update your own profile" rule but builds
   * the ability without a conditions matcher, so constructing an ability always
   * fails. This is the behaviour the API exposes today - the policy-protected
   * delete route answers with an internal error - and is pinned here so that
   * changing it is a deliberate decision rather than an accident.
   */
  it.each([UserRolesEnum.SUDO, UserRolesEnum.DEFAULT])(
    'cannot build an ability for a %s user because conditions have no matcher',
    (role) => {
      expect(() => factory.createForUser(withRole(role))).toThrow(
        'You need to pass "conditionsMatcher" option in order to restrict access by conditions',
      );
    },
  );

  it('cannot build an ability for a user without roles either', () => {
    expect(() => factory.createForUser(buildUser({ roles: [] }))).toThrow(
      'You need to pass "conditionsMatcher" option in order to restrict access by conditions',
    );
  });
});
