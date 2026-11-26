package io.spring.graphql.types;

/** The relay page info of a connection, as the original's schema defines it. */
public class PageInfo {
  private final String startCursor;
  private final String endCursor;
  private final boolean hasNextPage;
  private final boolean hasPreviousPage;

  /**
   * The arguments the original passed to graphql-java's page info, whose constructor takes the
   * previous flag before the next one.
   */
  public PageInfo(
      String startCursor, String endCursor, boolean hasPreviousPage, boolean hasNextPage) {
    this.startCursor = startCursor;
    this.endCursor = endCursor;
    this.hasNextPage = hasNextPage;
    this.hasPreviousPage = hasPreviousPage;
  }

  public String getStartCursor() {
    return startCursor;
  }

  public String getEndCursor() {
    return endCursor;
  }

  public boolean getHasNextPage() {
    return hasNextPage;
  }

  public boolean getHasPreviousPage() {
    return hasPreviousPage;
  }
}
