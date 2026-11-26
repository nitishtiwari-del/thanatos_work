package uk.gov.pay.ledger.web;

import com.fasterxml.jackson.databind.ObjectMapper;
import jakarta.validation.Validator;
import org.springframework.context.annotation.Bean;
import org.springframework.context.annotation.Configuration;
import org.springframework.http.converter.HttpMessageConverter;
import org.springframework.web.servlet.DispatcherServlet;
import org.springframework.web.servlet.config.annotation.WebMvcConfigurationSupport;
import org.springframework.web.servlet.mvc.method.annotation.RequestMappingHandlerAdapter;
import org.springframework.web.servlet.mvc.method.annotation.RequestMappingHandlerMapping;

import java.util.List;

/**
 * The web layer of the service: the request dispatch, message conversion and parameter binding
 * of the original service's JAX-RS runtime on top of the service's resource methods, replacing
 * the defaults of Spring MVC.
 */
@Configuration
public class LedgerWebConfiguration extends WebMvcConfigurationSupport {

    private final ObjectMapper objectMapper;
    private final Validator validator;

    public LedgerWebConfiguration(ObjectMapper objectMapper, Validator validator) {
        this.objectMapper = objectMapper;
        this.validator = validator;
    }

    @Bean(name = "dispatcherServlet")
    public DispatcherServlet dispatcherServlet() {
        return new LedgerDispatcherServlet();
    }

    @Override
    protected RequestMappingHandlerMapping createRequestMappingHandlerMapping() {
        return new LedgerRequestMappingHandlerMapping();
    }

    @Override
    protected RequestMappingHandlerAdapter createRequestMappingHandlerAdapter() {
        return new LedgerRequestMappingHandlerAdapter(ledgerMessageConverter(), validator);
    }

    @Bean
    public LedgerMessageConverter ledgerMessageConverter() {
        return new LedgerMessageConverter(objectMapper);
    }

    @Override
    protected void configureMessageConverters(List<HttpMessageConverter<?>> converters) {
        converters.add(ledgerMessageConverter());
    }

    @Override
    protected void extendMessageConverters(List<HttpMessageConverter<?>> converters) {
        converters.clear();
        converters.add(ledgerMessageConverter());
    }
}
