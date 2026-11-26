package uk.gov.pay.ledger.app.web;

import jakarta.validation.Validator;
import org.springframework.beans.factory.ObjectProvider;
import org.springframework.context.annotation.Configuration;
import org.springframework.format.FormatterRegistry;
import org.springframework.format.support.FormattingConversionService;
import org.springframework.web.method.support.HandlerMethodArgumentResolver;
import org.springframework.web.servlet.config.annotation.InterceptorRegistry;
import org.springframework.web.servlet.config.annotation.PathMatchConfigurer;
import org.springframework.web.servlet.config.annotation.WebMvcConfigurer;
import org.springframework.web.util.pattern.PathPatternParser;
import uk.gov.pay.ledger.filters.LoggingMDCInterceptor;

import java.util.List;

@Configuration
public class WebConfig implements WebMvcConfigurer {

    private final ObjectProvider<FormattingConversionService> conversionService;
    private final ObjectProvider<Validator> validator;
    private final LoggingMDCInterceptor loggingMDCInterceptor;

    public WebConfig(ObjectProvider<FormattingConversionService> conversionService,
                     ObjectProvider<Validator> validator,
                     LoggingMDCInterceptor loggingMDCInterceptor) {
        this.conversionService = conversionService;
        this.validator = validator;
        this.loggingMDCInterceptor = loggingMDCInterceptor;
    }

    @Override
    public void addFormatters(FormatterRegistry registry) {
        registry.addConverter(new CommaDelimitedSetParameterConverter());
        registry.addConverter(new StringToBooleanConverter());
        registry.addConverterFactory(new StringToEnumConverterFactory());
    }

    @Override
    public void addArgumentResolvers(List<HandlerMethodArgumentResolver> resolvers) {
        resolvers.add(new QueryParamArgumentResolver(conversionService::getObject,
                validator::getObject));
        resolvers.add(new RequestUriArgumentResolver());
    }

    @Override
    @SuppressWarnings("deprecation")
    public void configurePathMatch(PathMatchConfigurer configurer) {
        // a path with a trailing slash has always reached the same endpoint as the path without one
        PathPatternParser parser = new PathPatternParser();
        parser.setMatchOptionalTrailingSeparator(true);
        configurer.setPatternParser(parser);
    }

    @Override
    public void addInterceptors(InterceptorRegistry registry) {
        registry.addInterceptor(loggingMDCInterceptor);
    }
}
