package uk.gov.pay.ledger.app.config;

import com.fasterxml.jackson.databind.Module;
import org.springframework.context.annotation.Bean;
import org.springframework.context.annotation.Configuration;
import uk.gov.pay.ledger.util.serialiser.LenientEnumModule;

@Configuration
public class JacksonConfiguration {

    @Bean
    public Module lenientEnumModule() {
        return new LenientEnumModule();
    }
}
