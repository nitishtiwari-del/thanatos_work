package io.spring.graphql.types;

/** One edge of the articles connection. */
public class ArticleEdge {
  private final String cursor;
  private final Article node;

  public ArticleEdge(String cursor, Article node) {
    this.cursor = cursor;
    this.node = node;
  }

  public String getCursor() {
    return cursor;
  }

  public Article getNode() {
    return node;
  }
}
