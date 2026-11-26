package uk.gov.pay.ledger.web;

import jakarta.servlet.http.HttpServletRequest;
import jakarta.validation.Validator;
import org.springframework.core.MethodParameter;
import org.springframework.web.bind.annotation.RequestHeader;
import org.springframework.web.bind.annotation.ValueConstants;
import org.springframework.web.bind.support.WebDataBinderFactory;
import org.springframework.web.context.request.NativeWebRequest;
import org.springframework.web.method.support.HandlerMethodArgumentResolver;
import org.springframework.web.method.support.ModelAndViewContainer;
import uk.gov.pay.ledger.common.RequestUriInfo;

/**
 * The remaining resource method parameters: the base URL and raw path of the request the search
 * links are built from, and a header parameter, converted as the original service's JAX-RS
 * runtime converts it.
 */
public class LedgerArgumentResolvers {

    /**
     * Resolves the request URI of the resource method, from which search links are built.
     */
    public static class RequestUriInfoArgumentResolver implements HandlerMethodArgumentResolver {
        @Override
        public boolean supportsParameter(MethodParameter parameter) {
            return parameter.getParameterType() == RequestUriInfo.class;
        }

        @Override
        public RequestUriInfo resolveArgument(MethodParameter parameter, ModelAndViewContainer mavContainer,
                                              NativeWebRequest webRequest, WebDataBinderFactory binderFactory) {
            return RequestUriInfo.fromRequest(
                    webRequest.getNativeRequest(HttpServletRequest.class));
        }
    }

    /**
     * Resolves a header parameter, taking the first value of the header and converting it to the
     * parameter type with the conversion of the original service's JAX-RS runtime.
     */
    public static class HeaderParameterArgumentResolver implements HandlerMethodArgumentResolver {
        @Override
        public boolean supportsParameter(MethodParameter parameter) {
            return parameter.hasParameterAnnotation(RequestHeader.class);
        }

        @Override
        public Object resolveArgument(MethodParameter parameter, ModelAndViewContainer mavContainer,
                                      NativeWebRequest webRequest, WebDataBinderFactory binderFactory) {
            RequestHeader requestHeader = parameter.getParameterAnnotation(RequestHeader.class);
            String name = requestHeader.name().isEmpty() ? requestHeader.value() : requestHeader.name();
            String declaredDefault = requestHeader.defaultValue();
            String defaultValue = declaredDefault.isEmpty() || ValueConstants.DEFAULT_NONE.equals(declaredDefault)
                    ? null : declaredDefault;
            HttpServletRequest request = webRequest.getNativeRequest(HttpServletRequest.class);
            String value = request.getHeaders(name).hasMoreElements() ? request.getHeaders(name).nextElement() : null;
            return QueryParameterConverter.convert(value, parameter.getParameterType(), defaultValue,
                    "header " + name);
        }
    }

    private LedgerArgumentResolvers() {
    }
}
