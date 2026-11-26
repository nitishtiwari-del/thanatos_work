package io.spring.graphql;

import com.fasterxml.jackson.databind.ObjectMapper;
import jakarta.inject.Singleton;

/**
 * The mapper the original's GraphQL transport used: a plain one, without the root unwrapping the
 * MVC layer's mapper needed to read its wrapped request bodies.
 */
@Singleton
public class GraphqlJson {

  private final ObjectMapper objectMapper =
      new ObjectMapper().registerModule(new io.spring.JacksonCustomizations.RealWorldModules());

  public ObjectMapper mapper() {
    return objectMapper;
  }
}
