package io.spring.application;

import io.spring.infrastructure.mybatis.readservice.TagReadService;
import jakarta.inject.Singleton;
import java.util.List;

@Singleton
public class TagsQueryService {
  private TagReadService tagReadService;

  public TagsQueryService(TagReadService tagReadService) {
    this.tagReadService = tagReadService;
  }

  public List<String> allTags() {
    return tagReadService.all();
  }
}
