package uk.gov.pay.ledger.web;

import com.fasterxml.jackson.databind.ObjectMapper;
import jakarta.validation.Validation;
import jakarta.validation.ValidatorFactory;
import org.springframework.beans.factory.annotation.AnnotatedGenericBeanDefinition;
import org.springframework.beans.factory.support.AbstractBeanDefinition;
import org.springframework.context.annotation.ConfigurationClassPostProcessor;
import org.springframework.mock.web.MockServletContext;
import org.springframework.test.web.servlet.MockMvc;
import org.springframework.test.web.servlet.setup.MockMvcBuilders;
import org.springframework.web.context.support.GenericWebApplicationContext;

/**
 * The service's own web layer around resource methods whose dependencies a test provides, so
 * that the test exercises the same request dispatch, parameter binding and error answers as the
 * running service.
 */
public final class ResourceWebTestSupport {

    private static final ValidatorFactory VALIDATOR_FACTORY = Validation.buildDefaultValidatorFactory();

    private ResourceWebTestSupport() {
    }

    public static MockMvc resources(Object... controllers) {
        var context = new GenericWebApplicationContext();
        context.setServletContext(new MockServletContext());
        context.addBeanFactoryPostProcessor(new ConfigurationClassPostProcessor());
        var configuration = new AnnotatedGenericBeanDefinition(LedgerWebConfiguration.class);
        configuration.setAutowireMode(AbstractBeanDefinition.AUTOWIRE_CONSTRUCTOR);
        context.registerBeanDefinition("ledgerWebConfiguration", configuration);
        context.getBeanFactory().registerSingleton("objectMapper", new ObjectMapper().findAndRegisterModules());
        context.getBeanFactory().registerSingleton("validator", VALIDATOR_FACTORY.getValidator());
        context.getBeanFactory().registerSingleton("ledgerExceptionHandler", new LedgerExceptionHandler());
        for (Object controller : controllers) {
            context.getBeanFactory().registerSingleton(controller.getClass().getSimpleName(), controller);
        }
        context.refresh();
        return MockMvcBuilders.webAppContextSetup(context).build();
    }
}

