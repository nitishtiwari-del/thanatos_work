import { UsernameNotFoundError } from '../exception/webExceptions.js';

/**
 * `UserDetailsService`: loads the user behind a username, for both the access token filter and
 * the authentication manager.
 */
export class MyUserDetails {
  #userRepository;

  constructor(userRepository) {
    this.#userRepository = userRepository;
  }

  loadUserByUsername(username) {
    const appUser = this.#userRepository.findByUsername(username);

    if (appUser === null) {
      throw new UsernameNotFoundError(username);
    }

    if (appUser.appUserRoles === null) {
      // `User.withUsername(...).authorities(null)`; nothing handles it, so it is a 500.
      throw new TypeError('authorities cannot be null');
    }

    return {
      username,
      password: appUser.password,
      authorities: [...appUser.appUserRoles],
      accountExpired: false,
      accountLocked: false,
      credentialsExpired: false,
      disabled: false,
    };
  }
}
