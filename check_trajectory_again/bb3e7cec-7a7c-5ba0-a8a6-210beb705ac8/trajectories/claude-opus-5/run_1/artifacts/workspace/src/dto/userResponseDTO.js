/** The user projection returned by `/users/me` and `/users/{username}`, in serialization order. */
export function userResponseDTO(appUser) {
  return {
    id: appUser.id,
    username: appUser.username,
    email: appUser.email,
    appUserRoles: appUser.appUserRoles,
  };
}
