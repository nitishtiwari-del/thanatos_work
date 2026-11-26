/** The granted authorities of the application, in declaration order. */
export const AppUserRole = Object.freeze({
  ROLE_ADMIN: 'ROLE_ADMIN',
  ROLE_CLIENT: 'ROLE_CLIENT',
});

/** Enum constants in ordinal order, which is how a numeric JSON value selects one. */
export const APP_USER_ROLES = Object.freeze([AppUserRole.ROLE_ADMIN, AppUserRole.ROLE_CLIENT]);
