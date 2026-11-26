import {
  AbilityBuilder,
  ExtractSubjectType,
  InferSubjects,
  PureAbility,
} from '@casl/ability';

import { UserActionsEnum, UserRolesEnum } from '../shared/api-types';

import { User } from '../users/user.entity';

type Subjects = InferSubjects<typeof User> | 'all';

export type AppAbility = PureAbility<[UserActionsEnum, Subjects]>;

/**
 * Builds the ability set for a user. The `update` rule is restricted by a
 * username condition, which the ability engine only supports together with a
 * conditions matcher; building an ability from these rules therefore fails at
 * runtime, exactly as before.
 */
export class CaslFactory {
  createForUser(user: User): AppAbility {
    const { can, build } = new AbilityBuilder<AppAbility>(PureAbility);

    if (user.roles?.some(({ role }) => role === UserRolesEnum.SUDO)) {
      can(UserActionsEnum.Manage, 'all');
    } else {
      can(UserActionsEnum.Read, 'all');
    }

    can(UserActionsEnum.Update, User, { username: user.username });

    return build({
      detectSubjectType: (item) =>
        item.constructor as ExtractSubjectType<Subjects>,
    });
  }
}
