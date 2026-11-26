package io.spring.api;

import com.fasterxml.jackson.annotation.JsonRootName;
import io.spring.api.exception.NoAuthorizationException;
import io.spring.api.exception.ResourceNotFoundException;
import io.spring.api.http.ApiRequest;
import io.spring.api.http.ApiResult;
import io.spring.application.CommentQueryService;
import io.spring.application.data.CommentData;
import io.spring.core.article.Article;
import io.spring.core.article.ArticleRepository;
import io.spring.core.comment.Comment;
import io.spring.core.comment.CommentRepository;
import io.spring.core.service.AuthorizationService;
import io.spring.core.user.User;
import jakarta.inject.Singleton;
import java.util.HashMap;
import java.util.List;
import java.util.Map;
import javax.validation.constraints.NotBlank;
import lombok.Getter;
import lombok.NoArgsConstructor;

@Singleton
public class CommentsApi {
  private ArticleRepository articleRepository;
  private CommentRepository commentRepository;
  private CommentQueryService commentQueryService;

  public CommentsApi(
      ArticleRepository articleRepository,
      CommentRepository commentRepository,
      CommentQueryService commentQueryService) {
    this.articleRepository = articleRepository;
    this.commentRepository = commentRepository;
    this.commentQueryService = commentQueryService;
  }

  public ApiResult createComment(ApiRequest request) {
    User user = request.getUser();
    NewCommentParam newCommentParam = request.bind(NewCommentParam.class);
    Article article =
        articleRepository
            .findBySlug(request.pathVariable("slug"))
            .orElseThrow(ResourceNotFoundException::new);
    Comment comment = new Comment(newCommentParam.getBody(), user.getId(), article.getId());
    commentRepository.save(comment);
    return ApiResult.created(
        commentResponse(commentQueryService.findById(comment.getId(), user).get()));
  }

  public ApiResult getComments(ApiRequest request) {
    Article article =
        articleRepository
            .findBySlug(request.pathVariable("slug"))
            .orElseThrow(ResourceNotFoundException::new);
    List<CommentData> comments =
        commentQueryService.findByArticleId(article.getId(), request.getUser());
    return ApiResult.ok(
        new HashMap<String, Object>() {
          {
            put("comments", comments);
          }
        });
  }

  public ApiResult deleteComment(ApiRequest request) {
    User user = request.getUser();
    Article article =
        articleRepository
            .findBySlug(request.pathVariable("slug"))
            .orElseThrow(ResourceNotFoundException::new);
    return commentRepository
        .findById(article.getId(), request.pathVariable("id"))
        .map(
            comment -> {
              if (!AuthorizationService.canWriteComment(user, article, comment)) {
                throw new NoAuthorizationException();
              }
              commentRepository.remove(comment);
              return ApiResult.noContent();
            })
        .orElseThrow(ResourceNotFoundException::new);
  }

  private Map<String, Object> commentResponse(CommentData commentData) {
    return new HashMap<String, Object>() {
      {
        put("comment", commentData);
      }
    };
  }
}

@Getter
@NoArgsConstructor
@JsonRootName("comment")
class NewCommentParam {
  @NotBlank(message = "can't be empty")
  private String body;
}
