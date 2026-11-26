package io.spring.graphql;

import graphql.execution.DataFetcherResult;
import graphql.schema.DataFetchingEnvironment;
import io.spring.api.exception.NoAuthorizationException;
import io.spring.api.exception.ResourceNotFoundException;
import io.spring.application.CommentQueryService;
import io.spring.application.data.CommentData;
import io.spring.core.article.Article;
import io.spring.core.article.ArticleRepository;
import io.spring.core.comment.Comment;
import io.spring.core.comment.CommentRepository;
import io.spring.core.service.AuthorizationService;
import io.spring.core.user.User;
import io.spring.graphql.types.CommentPayload;
import io.spring.graphql.types.DeletionStatus;
import jakarta.inject.Singleton;

@Singleton
public class CommentMutation {
  private final ArticleRepository articleRepository;
  private final CommentRepository commentRepository;
  private final CommentQueryService commentQueryService;

  public CommentMutation(
      ArticleRepository articleRepository,
      CommentRepository commentRepository,
      CommentQueryService commentQueryService) {
    this.articleRepository = articleRepository;
    this.commentRepository = commentRepository;
    this.commentQueryService = commentQueryService;
  }

  public DataFetcherResult<CommentPayload> createComment(DataFetchingEnvironment environment) {
    User user =
        GraphqlContext.of(environment)
            .currentUser()
            .orElseThrow(io.spring.graphql.exception.AuthenticationException::new);
    Article article =
        articleRepository
            .findBySlug(environment.getArgument("slug"))
            .orElseThrow(ResourceNotFoundException::new);
    Comment comment = new Comment(environment.getArgument("body"), user.getId(), article.getId());
    commentRepository.save(comment);
    CommentData commentData =
        commentQueryService
            .findById(comment.getId(), user)
            .orElseThrow(ResourceNotFoundException::new);
    return DataFetcherResult.<CommentPayload>newResult()
        .localContext(commentData)
        .data(new CommentPayload(null))
        .build();
  }

  public DeletionStatus removeComment(DataFetchingEnvironment environment) {
    User user =
        GraphqlContext.of(environment)
            .currentUser()
            .orElseThrow(io.spring.graphql.exception.AuthenticationException::new);
    Article article =
        articleRepository
            .findBySlug(environment.getArgument("slug"))
            .orElseThrow(ResourceNotFoundException::new);
    return commentRepository
        .findById(article.getId(), environment.getArgument("id"))
        .map(
            comment -> {
              if (!AuthorizationService.canWriteComment(user, article, comment)) {
                throw new NoAuthorizationException();
              }
              commentRepository.remove(comment);
              return new DeletionStatus(true);
            })
        .orElseThrow(ResourceNotFoundException::new);
  }
}
