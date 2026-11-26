package io.spring.graphql.types;

import java.util.List;

/** The articles connection of the original's schema. */
public class ArticlesConnection {
  private final List<ArticleEdge> edges;
  private final PageInfo pageInfo;

  public ArticlesConnection(List<ArticleEdge> edges, PageInfo pageInfo) {
    this.edges = edges;
    this.pageInfo = pageInfo;
  }

  public List<ArticleEdge> getEdges() {
    return edges;
  }

  public PageInfo getPageInfo() {
    return pageInfo;
  }
}
