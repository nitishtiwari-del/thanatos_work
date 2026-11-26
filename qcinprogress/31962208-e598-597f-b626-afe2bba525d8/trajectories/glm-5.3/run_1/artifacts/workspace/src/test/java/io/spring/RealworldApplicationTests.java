package io.spring;

import io.micronaut.runtime.server.EmbeddedServer;
import io.micronaut.test.extensions.junit5.annotation.MicronautTest;
import io.micronaut.test.support.TestPropertyProvider;
import jakarta.inject.Inject;
import java.util.Map;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.TestInstance;

@MicronautTest
@TestInstance(TestInstance.Lifecycle.PER_CLASS)
public class RealworldApplicationTests implements TestPropertyProvider {

  @Inject EmbeddedServer server;

  /**
   * The properties the original's test profile set: the port of the embedded server and the
   * database its tests ran on.
   */
  public Map<String, String> getProperties() {
    return Map.of(
        "micronaut.server.port", "-1",
        "datasource.url", "jdbc:sqlite::memory:");
  }

  @Test
  public void contextLoads() {
    server.getPort();
  }
}
