package io.spring.graphql.types;

/** One edge of the comments connection. */
public class CommentEdge {
  private final String cursor;
  private final Comment node;

  public CommentEdge(String cursor, Comment node) {
    this.cursor = cursor;
    this.node = node;
  }

  public String getCursor() {
    return cursor;
  }

  public Comment getNode() {
    return node;
  }
}
