package io.spring.graphql.types;

/*
 * The UpdateArticleInput of the original's schema, as its code generation wrote it: a mutable value with a
 * no-argument constructor.
 */
public class UpdateArticleInput {
  private String title;
  private String description;
  private String body;

  public UpdateArticleInput() {}

  public UpdateArticleInput(String title, String description, String body) {
    this.title = title;
    this.description = description;
    this.body = body;
  }

  public String getTitle() {
    return title;
  }

  public void setTitle(String title) {
    this.title = title;
  }

  public String getDescription() {
    return description;
  }

  public void setDescription(String description) {
    this.description = description;
  }

  public String getBody() {
    return body;
  }

  public void setBody(String body) {
    this.body = body;
  }
}
