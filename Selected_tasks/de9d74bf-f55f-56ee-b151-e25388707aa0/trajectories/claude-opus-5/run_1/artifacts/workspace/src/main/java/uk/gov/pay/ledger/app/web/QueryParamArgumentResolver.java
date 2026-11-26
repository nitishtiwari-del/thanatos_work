package uk.gov.pay.ledger.app.web;

import jakarta.validation.ConstraintViolation;
import jakarta.validation.ConstraintViolationException;
import jakarta.validation.Valid;
import jakarta.validation.Validator;
import org.springframework.beans.BeanUtils;
import org.springframework.core.MethodParameter;
import org.springframework.core.convert.ConversionException;
import org.springframework.core.convert.ConversionService;
import org.springframework.core.convert.TypeDescriptor;
import org.springframework.lang.Nullable;
import org.springframework.util.ReflectionUtils;
import org.springframework.web.bind.support.WebDataBinderFactory;
import org.springframework.web.context.request.NativeWebRequest;
import org.springframework.web.method.annotation.MethodArgumentTypeMismatchException;
import org.springframework.web.method.support.HandlerMethodArgumentResolver;
import org.springframework.web.method.support.ModelAndViewContainer;

import java.lang.reflect.Array;
import java.lang.reflect.Method;
import java.util.Optional;
import java.util.Set;
import java.util.function.Supplier;

/**
 * Fills in controller method parameters from the query parameters of the request, either one parameter at
 * a time ({@link QueryParam}) or into a parameter object ({@link QueryParams}).
 *
 * <p>Repeated parameters fill in a collection property completely, and a single valued property from the
 * first value. A parameter the request does not give a value of its own, and a parameter whose empty
 * value cannot be read as the type it is wanted as, is replaced with the declared default value if there
 * is one and otherwise left alone, so that a parameter object keeps the value its field is initialised
 * with. A parameter object annotated {@link Valid} is validated once it is filled in.
 */
public class QueryParamArgumentResolver implements HandlerMethodArgumentResolver {

    private static final String[] NO_VALUES = new String[0];

    private final Supplier<ConversionService> conversionService;
    private final Supplier<Validator> validator;

    public QueryParamArgumentResolver(Supplier<ConversionService> conversionService,
                                      Supplier<Validator> validator) {
        this.conversionService = conversionService;
        this.validator = validator;
    }

    @Override
    public boolean supportsParameter(MethodParameter parameter) {
        return parameter.hasParameterAnnotation(QueryParam.class)
                || parameter.hasParameterAnnotation(QueryParams.class);
    }

    @Override
    public Object resolveArgument(MethodParameter parameter, @Nullable ModelAndViewContainer modelAndViewContainer,
                                  NativeWebRequest request, @Nullable WebDataBinderFactory binderFactory) {
        QueryParam queryParam = parameter.getParameterAnnotation(QueryParam.class);
        if (queryParam == null) {
            return parameterObject(parameter, request);
        }
        return value(queryParam, new TypeDescriptor(parameter), parameter, request)
                .orElseGet(() -> absentValue(parameter.getParameterType()));
    }

    private Object parameterObject(MethodParameter parameter, NativeWebRequest request) {
        Object target = BeanUtils.instantiateClass(parameter.getParameterType());

        ReflectionUtils.doWithMethods(parameter.getParameterType(), setter -> {
            MethodParameter setterParameter = new MethodParameter(setter, 0);
            value(setter.getAnnotation(QueryParam.class), new TypeDescriptor(setterParameter), parameter, request)
                    .ifPresent(value -> invoke(setter, target, value));
        }, setter -> setter.getAnnotation(QueryParam.class) != null && setter.getParameterCount() == 1);

        ReflectionUtils.doWithFields(parameter.getParameterType(), field ->
                value(field.getAnnotation(QueryParam.class), new TypeDescriptor(field), parameter, request)
                        .ifPresent(value -> {
                            ReflectionUtils.makeAccessible(field);
                            ReflectionUtils.setField(field, target, value);
                        }),
                field -> field.getAnnotation(QueryParam.class) != null);

        if (parameter.hasParameterAnnotation(Valid.class)) {
            validate(target);
        }
        return target;
    }

    private void validate(Object target) {
        Set<ConstraintViolation<Object>> violations = validator.get().validate(target);
        if (!violations.isEmpty()) {
            throw new ConstraintViolationException(violations);
        }
    }

    private void invoke(Method setter, Object target, Object value) {
        ReflectionUtils.makeAccessible(setter);
        ReflectionUtils.invokeMethod(setter, target, value);
    }

    private Optional<Object> value(QueryParam queryParam, TypeDescriptor target, MethodParameter parameter,
                                   NativeWebRequest request) {
        String[] values = request.getParameterValues(queryParam.value());
        if (target.isCollection() || target.isArray()) {
            return Optional.ofNullable(convert(values == null ? NO_VALUES : values,
                    TypeDescriptor.array(TypeDescriptor.valueOf(String.class)), target, queryParam, parameter));
        }
        if (values == null || values.length == 0) {
            return declaredDefault(queryParam, target, parameter);
        }

        String value = values[0];
        Object converted;
        try {
            converted = convert(value, TypeDescriptor.valueOf(String.class), target, queryParam, parameter);
        } catch (MethodArgumentTypeMismatchException e) {
            if (value.isEmpty()) {
                return declaredDefault(queryParam, target, parameter);
            }
            throw e;
        }
        if (converted == null && value.isEmpty()) {
            return declaredDefault(queryParam, target, parameter);
        }
        return Optional.ofNullable(converted);
    }

    private Optional<Object> declaredDefault(QueryParam queryParam, TypeDescriptor target,
                                             MethodParameter parameter) {
        if (queryParam.defaultValue().isEmpty()) {
            return Optional.empty();
        }
        return Optional.ofNullable(convert(queryParam.defaultValue(), TypeDescriptor.valueOf(String.class),
                target, queryParam, parameter));
    }

    private Object convert(Object value, TypeDescriptor source, TypeDescriptor target, QueryParam queryParam,
                           MethodParameter parameter) {
        try {
            return conversionService.get().convert(value, source, target);
        } catch (ConversionException | IllegalArgumentException e) {
            throw new MethodArgumentTypeMismatchException(value, target.getType(), queryParam.value(),
                    parameter, e);
        }
    }

    private Object absentValue(Class<?> type) {
        return type.isPrimitive() ? Array.get(Array.newInstance(type, 1), 0) : null;
    }
}
