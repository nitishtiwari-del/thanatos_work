package io.spring.api.http;

import io.spring.api.exception.ErrorResource;
import io.spring.api.exception.FieldErrorResource;
import java.util.ArrayList;
import java.util.Arrays;
import java.util.List;
import javax.validation.ConstraintViolation;
import javax.validation.ConstraintViolationException;

/**
 * The field errors the original built for a constraint violation, with the method and parameter
 * removed from the path the way its advice did.
 */
final class Errors {

  private Errors() {}

  static ErrorResource of(ConstraintViolationException exception) {
    List<FieldErrorResource> errors = new ArrayList<>();
    for (ConstraintViolation<?> violation : exception.getConstraintViolations()) {
      errors.add(
          new FieldErrorResource(
              violation.getRootBeanClass().getName(),
              param(violation.getPropertyPath().toString()),
              violation.getConstraintDescriptor().getAnnotation().annotationType().getSimpleName(),
              violation.getMessage()));
    }
    return new ErrorResource(errors);
  }

  private static String param(String path) {
    String[] splits = path.split("\\.");
    if (splits.length == 1) {
      return path;
    }
    return String.join(".", Arrays.copyOfRange(splits, 2, splits.length));
  }
}
