package uk.gov.pay.ledger.app.config;

import org.springframework.context.annotation.Bean;
import org.springframework.context.annotation.Configuration;

import java.time.InstantSource;

@Configuration
public class ClockConfiguration {

    @Bean
    public InstantSource instantSource() {
        return InstantSource.system();
    }
}
