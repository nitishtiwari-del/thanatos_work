package uk.gov.pay.ledger.app.web;

import java.lang.annotation.ElementType;
import java.lang.annotation.Retention;
import java.lang.annotation.RetentionPolicy;
import java.lang.annotation.Target;

/**
 * Binds a query parameter to the annotated setter or field of a parameter object.
 *
 * @see QueryParams
 */
@Retention(RetentionPolicy.RUNTIME)
@Target({ElementType.METHOD, ElementType.FIELD, ElementType.PARAMETER})
public @interface QueryParam {

    /**
     * The name of the query parameter.
     */
    String value();

    /**
     * The value to use when the request does not give the parameter a value of its own.
     */
    String defaultValue() default "";
}
