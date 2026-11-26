package io.spring.graphql.types;

/** A comment as the original's GraphQL schema defines it. */
public class Comment {
  private final String id;
  private final String body;
  private final String createdAt;
  private final String updatedAt;

  public Comment(String id, String body, String createdAt, String updatedAt) {
    this.id = id;
    this.body = body;
    this.createdAt = createdAt;
    this.updatedAt = updatedAt;
  }

  public String getId() {
    return id;
  }

  public String getBody() {
    return body;
  }

  public String getCreatedAt() {
    return createdAt;
  }

  public String getUpdatedAt() {
    return updatedAt;
  }
}
