package io.spring.graphql.types;

import java.util.List;

/** One field of the Error type of the original's schema. */
public class ErrorItem {
  private final String key;
  private final List<String> value;

  public ErrorItem(String key, List<String> value) {
    this.key = key;
    this.value = value;
  }

  public String getKey() {
    return key;
  }

  public List<String> getValue() {
    return value;
  }
}
