package io.spring.graphql.exception;

/** The failure of a data fetcher that read a header the request did not send. */
public class RequiredHeaderException extends RuntimeException {
  public RequiredHeaderException(String name) {
    super("Required header '" + name + "' was not provided");
  }
}
