package io.spring.graphql;

import graphql.schema.DataFetchingEnvironment;
import io.spring.application.TagsQueryService;
import jakarta.inject.Singleton;
import java.util.List;

@Singleton
public class TagDatafetcher {
  private final TagsQueryService tagsQueryService;

  public TagDatafetcher(TagsQueryService tagsQueryService) {
    this.tagsQueryService = tagsQueryService;
  }

  public List<String> getTags(DataFetchingEnvironment environment) {
    return tagsQueryService.allTags();
  }
}
