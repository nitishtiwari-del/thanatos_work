package uk.gov.pay.ledger.web;

import jakarta.validation.Valid;
import jakarta.validation.ConstraintViolation;
import jakarta.validation.Validator;
import org.springframework.core.MethodParameter;
import org.springframework.http.HttpInputMessage;
import org.springframework.http.converter.HttpMessageNotReadableException;
import org.springframework.http.server.ServletServerHttpRequest;
import org.springframework.web.bind.annotation.RequestBody;
import org.springframework.web.bind.support.WebDataBinderFactory;
import org.springframework.web.context.request.NativeWebRequest;
import org.springframework.web.method.support.HandlerMethodArgumentResolver;
import org.springframework.web.method.support.ModelAndViewContainer;
import uk.gov.pay.ledger.exception.ConstraintViolationException;

import java.io.IOException;
import java.util.ArrayList;
import java.util.List;

/**
 * Reads the entity of a resource method parameter and checks it when it is annotated as valid,
 * the way the original service's JAX-RS runtime validates a parameter of the request: the
 * constraints of the entity itself and, for a collection parameter, of each of its elements are
 * checked, and any violation rejects the request with the messages of the violations.
 */
public class LedgerEntityArgumentResolver implements HandlerMethodArgumentResolver {

    private final LedgerMessageConverter messageConverter;
    private final Validator validator;

    public LedgerEntityArgumentResolver(LedgerMessageConverter messageConverter, Validator validator) {
        this.messageConverter = messageConverter;
        this.validator = validator;
    }

    @Override
    public boolean supportsParameter(MethodParameter parameter) {
        return parameter.hasParameterAnnotation(RequestBody.class);
    }

    @Override
    public Object resolveArgument(MethodParameter parameter, ModelAndViewContainer mavContainer,
                                  NativeWebRequest webRequest, WebDataBinderFactory binderFactory) throws IOException {
        Object entity = readEntity(parameter, webRequest);
        if (parameter.hasParameterAnnotation(Valid.class)) {
            validate(entity);
        }
        return entity;
    }

    private Object readEntity(MethodParameter parameter, NativeWebRequest webRequest) throws IOException {
        HttpInputMessage inputMessage = new ServletServerHttpRequest(
                webRequest.getNativeRequest(jakarta.servlet.http.HttpServletRequest.class));
        return messageConverter.read(parameter.getGenericParameterType(), null, inputMessage);
    }

    private void validate(Object entity) {
        if (entity == null) {
            return;
        }
        List<String> messages = new ArrayList<>();
        if (entity instanceof List<?> entities) {
            for (Object element : entities) {
                collectViolations(element, messages);
            }
        } else {
            collectViolations(entity, messages);
        }
        if (!messages.isEmpty()) {
            throw new ConstraintViolationException(messages);
        }
    }

    private void collectViolations(Object element, List<String> messages) {
        for (ConstraintViolation<?> violation : validator.validate(element)) {
            messages.add(violation.getMessage());
        }
    }
}
