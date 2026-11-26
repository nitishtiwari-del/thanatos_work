package io.spring.graphql.exception;

import graphql.ErrorType;
import graphql.GraphQLError;
import graphql.execution.DataFetcherExceptionHandler;
import graphql.execution.DataFetcherExceptionHandlerParameters;
import graphql.execution.DataFetcherExceptionHandlerResult;
import graphql.language.SourceLocation;
import io.spring.api.exception.FieldErrorResource;
import io.spring.api.exception.InvalidAuthenticationException;
import io.spring.graphql.types.Error;
import io.spring.graphql.types.ErrorItem;
import jakarta.inject.Singleton;
import java.util.ArrayList;
import java.util.Arrays;
import java.util.Collections;
import java.util.HashMap;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;
import java.util.stream.Collectors;
import javax.validation.ConstraintViolation;
import javax.validation.ConstraintViolationException;

/**
 * The answers the original's handler gave for a failing data fetcher, written the way its error
 * types serialized them: an errorType extension for the class of the failure and, for a constraint
 * violation, the field errors as the extensions.
 */
@Singleton
public class GraphQLCustomizeExceptionHandler implements DataFetcherExceptionHandler {

  @Override
  public DataFetcherExceptionHandlerResult onException(
      DataFetcherExceptionHandlerParameters handlerParameters) {
    Throwable exception = handlerParameters.getException();
    if (exception instanceof InvalidAuthenticationException) {
      return DataFetcherExceptionHandlerResult.newResult()
          .error(
              new TypedError(
                  "UNAUTHENTICATED",
                  exception.getMessage(),
                  handlerParameters.getPath().toList(),
                  null))
          .build();
    }
    if (exception instanceof ConstraintViolationException) {
      Map<String, Object> extensions =
          errorsToMap(fieldErrors((ConstraintViolationException) exception));
      return DataFetcherExceptionHandlerResult.newResult()
          .error(
              new TypedError(
                  "BAD_REQUEST",
                  exception.getMessage(),
                  handlerParameters.getPath().toList(),
                  extensions))
          .build();
    }
    return DataFetcherExceptionHandlerResult.newResult()
        .error(
            new TypedError(
                "INTERNAL",
                exception.getClass().getName() + ": " + exception.getMessage(),
                handlerParameters.getPath().toList(),
                null))
        .build();
  }

  /** The Error value the original returned as data for a registration that did not validate. */
  public static Error getErrorsAsData(ConstraintViolationException exception) {
    Map<String, List<String>> errorMap = new HashMap<>();
    for (FieldErrorResource fieldErrorResource : fieldErrors(exception)) {
      errorMap
          .computeIfAbsent(fieldErrorResource.getField(), key -> new ArrayList<>())
          .add(fieldErrorResource.getMessage());
    }
    List<ErrorItem> errorItems =
        errorMap.entrySet().stream()
            .map(kv -> new ErrorItem(kv.getKey(), kv.getValue()))
            .collect(Collectors.toList());
    return new Error("BAD_REQUEST", errorItems);
  }

  private static List<FieldErrorResource> fieldErrors(ConstraintViolationException exception) {
    List<FieldErrorResource> errors = new ArrayList<>();
    for (ConstraintViolation<?> violation : exception.getConstraintViolations()) {
      errors.add(
          new FieldErrorResource(
              violation.getRootBeanClass().getName(),
              getParam(violation.getPropertyPath().toString()),
              violation.getConstraintDescriptor().getAnnotation().annotationType().getSimpleName(),
              violation.getMessage()));
    }
    return errors;
  }

  private static String getParam(String propertyPath) {
    String[] splits = propertyPath.split("\\.");
    if (splits.length == 1) {
      return propertyPath;
    }
    return String.join(".", Arrays.copyOfRange(splits, 2, splits.length));
  }

  private static Map<String, Object> errorsToMap(List<FieldErrorResource> errors) {
    Map<String, Object> json = new HashMap<>();
    for (FieldErrorResource fieldErrorResource : errors) {
      ((List<String>) json.computeIfAbsent(fieldErrorResource.getField(), key -> new ArrayList<>()))
          .add(fieldErrorResource.getMessage());
    }
    return json;
  }

  /** A GraphQL error the original's error types produced: a message, a path and an errorType. */
  public static final class TypedError implements GraphQLError {
    private final String errorType;
    private final String message;
    private final List<Object> path;
    private final Map<String, Object> extensions;

    public TypedError(
        String errorType, String message, List<Object> path, Map<String, Object> extensions) {
      this.errorType = errorType;
      this.message = message;
      this.path = path;
      this.extensions = extensions;
    }

    @Override
    public String getMessage() {
      return message;
    }

    @Override
    public List<SourceLocation> getLocations() {
      return Collections.emptyList();
    }

    @Override
    public ErrorType getErrorType() {
      return ErrorType.DataFetchingException;
    }

    @Override
    public List<Object> getPath() {
      return path;
    }

    @Override
    public Map<String, Object> getExtensions() {
      Map<String, Object> all = new LinkedHashMap<>();
      if (extensions != null) {
        all.putAll(extensions);
      }
      all.put("errorType", errorType);
      return all;
    }

    /**
     * The map the original's error types serialized: no error-type classification, which its
     * transport did not carry, and the locations and path it did.
     */
    @Override
    public Map<String, Object> toSpecification() {
      Map<String, Object> specification = new LinkedHashMap<>();
      specification.put("message", message);
      specification.put("locations", getLocations());
      if (path != null) {
        specification.put("path", path);
      }
      Map<String, Object> extensions = getExtensions();
      if (!extensions.isEmpty()) {
        specification.put("extensions", extensions);
      }
      return specification;
    }
  }
}
