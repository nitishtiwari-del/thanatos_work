package io.spring.graphql;

import com.fasterxml.jackson.databind.ObjectMapper;
import graphql.schema.DataFetchingEnvironment;
import jakarta.inject.Singleton;

/**
 * The input objects of the original's schema, read from the arguments the way its input conversion
 * did: the argument value converted into the input type's fields.
 */
@Singleton
public class GraphqlInputs {

  private final ObjectMapper objectMapper;

  public GraphqlInputs(GraphqlJson json) {
    this.objectMapper = json.mapper();
  }

  public <T> T get(DataFetchingEnvironment environment, String name, Class<T> type) {
    return objectMapper.convertValue(environment.getArgument(name), type);
  }
}
