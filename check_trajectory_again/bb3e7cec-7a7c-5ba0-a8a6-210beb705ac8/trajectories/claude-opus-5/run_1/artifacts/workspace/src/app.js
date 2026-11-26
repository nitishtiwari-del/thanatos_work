import { createServer } from 'node:http';

import { errorControllerRoutes } from './controller/errorController.js';
import { userControllerRoutes } from './controller/userController.js';
import { CustomException } from './exception/customException.js';
import { resolveExceptionStatus } from './exception/globalExceptionHandler.js';
import { logger } from './logging.js';
import { AppUser } from './model/appUser.js';
import { AppUserRole } from './model/appUserRole.js';
import { documentationRoutes } from './openapi/swaggerResources.js';
import { RefreshTokenRepository } from './repository/refreshTokenRepository.js';
import { UserRepository } from './repository/userRepository.js';
import { JwtTokenFilter } from './security/jwtTokenFilter.js';
import { JwtTokenProvider } from './security/jwtTokenProvider.js';
import { MyUserDetails } from './security/myUserDetails.js';
import { BCryptPasswordEncoder } from './security/passwordEncoder.js';
import { isPermitAll } from './security/webSecurityConfig.js';
import { RefreshTokenService } from './service/refreshTokenService.js';
import { UserService } from './service/userService.js';
import { Dispatcher } from './web/dispatcher.js';
import { BadRequestTargetError, parseQuery, parseRequestTarget } from './web/requestPath.js';
import { ServletResponse } from './web/servletResponse.js';

/** The methods the dispatcher servlet declares; `TRACE` is not among the ones it allows. */
const TRACE_ALLOW_HEADER = 'GET, HEAD, POST, PUT, DELETE, OPTIONS';

/** Bodies larger than this are refused rather than buffered. */
const MAX_REQUEST_BODY = 10 * 1024 * 1024;

/**
 * Builds the application: the beans, the filter chain and the HTTP server.
 *
 * The request goes through the same stages as in the original — the container validates the
 * request target, the security filter chain authenticates and authorizes, and the dispatcher
 * resolves a handler — and every failure is reported the way `sendError` reported it there: with
 * the status of the failure and an empty body.
 */
export function createApp(properties) {
  const userRepository = new UserRepository();
  const refreshTokenRepository = new RefreshTokenRepository();
  const passwordEncoder = new BCryptPasswordEncoder(12);
  const myUserDetails = new MyUserDetails(userRepository);
  const jwtTokenProvider = new JwtTokenProvider({
    secretKey: properties.secretKey,
    validityInMilliseconds: properties.validityInMilliseconds,
    myUserDetails,
  });
  const refreshTokenService = new RefreshTokenService({
    refreshTokenRepository,
    refreshValidityInMilliseconds: properties.refreshValidityInMilliseconds,
  });
  const userService = new UserService({
    userRepository,
    passwordEncoder,
    jwtTokenProvider,
    myUserDetails,
    refreshTokenService,
  });

  const jwtTokenFilter = new JwtTokenFilter(jwtTokenProvider);
  const dispatcher = new Dispatcher([
    ...userControllerRoutes(userService),
    ...documentationRoutes(),
    ...errorControllerRoutes(),
  ]);

  const server = createServer((request, response) => {
    handle({ request, response, jwtTokenFilter, dispatcher });
  });
  // The container advertises its keep-alive timeout, which is 60 seconds by default.
  server.keepAliveTimeout = 60_000;

  return { server, userRepository, refreshTokenRepository, userService, jwtTokenProvider };
}

/**
 * Creates the demo accounts, as the `CommandLineRunner` did on every start.
 */
export async function seedDemoUsers({ userRepository, userService }) {
  if (!userRepository.existsByUsername('admin')) {
    await userService.register(
      AppUser.of({
        username: 'admin',
        password: 'admin123456',
        email: 'admin@email.com',
        appUserRoles: [AppUserRole.ROLE_ADMIN],
      }),
    );
  }
  if (!userRepository.existsByUsername('client')) {
    await userService.register(
      AppUser.of({
        username: 'client',
        password: 'client123456',
        email: 'client@email.com',
        appUserRoles: [AppUserRole.ROLE_CLIENT],
      }),
    );
  }
}

async function handle({ request, response, jwtTokenFilter, dispatcher }) {
  const servletResponse = new ServletResponse(request, response);
  try {
    await service({ request, servletResponse, jwtTokenFilter, dispatcher });
  } catch (error) {
    // An exception escaping the filter chain never reaches the handler advice; the container
    // reports it as a 500.
    logger.error('Request processing failed', error);
    servletResponse.sendError(500);
  }
}

async function service({ request, servletResponse, jwtTokenFilter, dispatcher }) {
  let target;
  try {
    target = parseRequestTarget(request.url);
  } catch (error) {
    if (error instanceof BadRequestTargetError) {
      logger.debug(`Rejected request target: ${error.message}`);
      servletResponse.sendContainerError(400, [['Connection', 'close']]);
      return;
    }
    throw error;
  }

  if (request.method === 'TRACE') {
    // `Connector#allowTrace` is false by default, so the container rejects it before the servlet.
    servletResponse.sendContainerError(405, [['Allow', TRACE_ALLOW_HEADER]]);
    return;
  }

  const body = await readBody(request);
  if (body === null) {
    servletResponse.sendContainerError(400, [['Connection', 'close']]);
    return;
  }

  const servletRequest = {
    method: request.method,
    rawPath: target.rawPath,
    segments: target.segments,
    query: parseQuery(target.queryString),
    headers: request.headers,
    body,
  };

  // --- Security filter chain -------------------------------------------------------------
  let authentication = null;
  if (!jwtTokenFilter.shouldNotFilter(servletRequest.rawPath)) {
    try {
      authentication = jwtTokenFilter.authenticate(servletRequest);
    } catch (error) {
      if (error instanceof CustomException) {
        servletResponse.sendError(error.httpStatus);
        return;
      }
      throw error;
    }
  }
  if (authentication === null && !isPermitAll(servletRequest.segments)) {
    // `Http403ForbiddenEntryPoint`, the entry point of a configuration with no login mechanism.
    servletResponse.sendError(403);
    return;
  }

  // --- Dispatcher servlet ----------------------------------------------------------------
  try {
    await dispatcher.dispatch(servletRequest, servletResponse, authentication);
  } catch (error) {
    servletResponse.sendError(resolveExceptionStatus(error));
  }
}

function readBody(request) {
  return new Promise((resolve, reject) => {
    const chunks = [];
    let length = 0;
    request.on('data', (chunk) => {
      length += chunk.length;
      if (length > MAX_REQUEST_BODY) {
        resolve(null);
        request.destroy();
        return;
      }
      chunks.push(chunk);
    });
    request.on('end', () => resolve(Buffer.concat(chunks)));
    request.on('error', reject);
  });
}
