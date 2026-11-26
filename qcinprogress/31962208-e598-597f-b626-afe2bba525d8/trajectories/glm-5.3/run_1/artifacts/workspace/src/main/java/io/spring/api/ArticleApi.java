package io.spring.api;

import io.spring.api.exception.NoAuthorizationException;
import io.spring.api.exception.ResourceNotFoundException;
import io.spring.api.http.ApiRequest;
import io.spring.api.http.ApiResult;
import io.spring.application.ArticleQueryService;
import io.spring.application.article.ArticleCommandService;
import io.spring.application.article.UpdateArticleParam;
import io.spring.core.article.Article;
import io.spring.core.article.ArticleRepository;
import io.spring.core.service.AuthorizationService;
import io.spring.core.user.User;
import jakarta.inject.Singleton;
import java.util.HashMap;
import java.util.Map;

@Singleton
public class ArticleApi {
  private ArticleQueryService articleQueryService;
  private ArticleRepository articleRepository;
  private ArticleCommandService articleCommandService;

  public ArticleApi(
      ArticleQueryService articleQueryService,
      ArticleRepository articleRepository,
      ArticleCommandService articleCommandService) {
    this.articleQueryService = articleQueryService;
    this.articleRepository = articleRepository;
    this.articleCommandService = articleCommandService;
  }

  public ApiResult article(ApiRequest request) {
    User user = request.getUser();
    return articleQueryService
        .findBySlug(request.pathVariable("slug"), user)
        .map(articleData -> ApiResult.ok(articleResponse(articleData)))
        .orElseThrow(ResourceNotFoundException::new);
  }

  public ApiResult updateArticle(ApiRequest request) {
    User user = request.getUser();
    UpdateArticleParam updateArticleParam = request.bind(UpdateArticleParam.class);
    return articleRepository
        .findBySlug(request.pathVariable("slug"))
        .map(
            article -> {
              if (!AuthorizationService.canWriteArticle(user, article)) {
                throw new NoAuthorizationException();
              }
              Article updatedArticle =
                  articleCommandService.updateArticle(article, updateArticleParam);
              return ApiResult.ok(
                  articleResponse(
                      articleQueryService.findBySlug(updatedArticle.getSlug(), user).get()));
            })
        .orElseThrow(ResourceNotFoundException::new);
  }

  public ApiResult deleteArticle(ApiRequest request) {
    return articleRepository
        .findBySlug(request.pathVariable("slug"))
        .map(
            article -> {
              if (!AuthorizationService.canWriteArticle(request.getUser(), article)) {
                throw new NoAuthorizationException();
              }
              articleRepository.remove(article);
              return ApiResult.noContent();
            })
        .orElseThrow(ResourceNotFoundException::new);
  }

  private Map<String, Object> articleResponse(io.spring.application.data.ArticleData articleData) {
    return new HashMap<String, Object>() {
      {
        put("article", articleData);
      }
    };
  }
}
