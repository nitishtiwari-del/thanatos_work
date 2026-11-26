package io.spring.graphql;

import graphql.execution.DataFetcherResult;
import graphql.schema.DataFetchingEnvironment;
import io.spring.api.exception.NoAuthorizationException;
import io.spring.api.exception.ResourceNotFoundException;
import io.spring.application.article.ArticleCommandService;
import io.spring.application.article.NewArticleParam;
import io.spring.application.article.UpdateArticleParam;
import io.spring.core.article.Article;
import io.spring.core.article.ArticleRepository;
import io.spring.core.favorite.ArticleFavorite;
import io.spring.core.favorite.ArticleFavoriteRepository;
import io.spring.core.service.AuthorizationService;
import io.spring.core.user.User;
import io.spring.graphql.types.ArticlePayload;
import io.spring.graphql.types.CreateArticleInput;
import io.spring.graphql.types.DeletionStatus;
import io.spring.graphql.types.UpdateArticleInput;
import jakarta.inject.Singleton;
import java.util.Collections;

@Singleton
public class ArticleMutation {
  private final ArticleCommandService articleCommandService;
  private final ArticleFavoriteRepository articleFavoriteRepository;
  private final ArticleRepository articleRepository;
  private final GraphqlInputs inputs;

  public ArticleMutation(
      ArticleCommandService articleCommandService,
      ArticleFavoriteRepository articleFavoriteRepository,
      ArticleRepository articleRepository,
      GraphqlInputs inputs) {
    this.articleCommandService = articleCommandService;
    this.articleFavoriteRepository = articleFavoriteRepository;
    this.articleRepository = articleRepository;
    this.inputs = inputs;
  }

  public DataFetcherResult<ArticlePayload> createArticle(DataFetchingEnvironment environment) {
    User user = currentUser(environment);
    CreateArticleInput input = inputs.get(environment, "input", CreateArticleInput.class);
    NewArticleParam newArticleParam =
        new NewArticleParam(
            input.getTitle(),
            input.getDescription(),
            input.getBody(),
            input.getTagList() == null ? Collections.emptyList() : input.getTagList());
    Article article = articleCommandService.createArticle(newArticleParam, user);
    return DataFetcherResult.<ArticlePayload>newResult()
        .data(new ArticlePayload(null))
        .localContext(article)
        .build();
  }

  public DataFetcherResult<ArticlePayload> updateArticle(DataFetchingEnvironment environment) {
    Article article =
        articleRepository
            .findBySlug(environment.getArgument("slug"))
            .orElseThrow(ResourceNotFoundException::new);
    User user = currentUser(environment);
    if (!AuthorizationService.canWriteArticle(user, article)) {
      throw new NoAuthorizationException();
    }
    UpdateArticleInput params = inputs.get(environment, "changes", UpdateArticleInput.class);
    article =
        articleCommandService.updateArticle(
            article,
            new UpdateArticleParam(params.getTitle(), params.getBody(), params.getDescription()));
    return DataFetcherResult.<ArticlePayload>newResult()
        .data(new ArticlePayload(null))
        .localContext(article)
        .build();
  }

  public DataFetcherResult<ArticlePayload> favoriteArticle(DataFetchingEnvironment environment) {
    User user = currentUser(environment);
    Article article =
        articleRepository
            .findBySlug(environment.getArgument("slug"))
            .orElseThrow(ResourceNotFoundException::new);
    ArticleFavorite articleFavorite = new ArticleFavorite(article.getId(), user.getId());
    articleFavoriteRepository.save(articleFavorite);
    return DataFetcherResult.<ArticlePayload>newResult()
        .data(new ArticlePayload(null))
        .localContext(article)
        .build();
  }

  public DataFetcherResult<ArticlePayload> unfavoriteArticle(DataFetchingEnvironment environment) {
    User user = currentUser(environment);
    Article article =
        articleRepository
            .findBySlug(environment.getArgument("slug"))
            .orElseThrow(ResourceNotFoundException::new);
    articleFavoriteRepository
        .find(article.getId(), user.getId())
        .ifPresent(favorite -> articleFavoriteRepository.remove(favorite));
    return DataFetcherResult.<ArticlePayload>newResult()
        .data(new ArticlePayload(null))
        .localContext(article)
        .build();
  }

  public DeletionStatus deleteArticle(DataFetchingEnvironment environment) {
    User user = currentUser(environment);
    Article article =
        articleRepository
            .findBySlug(environment.getArgument("slug"))
            .orElseThrow(ResourceNotFoundException::new);
    if (!AuthorizationService.canWriteArticle(user, article)) {
      throw new NoAuthorizationException();
    }
    articleRepository.remove(article);
    return new DeletionStatus(true);
  }

  private User currentUser(DataFetchingEnvironment environment) {
    return GraphqlContext.of(environment)
        .currentUser()
        .orElseThrow(io.spring.graphql.exception.AuthenticationException::new);
  }
}
