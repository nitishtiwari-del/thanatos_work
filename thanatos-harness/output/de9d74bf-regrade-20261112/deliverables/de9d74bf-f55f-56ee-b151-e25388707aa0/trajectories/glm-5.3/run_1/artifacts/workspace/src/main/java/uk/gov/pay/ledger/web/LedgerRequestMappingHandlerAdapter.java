package uk.gov.pay.ledger.web;

import jakarta.validation.Validator;
import org.springframework.http.MediaType;
import org.springframework.web.accept.ContentNegotiationManager;
import org.springframework.web.accept.ContentNegotiationStrategy;
import org.springframework.web.context.request.NativeWebRequest;
import org.springframework.web.method.annotation.RequestParamMethodArgumentResolver;
import org.springframework.web.method.support.HandlerMethodArgumentResolver;
import org.springframework.web.servlet.mvc.method.annotation.PathVariableMethodArgumentResolver;
import org.springframework.web.servlet.mvc.method.annotation.RequestMappingHandlerAdapter;

import java.util.ArrayList;
import java.util.List;

/**
 * Invokes the service's resource methods with the argument resolution of the original service's
 * JAX-RS runtime, replacing the default resolution of Spring MVC for query, header and entity
 * parameters. Responses are written for the media type the request was routed with, so the
 * framework's own content negotiation does not parse the request's Accept header again.
 */
public class LedgerRequestMappingHandlerAdapter extends RequestMappingHandlerAdapter {

    private final LedgerMessageConverter messageConverter;
    private final Validator validator;

    public LedgerRequestMappingHandlerAdapter(LedgerMessageConverter messageConverter, Validator validator) {
        this.messageConverter = messageConverter;
        this.validator = validator;
    }

    @Override
    public void afterPropertiesSet() {
        List<HandlerMethodArgumentResolver> resolvers = new ArrayList<>();
        resolvers.add(new LedgerEntityArgumentResolver(messageConverter, validator));
        resolvers.add(new QueryParametersArgumentResolver(validator));
        resolvers.add(new LedgerArgumentResolvers.RequestUriInfoArgumentResolver());
        resolvers.add(new LedgerArgumentResolvers.HeaderParameterArgumentResolver());
        resolvers.add(new PathVariableMethodArgumentResolver());
        resolvers.add(new RequestParamMethodArgumentResolver(getBeanFactory(), false));
        resolvers.add(new org.springframework.web.servlet.mvc.method.annotation.ServletRequestMethodArgumentResolver());
        resolvers.add(new org.springframework.web.servlet.mvc.method.annotation.ServletResponseMethodArgumentResolver());
        setArgumentResolvers(resolvers);
        setContentNegotiationManager(new ContentNegotiationManager(new NegotiatedMediaTypes()));
        super.afterPropertiesSet();
    }

    /**
     * The media types the request accepts, which the request was routed with: every response is
     * written for the media type chosen while routing.
     */
    private static final class NegotiatedMediaTypes implements ContentNegotiationStrategy {

        @Override
        public List<MediaType> resolveMediaTypes(NativeWebRequest request) {
            return List.of(MediaType.ALL);
        }
    }
}
