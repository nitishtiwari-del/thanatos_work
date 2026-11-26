package io.spring;

import io.micronaut.context.BeanContext;
import io.micronaut.context.annotation.Factory;
import io.micronaut.context.exceptions.NoSuchBeanException;
import jakarta.inject.Singleton;
import javax.validation.ConstraintValidator;
import javax.validation.ConstraintValidatorFactory;
import javax.validation.Validation;
import javax.validation.Validator;
import javax.validation.ValidatorFactory;
import org.hibernate.validator.messageinterpolation.ParameterMessageInterpolator;

@Factory
public class ValidationConfig {

  @Singleton
  ValidatorFactory validatorFactory(BeanContext beanContext) {
    return Validation.byDefaultProvider()
        .configure()
        .messageInterpolator(new ParameterMessageInterpolator())
        .constraintValidatorFactory(new ContextConstraintValidatorFactory(beanContext))
        .buildValidatorFactory();
  }

  @Singleton
  Validator validator(ValidatorFactory factory) {
    return factory.getValidator();
  }

  /**
   * Gives the constraint validators their collaborators, as the Spring context did, and falls back
   * to a plain instance for the built-in validators no context provides.
   */
  static final class ContextConstraintValidatorFactory implements ConstraintValidatorFactory {

    private final BeanContext beanContext;

    ContextConstraintValidatorFactory(BeanContext beanContext) {
      this.beanContext = beanContext;
    }

    @Override
    public <T extends ConstraintValidator<?, ?>> T getInstance(Class<T> key) {
      try {
        return beanContext.getBean(key);
      } catch (NoSuchBeanException e) {
        try {
          return key.getDeclaredConstructor().newInstance();
        } catch (ReflectiveOperationException failure) {
          throw new IllegalArgumentException("Cannot create validator " + key, failure);
        }
      }
    }

    @Override
    public void releaseInstance(ConstraintValidator<?, ?> instance) {}
  }
}
