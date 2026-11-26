package io.spring.graphql.types;

/** The payload of the comment mutations. */
public class CommentPayload {
  private final Comment comment;

  public CommentPayload(Comment comment) {
    this.comment = comment;
  }

  public Comment getComment() {
    return comment;
  }
}
