import { readRefreshRequestDTO, validateRefreshRequestDTO } from '../dto/refreshRequestDTO.js';
import { readUserDataDTO, validateUserDataDTO } from '../dto/userDataDTO.js';
import { userResponseDTO } from '../dto/userResponseDTO.js';
import { AppUser } from '../model/appUser.js';
import { AppUserRole } from '../model/appUserRole.js';

/**
 * `UserController`, mapped under `/users`.
 *
 * Each route carries what the annotations on the Java method declared: the HTTP method and path,
 * the roles `@PreAuthorize` requires, the status of a successful response and how the return
 * value is written.
 */
export function userControllerRoutes(userService) {
  return [
    {
      method: 'POST',
      pattern: '/users/signin',
      returns: 'json',
      invoke: (ctx) =>
        userService.signin(ctx.requestParam('username'), ctx.requestParam('password')),
    },
    {
      method: 'POST',
      pattern: '/users/signup',
      returns: 'json',
      invoke: (ctx) => {
        const user = ctx.requestBody(readUserDataDTO, validateUserDataDTO);
        return userService.signup(AppUser.of(user));
      },
    },
    {
      method: 'DELETE',
      pattern: '/users/{username}',
      returns: 'string',
      preAuthorize: [AppUserRole.ROLE_ADMIN],
      invoke: (ctx) => {
        const username = ctx.pathVariable('username');
        userService.delete(username);
        return username;
      },
    },
    {
      method: 'GET',
      pattern: '/users/{username}',
      returns: 'json',
      preAuthorize: [AppUserRole.ROLE_ADMIN],
      invoke: (ctx) => userResponseDTO(userService.search(ctx.pathVariable('username'))),
    },
    {
      method: 'GET',
      pattern: '/users/me',
      returns: 'json',
      preAuthorize: [AppUserRole.ROLE_ADMIN, AppUserRole.ROLE_CLIENT],
      invoke: (ctx) => userResponseDTO(userService.whoami(ctx.request)),
    },
    {
      method: 'POST',
      pattern: '/users/refresh',
      returns: 'json',
      invoke: (ctx) =>
        userService.refresh(
          ctx.requestBody(readRefreshRequestDTO, validateRefreshRequestDTO).refreshToken,
        ),
    },
    {
      method: 'POST',
      pattern: '/users/logout',
      returns: 'none',
      status: 204,
      invoke: (ctx) => {
        userService.logout(
          ctx.requestBody(readRefreshRequestDTO, validateRefreshRequestDTO).refreshToken,
        );
      },
    },
  ];
}
