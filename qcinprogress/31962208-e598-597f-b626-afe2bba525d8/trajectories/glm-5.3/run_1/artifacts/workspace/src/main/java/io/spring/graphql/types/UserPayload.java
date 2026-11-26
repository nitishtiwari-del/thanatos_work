package io.spring.graphql.types;

/** The payload of the user mutations. */
public class UserPayload implements UserResult {
  private final User user;

  public UserPayload(User user) {
    this.user = user;
  }

  public User getUser() {
    return user;
  }
}
