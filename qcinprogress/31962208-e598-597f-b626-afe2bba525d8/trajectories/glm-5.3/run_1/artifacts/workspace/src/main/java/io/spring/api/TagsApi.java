package io.spring.api;

import io.spring.api.http.ApiRequest;
import io.spring.api.http.ApiResult;
import io.spring.application.TagsQueryService;
import jakarta.inject.Singleton;
import java.util.HashMap;

@Singleton
public class TagsApi {
  private TagsQueryService tagsQueryService;

  public TagsApi(TagsQueryService tagsQueryService) {
    this.tagsQueryService = tagsQueryService;
  }

  public ApiResult getTags(ApiRequest request) {
    return ApiResult.ok(
        new HashMap<String, Object>() {
          {
            put("tags", tagsQueryService.allTags());
          }
        });
  }
}
