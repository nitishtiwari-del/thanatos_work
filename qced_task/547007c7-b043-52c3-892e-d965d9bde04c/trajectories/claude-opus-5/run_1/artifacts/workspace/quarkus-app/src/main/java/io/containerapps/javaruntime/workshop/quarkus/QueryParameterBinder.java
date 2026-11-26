package io.containerapps.javaruntime.workshop.quarkus;

import io.micronaut.core.annotation.AnnotationMetadata;
import io.micronaut.core.convert.ArgumentConversionContext;
import io.micronaut.core.convert.ConversionService;
import io.micronaut.core.type.Argument;
import io.micronaut.core.util.StringUtils;
import io.micronaut.http.HttpRequest;
import io.micronaut.http.HttpStatus;
import io.micronaut.http.bind.binders.AnnotatedRequestArgumentBinder;
import io.micronaut.http.exceptions.HttpStatusException;
import jakarta.inject.Singleton;

import java.util.List;
import java.util.Optional;

/**
 * Binds the query parameters of a request the way a JAX-RS resource reads them: a parameter that
 * the request does not carry takes its default value, a parameter carried without a value is not
 * bound at all, a parameter carried several times is read from its first value, and a value that
 * cannot be converted to the type of the argument makes the resource not found.
 */
@Singleton
public class QueryParameterBinder implements AnnotatedRequestArgumentBinder<QueryParameter, Object> {

    private final ConversionService conversionService;

    public QueryParameterBinder(ConversionService conversionService) {
        this.conversionService = conversionService;
    }

    @Override
    public Class<QueryParameter> getAnnotationType() {
        return QueryParameter.class;
    }

    @Override
    public BindingResult<Object> bind(ArgumentConversionContext<Object> context, HttpRequest<?> source) {
        Argument<Object> argument = context.getArgument();
        String name = parameterName(argument);
        List<String> values = source.getParameters().getAll(name);
        String value = values.isEmpty() ? defaultValue(argument) : values.get(0);
        if (value == null || isBlankValueOf(value, argument)) {
            return BindingResult.empty();
        }
        Optional<Object> bound = conversionService.convert(value, context);
        if (bound.isEmpty()) {
            throw new HttpStatusException(HttpStatus.NOT_FOUND,
                "The query parameter [" + name + "] cannot be read as a " + argument.getType().getSimpleName());
        }
        return () -> bound;
    }

    private static String parameterName(Argument<Object> argument) {
        return argument.getAnnotationMetadata()
            .stringValue(QueryParameter.class)
            .filter(StringUtils::isNotEmpty)
            .orElseGet(argument::getName);
    }

    private static String defaultValue(Argument<Object> argument) {
        AnnotationMetadata annotationMetadata = argument.getAnnotationMetadata();
        return annotationMetadata.stringValue(QueryParameter.class, "defaultValue")
            .filter(StringUtils::isNotEmpty)
            .orElse(null);
    }

    /**
     * @param value    the value the request carries
     * @param argument the argument to bind it to
     * @return whether the value is read as no value at all, which only the types read from their
     *     text, such as a boolean or a string, make sense of
     */
    private static boolean isBlankValueOf(String value, Argument<Object> argument) {
        return value.isEmpty()
            && !argument.getType().equals(String.class)
            && !argument.getType().equals(Boolean.class);
    }
}
