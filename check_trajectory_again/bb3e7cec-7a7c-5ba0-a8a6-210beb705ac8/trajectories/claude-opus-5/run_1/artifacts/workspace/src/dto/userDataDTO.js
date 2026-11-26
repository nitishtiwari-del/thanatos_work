import { APP_USER_ROLES } from '../model/appUserRole.js';
import { MethodArgumentNotValidError } from '../exception/webExceptions.js';
import { bindEnumList, bindString, JsonBindError } from '../web/json.js';
import { hasSize, isEmail, isNotBlank } from './validation.js';

/**
 * The signup request body.
 *
 *   username  @NotBlank @Size(min = 4, max = 255, message = "Minimum username length: 4 characters")
 *   email     @NotBlank @Email
 *   password  @NotBlank @Size(min = 8, message = "Minimum password length: 8 characters")
 *   appUserRoles  List<AppUserRole>
 */
export function readUserDataDTO(json) {
  if (json.kind !== 'object') {
    throw new JsonBindError(
      `Cannot deserialize value of type \`murraco.dto.UserDataDTO\` from ${json.kind}`,
    );
  }
  const read = (name, binder) =>
    json.entries.has(name) ? binder(json.entries.get(name), name) : null;

  return {
    username: read('username', bindString),
    email: read('email', bindString),
    password: read('password', bindString),
    appUserRoles: read('appUserRoles', (value, name) =>
      bindEnumList(value, APP_USER_ROLES, name, 'murraco.model.AppUserRole'),
    ),
  };
}

/** Throws on the first constraint violation, which is the one the handler reports. */
export function validateUserDataDTO(user) {
  if (!isNotBlank(user.username)) {
    throw new MethodArgumentNotValidError('username', 'must not be blank');
  }
  if (!hasSize(user.username, { min: 4, max: 255 })) {
    throw new MethodArgumentNotValidError('username', 'Minimum username length: 4 characters');
  }
  if (!isNotBlank(user.email)) {
    throw new MethodArgumentNotValidError('email', 'must not be blank');
  }
  if (!isEmail(user.email)) {
    throw new MethodArgumentNotValidError('email', 'must be a well-formed email address');
  }
  if (!isNotBlank(user.password)) {
    throw new MethodArgumentNotValidError('password', 'must not be blank');
  }
  if (!hasSize(user.password, { min: 8 })) {
    throw new MethodArgumentNotValidError('password', 'Minimum password length: 8 characters');
  }
}
