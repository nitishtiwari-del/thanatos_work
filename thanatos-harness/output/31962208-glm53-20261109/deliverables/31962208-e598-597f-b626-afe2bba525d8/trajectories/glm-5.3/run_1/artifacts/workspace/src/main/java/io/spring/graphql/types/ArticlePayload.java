package io.spring.graphql.types;

/** The payload of the article mutations. */
public class ArticlePayload {
  private final Article article;

  public ArticlePayload(Article article) {
    this.article = article;
  }

  public Article getArticle() {
    return article;
  }
}
