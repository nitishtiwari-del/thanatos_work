package io.spring.graphql.types;

import java.util.List;

/** The comments connection of the original's schema. */
public class CommentsConnection {
  private final List<CommentEdge> edges;
  private final PageInfo pageInfo;

  public CommentsConnection(List<CommentEdge> edges, PageInfo pageInfo) {
    this.edges = edges;
    this.pageInfo = pageInfo;
  }

  public List<CommentEdge> getEdges() {
    return edges;
  }

  public PageInfo getPageInfo() {
    return pageInfo;
  }
}
