package uk.gov.pay.ledger.web;

import jakarta.servlet.http.HttpServletRequest;
import jakarta.validation.Valid;
import jakarta.validation.ConstraintViolation;
import jakarta.validation.Validator;
import org.springframework.core.MethodParameter;
import org.springframework.web.bind.annotation.RequestParam;
import org.springframework.web.bind.annotation.ValueConstants;
import org.springframework.web.bind.support.WebDataBinderFactory;
import org.springframework.web.context.request.NativeWebRequest;
import org.springframework.web.method.support.HandlerMethodArgumentResolver;
import org.springframework.web.method.support.ModelAndViewContainer;
import uk.gov.pay.ledger.exception.ConstraintViolationException;

import java.lang.reflect.Field;
import java.lang.reflect.Method;
import java.lang.reflect.Modifier;
import java.util.ArrayList;
import java.util.List;

/**
 * Binds the request's query parameters to resource method parameters the way the original
 * service's JAX-RS runtime does: a parameter annotated as one query parameter takes the first
 * value of that name converted to its type, a bean parameter takes the values of the annotated
 * fields and setters, and each uses its declared default for a value absent from the request. A
 * bean parameter annotated as valid is checked after binding and rejected when it violates its
 * constraints.
 */
public class QueryParametersArgumentResolver implements HandlerMethodArgumentResolver {

    private final Validator validator;

    public QueryParametersArgumentResolver(Validator validator) {
        this.validator = validator;
    }

    @Override
    public boolean supportsParameter(MethodParameter parameter) {
        return parameter.hasParameterAnnotation(QueryParameters.class)
                || parameter.hasParameterAnnotation(RequestParam.class)
                || parameter.hasParameterAnnotation(QueryParameter.class);
    }

    @Override
    public Object resolveArgument(MethodParameter parameter, ModelAndViewContainer mavContainer,
                                  NativeWebRequest webRequest, WebDataBinderFactory binderFactory) {
        HttpServletRequest request = webRequest.getNativeRequest(HttpServletRequest.class);
        if (parameter.hasParameterAnnotation(QueryParameters.class)) {
            Object bean = bindBean(parameter.getParameterType(), request);
            if (parameter.hasParameterAnnotation(Valid.class)) {
                validate(bean);
            }
            return bean;
        }
        RequestParam requestParam = parameter.getParameterAnnotation(RequestParam.class);
        QueryParameter queryParameter = parameter.getParameterAnnotation(QueryParameter.class);
        String name = requestParam != null ? parameterName(requestParam) : parameterName(queryParameter);
        String defaultValue = requestParam != null
                ? defaultValue(requestParam.defaultValue())
                : defaultValue(queryParameter.defaultValue());
        if (List.class.isAssignableFrom(parameter.getParameterType())) {
            String[] values = request.getParameterValues(name);
            return values == null ? List.of() : List.of(values);
        }
        return QueryParameterConverter.convert(firstValue(request, name), parameter.getParameterType(),
                defaultValue, "query param " + name);
    }

    /**
     * A declared default value, or null when there is none; a request parameter's absent default
     * is the framework's sentinel rather than an empty string.
     */
    private static String defaultValue(String declared) {
        return declared.isEmpty() || ValueConstants.DEFAULT_NONE.equals(declared) ? null : declared;
    }

    private Object bindBean(Class<?> beanType, HttpServletRequest request) {
        Object bean;
        try {
            bean = beanType.getDeclaredConstructor().newInstance();
        } catch (ReflectiveOperationException e) {
            throw new IllegalStateException("Cannot create " + beanType, e);
        }
        for (Field field : declaredFields(beanType)) {
            QueryParameter queryParameter = field.getAnnotation(QueryParameter.class);
            if (queryParameter != null) {
                field.trySetAccessible();
                bindMember(bean, field.getType(), field.getName(), parameterName(queryParameter),
                        defaultValue(queryParameter.defaultValue()),
                        value -> field.set(bean, value), request);
            }
        }
        for (Method setter : beanType.getDeclaredMethods()) {
            QueryParameter queryParameter = setter.getAnnotation(QueryParameter.class);
            if (queryParameter != null && setter.getParameterCount() == 1) {
                Class<?> parameterType = setter.getParameterTypes()[0];
                bindMember(bean, parameterType, setter.getName(), parameterName(queryParameter),
                        defaultValue(queryParameter.defaultValue()),
                        value -> setter.invoke(bean, value), request);
            }
        }
        return bean;
    }

    /**
     * Binds one query parameter of a bean parameter as the original service's JAX-RS runtime does:
     * a list takes every value of the name, anything else the first, and a name absent from the
     * request leaves the field or setter untouched unless a default value is declared for it.
     */
    private void bindMember(Object bean, Class<?> type, String member, String name, String defaultValue,
                            ThrowingConsumer<Object> setter, HttpServletRequest request) {
        String[] values = request.getParameterValues(name);
        Object value;
        if (List.class.isAssignableFrom(type)) {
            // a list parameter absent from the request is bound as an empty list
            value = QueryParameterConverter.convertList(values == null ? new String[0] : values, type,
                    "query param " + name);
        } else {
            String singleValue = values == null || values.length == 0 ? null : values[0];
            value = QueryParameterConverter.convert(singleValue, type, defaultValue, "query param " + name);
            if (value == null) {
                return;
            }
        }
        try {
            setter.accept(value);
        } catch (ReflectiveOperationException e) {
            throw new IllegalStateException("Cannot bind " + name + " to " + member, e);
        }
    }

    private interface ThrowingConsumer<T> {
        void accept(T value) throws ReflectiveOperationException;
    }

    private List<Field> declaredFields(Class<?> beanType) {
        List<Field> fields = new ArrayList<>();
        for (Class<?> type = beanType; type != null && type != Object.class; type = type.getSuperclass()) {
            for (Field field : type.getDeclaredFields()) {
                if (!Modifier.isStatic(field.getModifiers())) {
                    fields.add(field);
                }
            }
        }
        return fields;
    }

    private void validate(Object bean) {
        List<String> messages = new ArrayList<>();
        for (ConstraintViolation<?> violation : validator.validate(bean)) {
            messages.add(violation.getMessage());
        }
        if (!messages.isEmpty()) {
            throw new ConstraintViolationException(messages);
        }
    }

    private static String parameterName(RequestParam requestParam) {
        return requestParam.name().isEmpty() ? requestParam.value() : requestParam.name();
    }

    private static String parameterName(QueryParameter queryParameter) {
        return queryParameter.value();
    }

    private static String firstValue(HttpServletRequest request, String name) {
        String[] values = request.getParameterValues(name);
        return values == null || values.length == 0 ? null : values[0];
    }
}
