package io.spring.graphql.types;

/** A user as the original's GraphQL schema defines it. */
public class User {
  private final String email;
  private final String username;
  private final String token;

  public User(String email, String username, String token) {
    this.email = email;
    this.username = username;
    this.token = token;
  }

  public String getEmail() {
    return email;
  }

  public String getUsername() {
    return username;
  }

  public String getToken() {
    return token;
  }
}
