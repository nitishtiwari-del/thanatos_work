package io.spring.graphql.types;

import java.util.List;

/** An article as the original's GraphQL schema defines it. */
public class Article {
  private final String body;
  private final String createdAt;
  private final String description;
  private final boolean favorited;
  private final int favoritesCount;
  private final String slug;
  private final List<String> tagList;
  private final String title;
  private final String updatedAt;

  public Article(
      String body,
      String createdAt,
      String description,
      boolean favorited,
      int favoritesCount,
      String slug,
      List<String> tagList,
      String title,
      String updatedAt) {
    this.body = body;
    this.createdAt = createdAt;
    this.description = description;
    this.favorited = favorited;
    this.favoritesCount = favoritesCount;
    this.slug = slug;
    this.tagList = tagList;
    this.title = title;
    this.updatedAt = updatedAt;
  }

  public String getBody() {
    return body;
  }

  public String getCreatedAt() {
    return createdAt;
  }

  public String getDescription() {
    return description;
  }

  public boolean getFavorited() {
    return favorited;
  }

  public int getFavoritesCount() {
    return favoritesCount;
  }

  public String getSlug() {
    return slug;
  }

  public List<String> getTagList() {
    return tagList;
  }

  public String getTitle() {
    return title;
  }

  public String getUpdatedAt() {
    return updatedAt;
  }
}
