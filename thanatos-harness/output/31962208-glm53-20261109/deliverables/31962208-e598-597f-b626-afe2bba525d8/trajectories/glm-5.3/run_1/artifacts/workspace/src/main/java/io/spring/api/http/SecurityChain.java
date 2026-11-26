package io.spring.api.http;

import io.micronaut.http.HttpStatus;
import io.micronaut.http.MutableHttpResponse;
import io.spring.core.service.JwtService;
import io.spring.core.user.User;
import io.spring.core.user.UserRepository;
import jakarta.inject.Singleton;
import java.util.Optional;

/**
 * The pieces of the original's security chain that show on the wire: the token authentication, the
 * authorization rules, the security headers and the 401 entry point.
 */
@Singleton
public class SecurityChain {

  private final UserRepository userRepository;
  private final JwtService jwtService;

  public SecurityChain(UserRepository userRepository, JwtService jwtService) {
    this.userRepository = userRepository;
    this.jwtService = jwtService;
  }

  /** Reads the Authorization header and stores the user it names, if the token is valid. */
  void authenticate(ApiRequest request) {
    String authorization = request.header("Authorization");
    if (authorization == null || !authorization.startsWith("Token ")) {
      return;
    }
    String token = authorization.substring("Token ".length()).trim();
    Optional<String> subject = jwtService.getSubFromToken(token);
    if (!subject.isPresent()) {
      return;
    }
    Optional<User> user = userRepository.findById(subject.get());
    if (!user.isPresent()) {
      return;
    }
    request.setUser(user.get());
  }

  /** True when the original's rules let the request through without an authenticated user. */
  boolean isPermitted(ApiRequest request) {
    String method = request.getMethod();
    String path = request.getPath();
    if ("OPTIONS".equals(method)) {
      return true;
    }
    if (path.equals("/graphiql") || path.equals("/graphql")) {
      return true;
    }
    if ("GET".equals(method) && path.equals("/articles/feed")) {
      return false;
    }
    if ("POST".equals(method) && (path.equals("/users") || path.equals("/users/login"))) {
      return true;
    }
    if ("GET".equals(method)
        && (articlesPath(path) || profilesPath(path) || path.equals("/tags"))) {
      return true;
    }
    return false;
  }

  /** The original's '/articles/**' pattern, which also matched the bare path. */
  private static boolean articlesPath(String path) {
    return path.equals("/articles") || path.startsWith("/articles/");
  }

  /** The original's '/profiles/**' pattern, which also matched the bare path. */
  private static boolean profilesPath(String path) {
    return path.equals("/profiles") || path.startsWith("/profiles/");
  }

  /** The security headers the original's header writer added to every response. */
  static void addSecurityHeaders(MutableHttpResponse<?> response) {
    response.header("X-Content-Type-Options", "nosniff");
    response.header("X-XSS-Protection", "1; mode=block");
    response.header("Cache-Control", "no-cache, no-store, max-age=0, must-revalidate");
    response.header("Pragma", "no-cache");
    response.header("Expires", "0");
    response.header("X-Frame-Options", "DENY");
  }

  /** The CORS Vary headers the original's CORS processor added to every response. */
  static void addVaryHeaders(MutableHttpResponse<?> response) {
    response.header("Vary", "Origin");
    response.header("Vary", "Access-Control-Request-Method");
    response.header("Vary", "Access-Control-Request-Headers");
  }

  /**
   * The 401 the original's entry point sent: empty, with the usual headers added by the pipeline.
   */
  static MutableHttpResponse<?> unauthorized() {
    return Responses.empty(HttpStatus.UNAUTHORIZED);
  }
}
