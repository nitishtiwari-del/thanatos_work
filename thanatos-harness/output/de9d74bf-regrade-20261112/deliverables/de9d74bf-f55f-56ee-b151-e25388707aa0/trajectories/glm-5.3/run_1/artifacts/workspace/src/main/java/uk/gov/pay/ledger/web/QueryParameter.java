package uk.gov.pay.ledger.web;

import java.lang.annotation.ElementType;
import java.lang.annotation.Retention;
import java.lang.annotation.RetentionPolicy;
import java.lang.annotation.Target;

/**
 * A query parameter of a request, named and with the default the original service's resource
 * parameters declare: it may mark a parameter of a resource method or a field or setter of a
 * parameter bean, whose members marked this way are bound from the request's query parameters.
 */
@Retention(RetentionPolicy.RUNTIME)
@Target({ElementType.PARAMETER, ElementType.METHOD, ElementType.FIELD})
public @interface QueryParameter {

    String value() default "";

    String defaultValue() default "";
}
