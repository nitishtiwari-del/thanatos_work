import { authResponseDTO } from '../dto/authResponseDTO.js';
import { CustomException } from '../exception/customException.js';
import { BadCredentialsError, UsernameNotFoundError } from '../exception/webExceptions.js';
import { logger } from '../logging.js';

const TOKEN_TYPE = 'Bearer';

export class UserService {
  #userRepository;
  #passwordEncoder;
  #jwtTokenProvider;
  #myUserDetails;
  #refreshTokenService;

  constructor({
    userRepository,
    passwordEncoder,
    jwtTokenProvider,
    myUserDetails,
    refreshTokenService,
  }) {
    this.#userRepository = userRepository;
    this.#passwordEncoder = passwordEncoder;
    this.#jwtTokenProvider = jwtTokenProvider;
    this.#myUserDetails = myUserDetails;
    this.#refreshTokenService = refreshTokenService;
  }

  async signin(username, password) {
    try {
      await this.#authenticate(username, password);
      logger.info(`User signed in: ${username}`);
    } catch (error) {
      if (error instanceof BadCredentialsError || error instanceof UsernameNotFoundError) {
        throw new CustomException('Invalid username/password supplied', 422);
      }
      throw error;
    }
    return this.#issueTokens(this.#userRepository.findByUsername(username));
  }

  async signup(appUser) {
    const created = await this.register(appUser);
    return this.#issueTokens(created);
  }

  /** Persists a new user without issuing tokens, e.g. when seeding demo accounts on startup. */
  async register(appUser) {
    if (this.#userRepository.existsByUsername(appUser.username)) {
      throw new CustomException('Username is already in use', 422);
    }
    appUser.password = await this.#passwordEncoder.encode(appUser.password);
    this.#userRepository.save(appUser);
    logger.info(`User signed up: ${appUser.username}`);
    return appUser;
  }

  delete(username) {
    this.#refreshTokenService.deleteAllForUser(username);
    this.#userRepository.deleteByUsername(username);
  }

  search(username) {
    const appUser = this.#userRepository.findByUsername(username);
    if (appUser === null) {
      throw new CustomException("The user doesn't exist", 404);
    }
    return appUser;
  }

  whoami(request) {
    const token = this.#jwtTokenProvider.resolveToken(request);
    if (token === null) {
      throw new CustomException('Missing or invalid Authorization header', 401);
    }
    const appUser = this.#userRepository.findByUsername(this.#jwtTokenProvider.getUsername(token));
    if (appUser === null) {
      throw new CustomException("The user doesn't exist", 404);
    }
    return appUser;
  }

  /**
   * Exchanges a refresh token for a fresh token pair. The presented refresh token is consumed:
   * a new one is returned and must replace it on the client.
   */
  refresh(refreshToken) {
    const rotation = this.#refreshTokenService.rotate(refreshToken);

    const appUser = this.#userRepository.findByUsername(rotation.username);
    if (appUser === null) {
      throw new CustomException("The user doesn't exist", 404);
    }

    const accessToken = this.#jwtTokenProvider.createToken(appUser.username, appUser.appUserRoles);
    logger.info(`Refreshed tokens for user: ${appUser.username}`);
    return authResponseDTO(
      accessToken,
      rotation.newRefreshToken,
      TOKEN_TYPE,
      this.#jwtTokenProvider.validityInSeconds,
    );
  }

  /** Revokes a refresh token so it can no longer be exchanged. */
  logout(refreshToken) {
    this.#refreshTokenService.revoke(refreshToken);
  }

  /** The `AuthenticationManager`: a missing user is reported as bad credentials, not as absent. */
  async #authenticate(username, password) {
    let userDetails = null;
    try {
      userDetails = this.#myUserDetails.loadUserByUsername(username);
    } catch (error) {
      if (error instanceof UsernameNotFoundError) {
        throw new BadCredentialsError();
      }
      throw error;
    }
    if (!(await this.#passwordEncoder.matches(password, userDetails.password))) {
      throw new BadCredentialsError();
    }
  }

  #issueTokens(appUser) {
    const accessToken = this.#jwtTokenProvider.createToken(appUser.username, appUser.appUserRoles);
    const refreshToken = this.#refreshTokenService.issue(appUser.username);
    return authResponseDTO(
      accessToken,
      refreshToken,
      TOKEN_TYPE,
      this.#jwtTokenProvider.validityInSeconds,
    );
  }
}
