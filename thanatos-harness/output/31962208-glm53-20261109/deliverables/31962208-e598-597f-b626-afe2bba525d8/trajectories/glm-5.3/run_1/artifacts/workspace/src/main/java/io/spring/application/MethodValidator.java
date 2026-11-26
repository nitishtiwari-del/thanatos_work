package io.spring.application;

import jakarta.inject.Singleton;
import java.lang.reflect.Method;
import java.util.Set;
import javax.validation.ConstraintViolation;
import javax.validation.ConstraintViolationException;
import javax.validation.executable.ExecutableValidator;

/**
 * Validates a service method's parameters, the way the original's method validation did, so that
 * the violations carry the method and parameter in their path.
 */
@Singleton
public class MethodValidator {

  private final ExecutableValidator validator;

  public MethodValidator(javax.validation.Validator validator) {
    this.validator = validator.forExecutables();
  }

  /** Throws a ConstraintViolationException when the method has invalid arguments. */
  public void validate(Object target, String methodName, Object... arguments) {
    Method method = method(target.getClass(), methodName, arguments.length);
    Set<ConstraintViolation<Object>> violations =
        validator.validateParameters(target, method, arguments);
    if (!violations.isEmpty()) {
      throw new ConstraintViolationException(violations);
    }
  }

  private Method method(Class<?> type, String methodName, int parameters) {
    for (Method method : type.getMethods()) {
      if (method.getName().equals(methodName) && method.getParameterCount() == parameters) {
        return method;
      }
    }
    throw new IllegalStateException("No method " + methodName + " on " + type);
  }
}
