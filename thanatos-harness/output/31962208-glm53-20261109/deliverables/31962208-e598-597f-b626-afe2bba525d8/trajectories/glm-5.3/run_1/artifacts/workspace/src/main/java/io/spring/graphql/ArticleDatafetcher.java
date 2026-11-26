package io.spring.graphql;

import graphql.execution.DataFetcherResult;
import graphql.schema.DataFetchingEnvironment;
import io.spring.api.exception.ResourceNotFoundException;
import io.spring.application.ArticleQueryService;
import io.spring.application.CursorPageParameter;
import io.spring.application.CursorPager;
import io.spring.application.DateTimeCursor;
import io.spring.application.data.ArticleData;
import io.spring.application.data.CommentData;
import io.spring.core.article.Article;
import io.spring.core.user.User;
import io.spring.core.user.UserRepository;
import io.spring.graphql.types.ArticleEdge;
import io.spring.graphql.types.ArticlesConnection;
import io.spring.graphql.types.PageInfo;
import jakarta.inject.Singleton;
import java.util.HashMap;
import java.util.stream.Collectors;

@Singleton
public class ArticleDatafetcher {
  private final ArticleQueryService articleQueryService;
  private final UserRepository userRepository;

  public ArticleDatafetcher(
      ArticleQueryService articleQueryService, UserRepository userRepository) {
    this.articleQueryService = articleQueryService;
    this.userRepository = userRepository;
  }

  public DataFetcherResult<ArticlesConnection> getFeed(DataFetchingEnvironment environment) {
    if (environment.getArgument("first") == null && environment.getArgument("last") == null) {
      throw new IllegalArgumentException("first 和 last 必须只存在一个");
    }
    User current = GraphqlContext.of(environment).currentUser().orElse(null);
    CursorPager<ArticleData> articles = feed(environment, current);
    return connection(articles);
  }

  public DataFetcherResult<ArticlesConnection> getArticles(DataFetchingEnvironment environment) {
    if (environment.getArgument("first") == null && environment.getArgument("last") == null) {
      throw new IllegalArgumentException("first 和 last 必须只存在一个");
    }
    User current = GraphqlContext.of(environment).currentUser().orElse(null);
    CursorPager<ArticleData> articles =
        articles(
            environment,
            current,
            environment.getArgument("withTag"),
            environment.getArgument("authoredBy"),
            environment.getArgument("favoritedBy"));
    return connection(articles);
  }

  public DataFetcherResult<ArticlesConnection> userFeed(DataFetchingEnvironment environment) {
    if (environment.getArgument("first") == null && environment.getArgument("last") == null) {
      throw new IllegalArgumentException("first 和 last 必须只存在一个");
    }
    io.spring.graphql.types.Profile profile = environment.getSource();
    User target =
        userRepository
            .findByUsername(profile.getUsername())
            .orElseThrow(ResourceNotFoundException::new);
    CursorPager<ArticleData> articles = feed(environment, target);
    return connection(articles);
  }

  private CursorPager<ArticleData> feed(DataFetchingEnvironment environment, User user) {
    Integer first = environment.getArgument("first");
    Integer last = environment.getArgument("last");
    if (first != null) {
      return articleQueryService.findUserFeedWithCursor(
          user,
          new CursorPageParameter<>(
              DateTimeCursor.parse(environment.getArgument("after")),
              first,
              CursorPager.Direction.NEXT));
    }
    return articleQueryService.findUserFeedWithCursor(
        user,
        new CursorPageParameter<>(
            DateTimeCursor.parse(environment.getArgument("before")),
            last,
            CursorPager.Direction.PREV));
  }

  public DataFetcherResult<ArticlesConnection> userFavorites(DataFetchingEnvironment environment) {
    if (environment.getArgument("first") == null && environment.getArgument("last") == null) {
      throw new IllegalArgumentException("first 和 last 必须只存在一个");
    }
    User current = GraphqlContext.of(environment).currentUser().orElse(null);
    io.spring.graphql.types.Profile profile = environment.getSource();
    CursorPager<ArticleData> articles =
        articles(environment, current, null, null, profile.getUsername());
    return connection(articles);
  }

  public DataFetcherResult<ArticlesConnection> userArticles(DataFetchingEnvironment environment) {
    if (environment.getArgument("first") == null && environment.getArgument("last") == null) {
      throw new IllegalArgumentException("first 和 last 必须只存在一个");
    }
    User current = GraphqlContext.of(environment).currentUser().orElse(null);
    io.spring.graphql.types.Profile profile = environment.getSource();
    CursorPager<ArticleData> articles =
        articles(environment, current, null, profile.getUsername(), null);
    return connection(articles);
  }

  private CursorPager<ArticleData> articles(
      DataFetchingEnvironment environment,
      User user,
      String withTag,
      String authoredBy,
      String favoritedBy) {
    Integer first = environment.getArgument("first");
    Integer last = environment.getArgument("last");
    if (first != null) {
      return articleQueryService.findRecentArticlesWithCursor(
          withTag,
          authoredBy,
          favoritedBy,
          new CursorPageParameter<>(
              DateTimeCursor.parse(environment.getArgument("after")),
              first,
              CursorPager.Direction.NEXT),
          user);
    }
    return articleQueryService.findRecentArticlesWithCursor(
        withTag,
        authoredBy,
        favoritedBy,
        new CursorPageParameter<>(
            DateTimeCursor.parse(environment.getArgument("before")),
            last,
            CursorPager.Direction.PREV),
        user);
  }

  public DataFetcherResult<io.spring.graphql.types.Article> getArticle(
      DataFetchingEnvironment environment) {
    Article article = environment.getLocalContext();
    User current = GraphqlContext.of(environment).currentUser().orElse(null);
    ArticleData articleData =
        articleQueryService
            .findById(article.getId(), current)
            .orElseThrow(ResourceNotFoundException::new);
    return article(articleData);
  }

  public DataFetcherResult<io.spring.graphql.types.Article> getCommentArticle(
      DataFetchingEnvironment environment) {
    CommentData comment = environment.getLocalContext();
    User current = GraphqlContext.of(environment).currentUser().orElse(null);
    ArticleData articleData =
        articleQueryService
            .findById(comment.getArticleId(), current)
            .orElseThrow(ResourceNotFoundException::new);
    return article(articleData);
  }

  public DataFetcherResult<io.spring.graphql.types.Article> findArticleBySlug(
      DataFetchingEnvironment environment) {
    User current = GraphqlContext.of(environment).currentUser().orElse(null);
    ArticleData articleData =
        articleQueryService
            .findBySlug(environment.getArgument("slug"), current)
            .orElseThrow(ResourceNotFoundException::new);
    return article(articleData);
  }

  private DataFetcherResult<io.spring.graphql.types.Article> article(ArticleData articleData) {
    io.spring.graphql.types.Article articleResult = buildArticleResult(articleData);
    return DataFetcherResult.<io.spring.graphql.types.Article>newResult()
        .localContext(
            new HashMap<String, ArticleData>() {
              {
                put(articleData.getSlug(), articleData);
              }
            })
        .data(articleResult)
        .build();
  }

  private DataFetcherResult<ArticlesConnection> connection(CursorPager<ArticleData> articles) {
    PageInfo pageInfo = buildArticlePageInfo(articles);
    ArticlesConnection articlesConnection =
        new ArticlesConnection(
            articles.getData().stream()
                .map(a -> new ArticleEdge(a.getCursor().toString(), buildArticleResult(a)))
                .collect(Collectors.toList()),
            pageInfo);
    return DataFetcherResult.<ArticlesConnection>newResult()
        .data(articlesConnection)
        .localContext(
            articles.getData().stream()
                .collect(Collectors.toMap(ArticleData::getSlug, a -> a, (a, b) -> a)))
        .build();
  }

  private PageInfo buildArticlePageInfo(CursorPager<ArticleData> articles) {
    return new PageInfo(
        articles.getStartCursor() == null ? null : articles.getStartCursor().toString(),
        articles.getEndCursor() == null ? null : articles.getEndCursor().toString(),
        articles.hasPrevious(),
        articles.hasNext());
  }

  private io.spring.graphql.types.Article buildArticleResult(ArticleData articleData) {
    return new io.spring.graphql.types.Article(
        articleData.getBody(),
        ISO.dateTime(articleData.getCreatedAt()),
        articleData.getDescription(),
        articleData.isFavorited(),
        articleData.getFavoritesCount(),
        articleData.getSlug(),
        articleData.getTagList(),
        articleData.getTitle(),
        ISO.dateTime(articleData.getUpdatedAt()));
  }
}
