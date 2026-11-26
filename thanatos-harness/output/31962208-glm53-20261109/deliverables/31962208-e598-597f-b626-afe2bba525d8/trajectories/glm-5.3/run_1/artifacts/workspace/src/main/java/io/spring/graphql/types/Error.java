package io.spring.graphql.types;

import java.util.List;

/** The Error type of the original's schema. */
public class Error implements UserResult {
  private final String message;
  private final List<ErrorItem> errors;

  public Error(String message, List<ErrorItem> errors) {
    this.message = message;
    this.errors = errors;
  }

  public String getMessage() {
    return message;
  }

  public List<ErrorItem> getErrors() {
    return errors;
  }
}
