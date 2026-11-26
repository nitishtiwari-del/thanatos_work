package io.spring.graphql;

import graphql.schema.DataFetchingEnvironment;
import io.spring.core.user.User;
import java.util.Optional;

/** What the data fetchers need from the current request: the authenticated user and its token. */
public class GraphqlContext {
  private final User user;
  private final String authorization;

  public GraphqlContext(User user, String authorization) {
    this.user = user;
    this.authorization = authorization;
  }

  /** The user of the request, or empty when the request is anonymous. */
  public Optional<User> currentUser() {
    return Optional.ofNullable(user);
  }

  /** The Authorization header value, or null when the request did not send one. */
  public String authorization() {
    return authorization;
  }

  public static GraphqlContext of(DataFetchingEnvironment environment) {
    Object context = environment.getContext();
    return context instanceof GraphqlContext
        ? (GraphqlContext) context
        : new GraphqlContext(null, null);
  }
}
