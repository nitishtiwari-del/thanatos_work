package io.spring.graphql;

import graphql.execution.DataFetcherResult;
import graphql.schema.DataFetchingEnvironment;
import io.spring.application.CommentQueryService;
import io.spring.application.CursorPageParameter;
import io.spring.application.CursorPager;
import io.spring.application.DateTimeCursor;
import io.spring.application.data.ArticleData;
import io.spring.application.data.CommentData;
import io.spring.core.user.User;
import io.spring.graphql.types.CommentEdge;
import io.spring.graphql.types.CommentsConnection;
import io.spring.graphql.types.PageInfo;
import jakarta.inject.Singleton;
import java.util.HashMap;
import java.util.Map;
import java.util.stream.Collectors;

@Singleton
public class CommentDatafetcher {
  private final CommentQueryService commentQueryService;

  public CommentDatafetcher(CommentQueryService commentQueryService) {
    this.commentQueryService = commentQueryService;
  }

  public DataFetcherResult<io.spring.graphql.types.Comment> getComment(
      DataFetchingEnvironment environment) {
    CommentData comment = environment.getLocalContext();
    return commentResult(comment);
  }

  public DataFetcherResult<CommentsConnection> articleComments(
      DataFetchingEnvironment environment) {
    if (environment.getArgument("first") == null && environment.getArgument("last") == null) {
      throw new IllegalArgumentException("first 和 last 必须只存在一个");
    }
    User current = GraphqlContext.of(environment).currentUser().orElse(null);
    io.spring.graphql.types.Article article = environment.getSource();
    Map<String, ArticleData> map = environment.getLocalContext();
    ArticleData articleData = map.get(article.getSlug());
    CursorPager<CommentData> comments;
    if (environment.getArgument("first") != null) {
      comments =
          commentQueryService.findByArticleIdWithCursor(
              articleData.getId(),
              current,
              new CursorPageParameter<>(
                  DateTimeCursor.parse(environment.getArgument("after")),
                  environment.getArgument("first"),
                  CursorPager.Direction.NEXT));
    } else {
      comments =
          commentQueryService.findByArticleIdWithCursor(
              articleData.getId(),
              current,
              new CursorPageParameter<>(
                  DateTimeCursor.parse(environment.getArgument("before")),
                  environment.getArgument("last"),
                  CursorPager.Direction.PREV));
    }
    CommentsConnection result =
        new CommentsConnection(
            comments.getData().stream()
                .map(a -> new CommentEdge(a.getCursor().toString(), buildCommentResult(a)))
                .collect(Collectors.toList()),
            buildCommentPageInfo(comments));
    return DataFetcherResult.<CommentsConnection>newResult().data(result).build();
  }

  private DataFetcherResult<io.spring.graphql.types.Comment> commentResult(CommentData comment) {
    io.spring.graphql.types.Comment commentResult = buildCommentResult(comment);
    return DataFetcherResult.<io.spring.graphql.types.Comment>newResult()
        .data(commentResult)
        .localContext(
            new HashMap<String, CommentData>() {
              {
                put(comment.getId(), comment);
              }
            })
        .build();
  }

  private PageInfo buildCommentPageInfo(CursorPager<CommentData> comments) {
    return new PageInfo(
        comments.getStartCursor() == null ? null : comments.getStartCursor().toString(),
        comments.getEndCursor() == null ? null : comments.getEndCursor().toString(),
        comments.hasPrevious(),
        comments.hasNext());
  }

  private io.spring.graphql.types.Comment buildCommentResult(CommentData commentData) {
    return new io.spring.graphql.types.Comment(
        commentData.getId(),
        commentData.getBody(),
        ISO.dateTime(commentData.getCreatedAt()),
        ISO.dateTime(commentData.getUpdatedAt()));
  }
}
