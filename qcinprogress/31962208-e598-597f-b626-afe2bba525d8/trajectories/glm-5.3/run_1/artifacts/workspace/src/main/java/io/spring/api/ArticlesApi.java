package io.spring.api;

import io.spring.api.http.ApiRequest;
import io.spring.api.http.ApiResult;
import io.spring.application.ArticleQueryService;
import io.spring.application.Page;
import io.spring.application.article.ArticleCommandService;
import io.spring.application.article.NewArticleParam;
import io.spring.core.article.Article;
import io.spring.core.user.User;
import jakarta.inject.Singleton;
import java.util.HashMap;

@Singleton
public class ArticlesApi {
  private ArticleCommandService articleCommandService;
  private ArticleQueryService articleQueryService;

  public ArticlesApi(
      ArticleCommandService articleCommandService, ArticleQueryService articleQueryService) {
    this.articleCommandService = articleCommandService;
    this.articleQueryService = articleQueryService;
  }

  public ApiResult createArticle(ApiRequest request) {
    User user = request.getUser();
    NewArticleParam newArticleParam = request.bind(NewArticleParam.class);
    Article article = articleCommandService.createArticle(newArticleParam, user);
    return ApiResult.ok(
        new HashMap<String, Object>() {
          {
            put("article", articleQueryService.findById(article.getId(), user).get());
          }
        });
  }

  public ApiResult getFeed(ApiRequest request) {
    User user = request.getUser();
    return ApiResult.ok(
        articleQueryService.findUserFeed(
            user, new Page(request.intParameter("offset", 0), request.intParameter("limit", 20))));
  }

  public ApiResult getArticles(ApiRequest request) {
    User user = request.getUser();
    return ApiResult.ok(
        articleQueryService.findRecentArticles(
            request.parameter("tag"),
            request.parameter("author"),
            request.parameter("favorited"),
            new Page(request.intParameter("offset", 0), request.intParameter("limit", 20)),
            user));
  }
}
