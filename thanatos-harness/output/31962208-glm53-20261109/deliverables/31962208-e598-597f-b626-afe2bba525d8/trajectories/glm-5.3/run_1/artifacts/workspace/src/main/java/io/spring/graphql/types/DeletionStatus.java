package io.spring.graphql.types;

/** The result of the deletion mutations. */
public class DeletionStatus {
  private final boolean success;

  public DeletionStatus(boolean success) {
    this.success = success;
  }

  public boolean getSuccess() {
    return success;
  }
}
