package io.spring.api.http;

import com.fasterxml.jackson.databind.ObjectMapper;
import io.spring.api.exception.ErrorResource;
import io.spring.api.exception.FieldErrorResource;
import jakarta.inject.Singleton;
import java.io.IOException;
import java.util.ArrayList;
import java.util.LinkedHashSet;
import java.util.List;
import java.util.Set;
import javax.validation.ConstraintViolation;
import javax.validation.Validator;

/**
 * Reads and validates request bodies the way the original's argument resolvers did: the
 * Content-Type has to name a JSON media type, the body has to deserialize into the parameter type,
 * and the constraints on the resulting bean have to hold.
 */
@Singleton
public class BodyReader {

  private final ObjectMapper objectMapper;
  private final Validator validator;

  public BodyReader(ObjectMapper objectMapper, Validator validator) {
    this.objectMapper = objectMapper;
    this.validator = validator;
  }

  /**
   * Reads the body into the parameter type, or throws the answer the original gave: 500 for a
   * content type its reader or multipart resolver failed on, 415 for an unusable or unsupported
   * one, 400 for a body that does not deserialize and 422 with the field errors when the bean does
   * not validate.
   */
  <T> T bind(ApiRequest request, Class<T> type) {
    checkContentType(request);
    T bound = read(request, type);
    validate(bound);
    return bound;
  }

  private void checkContentType(ApiRequest request) {
    String contentType = request.header("Content-Type");
    if (contentType == null || contentType.isEmpty()) {
      throw ApiException.unsupportedMediaType(jsonAcceptValue());
    }
    if (contentType.indexOf(',') >= 0) {
      throw ApiException.unsupportedMediaType(null);
    }
    String[] mediaType = split(contentType);
    if (mediaType == null) {
      throw ApiException.unsupportedMediaType(null);
    }
    if (isMultipartWithoutBoundary(mediaType)) {
      throw ApiException.serverError();
    }
    if (hasInvalidCharset(mediaType)) {
      throw ApiException.unsupportedMediaType(null);
    }
    if (isWildcardSubtype(mediaType[1]) && !namesACharset(mediaType)) {
      throw ApiException.serverError();
    }
    if (mediaType[0].equals("*") && !isWildcardSubtype(mediaType[1])) {
      throw ApiException.unsupportedMediaType(null);
    }
    if (!isJsonType(mediaType)) {
      throw ApiException.unsupportedMediaType(jsonAcceptValue());
    }
  }

  private <T> T read(ApiRequest request, Class<T> type) {
    if (request.getBody().length == 0) {
      throw ApiException.badRequest();
    }
    try {
      return objectMapper.readValue(request.getBodyText(), type);
    } catch (IOException e) {
      throw ApiException.badRequest();
    }
  }

  private <T> void validate(T bound) {
    Set<ConstraintViolation<T>> violations = validator.validate(bound);
    if (!violations.isEmpty()) {
      List<FieldErrorResource> fieldErrors = new ArrayList<>();
      for (ConstraintViolation<T> violation : new LinkedHashSet<>(violations)) {
        fieldErrors.add(
            new FieldErrorResource(
                violation.getRootBeanClass().getName(),
                violation.getPropertyPath().toString(),
                violation
                    .getConstraintDescriptor()
                    .getAnnotation()
                    .annotationType()
                    .getSimpleName(),
                violation.getMessage()));
      }
      throw ApiException.unprocessable(new ErrorResource(fieldErrors));
    }
  }

  /** The Accept value the original's 415 answers carried: what its JSON converter could write. */
  static String jsonAcceptValue() {
    return "application/json, application/*+json";
  }

  /**
   * True when the original's multipart resolver took the request over but could not find the
   * boundary it needed, which failed the request before the controller, as a server error.
   */
  private static boolean isMultipartWithoutBoundary(String[] mediaType) {
    if (!"multipart".equalsIgnoreCase(mediaType[0])) {
      return false;
    }
    for (int i = 2; i < mediaType.length; i++) {
      String parameter = mediaType[i];
      int equals = parameter.indexOf('=');
      if (equals < 0) {
        continue;
      }
      String name = parameter.substring(0, equals).trim();
      String value = parameter.substring(equals + 1).trim();
      if (name.equalsIgnoreCase("boundary") && !value.isEmpty()) {
        return false;
      }
    }
    return true;
  }

  /** True when the media type carries a charset parameter, whatever its value. */
  private static boolean namesACharset(String[] mediaType) {
    for (int i = 2; i < mediaType.length; i++) {
      String parameter = mediaType[i];
      int equals = parameter.indexOf('=');
      if (equals > 0 && parameter.substring(0, equals).trim().equalsIgnoreCase("charset")) {
        return true;
      }
    }
    return false;
  }

  private static boolean hasInvalidCharset(String[] mediaType) {
    for (int i = 2; i < mediaType.length; i++) {
      String parameter = mediaType[i];
      int equals = parameter.indexOf('=');
      if (equals < 0) {
        return true;
      }
      String name = parameter.substring(0, equals).trim();
      String value = parameter.substring(equals + 1).trim();
      if (name.equals("charset") && !isValidCharset(value)) {
        return true;
      }
    }
    return false;
  }

  private static boolean isValidCharset(String value) {
    if (value.isEmpty()) {
      return false;
    }
    if (value.length() > 2 && value.startsWith("\"") && value.endsWith("\"")) {
      value = value.substring(1, value.length() - 1);
    }
    try {
      return java.nio.charset.Charset.forName(value) != null;
    } catch (Exception e) {
      return false;
    }
  }

  private static boolean isJsonType(String[] mediaType) {
    if (!"application".equalsIgnoreCase(mediaType[0])) {
      return false;
    }
    return "json".equalsIgnoreCase(mediaType[1])
        || (mediaType[1].length() > 5 && mediaType[1].endsWith("+json"));
  }

  /**
   * Splits a media type value into type, subtype and parameters. Returns null when the value is not
   * a single media type the way the original understood one. A parameter without an equals sign the
   * original's parser ignored.
   */
  private static String[] split(String value) {
    String[] parts = value.trim().split(";");
    String main = parts[0].trim();
    int slash = main.indexOf('/');
    if (slash <= 0 || slash == main.length() - 1 || main.indexOf(' ') >= 0) {
      return null;
    }
    String type = main.substring(0, slash).trim();
    String subtype = main.substring(slash + 1).trim();
    if (type.isEmpty() || subtype.isEmpty()) {
      return null;
    }
    List<String> pieces = new ArrayList<>();
    pieces.add(type);
    pieces.add(subtype);
    for (int i = 1; i < parts.length; i++) {
      String parameter = parts[i].trim();
      if (parameter.isEmpty() || parameter.indexOf('=') < 0) {
        continue;
      }
      String name = parameter.substring(0, parameter.indexOf('=')).trim();
      if (name.isEmpty()) {
        return null;
      }
      pieces.add(parameter);
    }
    return pieces.toArray(new String[0]);
  }

  /** The subtype of a wildcard content type, which the original could not read a body from. */
  private static boolean isWildcardSubtype(String subtype) {
    int suffixIndex = subtype.lastIndexOf('+');
    return "*".equals(subtype)
        || (suffixIndex > -1 && "*".equals(subtype.substring(0, suffixIndex)));
  }
}
