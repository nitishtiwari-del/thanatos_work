package io.spring.api;

import static io.restassured.RestAssured.baseURI;
import static org.mockito.ArgumentMatchers.eq;
import static org.mockito.Mockito.mock;
import static org.mockito.Mockito.when;

import io.micronaut.runtime.server.EmbeddedServer;
import io.micronaut.test.support.TestPropertyProvider;
import io.restassured.RestAssured;
import io.spring.application.data.UserData;
import io.spring.core.service.JwtService;
import io.spring.core.user.User;
import io.spring.core.user.UserRepository;
import io.spring.infrastructure.mybatis.readservice.UserReadService;
import jakarta.inject.Inject;
import java.util.Map;
import java.util.Optional;
import org.junit.jupiter.api.BeforeEach;

/**
 * The tests the original ran with its current user mocked into its security chain, here answered by
 * the service itself with the same mocked beans.
 */
abstract class TestWithCurrentUser implements TestPropertyProvider {

  @Inject protected EmbeddedServer server;

  protected final UserRepository userRepository = mock(UserRepository.class);

  protected final UserReadService userReadService = mock(UserReadService.class);

  protected final JwtService jwtService = mock(JwtService.class);

  protected User user;
  protected UserData userData;
  protected String token;
  protected String email;
  protected String username;
  protected String defaultAvatar;

  /**
   * The properties the original's test profile set: the port of the embedded server and the
   * database its slice tests ran on.
   */
  public Map<String, String> getProperties() {
    return Map.of(
        "micronaut.server.port", "-1",
        "datasource.url", "jdbc:sqlite::memory:");
  }

  protected void userFixture() {
    email = "john@jacob.com";
    username = "johnjacob";
    defaultAvatar = "https://static.productionready.io/images/smiley-cyrus.jpg";

    user = new User(email, username, "123", "", defaultAvatar);
    when(userRepository.findByUsername(eq(username))).thenReturn(Optional.of(user));
    when(userRepository.findById(eq(user.getId()))).thenReturn(Optional.of(user));

    userData = new UserData(user.getId(), email, username, "", defaultAvatar);
    when(userReadService.findById(eq(user.getId()))).thenReturn(userData);

    token = "token";
    when(jwtService.getSubFromToken(eq(token))).thenReturn(Optional.of(user.getId()));
  }

  @BeforeEach
  public void setUp() throws Exception {
    userFixture();
    baseURI = "http://localhost";
    RestAssured.port = server.getPort();
  }
}
