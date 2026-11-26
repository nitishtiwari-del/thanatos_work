/** A user account. `id` is assigned by the store when the row is inserted. */
export class AppUser {
  id = null;
  username = null;
  email = null;
  password = null;
  appUserRoles = null;

  static of({ username = null, email = null, password = null, appUserRoles = null } = {}) {
    const user = new AppUser();
    user.username = username;
    user.email = email;
    user.password = password;
    user.appUserRoles = appUserRoles;
    return user;
  }
}
