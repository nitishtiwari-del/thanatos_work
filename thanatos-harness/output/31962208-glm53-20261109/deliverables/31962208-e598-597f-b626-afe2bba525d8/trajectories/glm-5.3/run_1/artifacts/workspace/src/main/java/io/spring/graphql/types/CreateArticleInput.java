package io.spring.graphql.types;

/*
 * The CreateArticleInput of the original's schema, as its code generation wrote it: a mutable value with a
 * no-argument constructor.
 */
public class CreateArticleInput {
  private String title;
  private String description;
  private String body;
  private java.util.List<String> tagList;

  public CreateArticleInput() {}

  public CreateArticleInput(
      String title, String description, String body, java.util.List<String> tagList) {
    this.title = title;
    this.description = description;
    this.body = body;
    this.tagList = tagList;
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

  public java.util.List<String> getTagList() {
    return tagList;
  }

  public void setTagList(java.util.List<String> tagList) {
    this.tagList = tagList;
  }
}
