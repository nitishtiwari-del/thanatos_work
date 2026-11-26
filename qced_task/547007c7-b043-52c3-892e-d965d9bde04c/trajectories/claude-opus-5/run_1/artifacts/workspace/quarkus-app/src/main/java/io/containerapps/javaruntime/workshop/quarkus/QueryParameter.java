package io.containerapps.javaruntime.workshop.quarkus;

import io.micronaut.core.bind.annotation.Bindable;

import java.lang.annotation.Documented;
import java.lang.annotation.ElementType;
import java.lang.annotation.Retention;
import java.lang.annotation.RetentionPolicy;
import java.lang.annotation.Target;

/**
 * Binds a query parameter of the request to an argument of a resource method.
 *
 * @see QueryParameterBinder
 */
@Documented
@Retention(RetentionPolicy.RUNTIME)
@Target({ElementType.PARAMETER, ElementType.FIELD, ElementType.METHOD})
@Bindable
public @interface QueryParameter {

    /**
     * @return the name of the query parameter, the name of the argument by default
     */
    String value() default "";

    /**
     * @return the value to bind when the request does not carry the parameter at all
     */
    String defaultValue() default "";
}
