import { UserActionsEnum, UserRolesEnum } from '../shared/api-types';
import { User } from '../users/user.entity';
import { CaslFactory } from './casl.factory';

function sudoUser(): User {
  return { roles: [{ role: UserRolesEnum.SUDO }] } as unknown as User;
}

function defaultUser(): User {
  return { roles: [{ role: UserRolesEnum.DEFAULT }] } as unknown as User;
}

describe('CaslFactory', () => {
  it('is defined', () => {
    expect(new CaslFactory()).toBeDefined();
  });

  it('fails to build an ability because its rules carry conditions', () => {
    const factory = new CaslFactory();

    expect(() => factory.createForUser(sudoUser())).toThrow(
      /conditionsMatcher/,
    );
  });

  it('fails the same way for a user without the sudo role', () => {
    const factory = new CaslFactory();
    expect(() => factory.createForUser(defaultUser())).toThrow(
      /conditionsMatcher/,
    );
  });

  it('keeps the action and subject types the service uses', () => {
    expect(UserActionsEnum.Delete).toBe('delete');
    expect(UserActionsEnum.Manage).toBe('manage');
    expect(UserActionsEnum.Update).toBe('update');
    expect(UserActionsEnum.Read).toBe('read');
  });
});
