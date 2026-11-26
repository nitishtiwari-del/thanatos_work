package io.spring.api;

import io.spring.api.exception.ResourceNotFoundException;
import io.spring.api.http.ApiRequest;
import io.spring.api.http.ApiResult;
import io.spring.application.ArticleQueryService;
import io.spring.application.data.ArticleData;
import io.spring.core.article.Article;
import io.spring.core.article.ArticleRepository;
import io.spring.core.favorite.ArticleFavorite;
import io.spring.core.favorite.ArticleFavoriteRepository;
import io.spring.core.user.User;
import jakarta.inject.Singleton;
import java.util.HashMap;

@Singleton
public class ArticleFavoriteApi {
  private ArticleFavoriteRepository articleFavoriteRepository;
  private ArticleRepository articleRepository;
  private ArticleQueryService articleQueryService;

  public ArticleFavoriteApi(
      ArticleFavoriteRepository articleFavoriteRepository,
      ArticleRepository articleRepository,
      ArticleQueryService articleQueryService) {
    this.articleFavoriteRepository = articleFavoriteRepository;
    this.articleRepository = articleRepository;
    this.articleQueryService = articleQueryService;
  }

  public ApiResult favoriteArticle(ApiRequest request) {
    String slug = request.pathVariable("slug");
    User user = request.getUser();
    Article article =
        articleRepository.findBySlug(slug).orElseThrow(ResourceNotFoundException::new);
    ArticleFavorite articleFavorite = new ArticleFavorite(article.getId(), user.getId());
    articleFavoriteRepository.save(articleFavorite);
    return responseArticleData(articleQueryService.findBySlug(slug, user).get());
  }

  public ApiResult unfavoriteArticle(ApiRequest request) {
    String slug = request.pathVariable("slug");
    User user = request.getUser();
    Article article =
        articleRepository.findBySlug(slug).orElseThrow(ResourceNotFoundException::new);
    articleFavoriteRepository
        .find(article.getId(), user.getId())
        .ifPresent(favorite -> articleFavoriteRepository.remove(favorite));
    return responseArticleData(articleQueryService.findBySlug(slug, user).get());
  }

  private ApiResult responseArticleData(final ArticleData articleData) {
    return ApiResult.ok(
        new HashMap<String, Object>() {
          {
            put("article", articleData);
          }
        });
  }
}
