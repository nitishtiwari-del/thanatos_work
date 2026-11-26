package uk.gov.pay.ledger.support;

import com.fasterxml.jackson.databind.ObjectMapper;
import org.springframework.http.converter.json.Jackson2ObjectMapperBuilder;
import uk.gov.pay.ledger.util.serialiser.LenientEnumModule;

/**
 * The object mapper the service runs with, for the tests of the classes that are given one.
 */
public final class TestObjectMapper {

    private TestObjectMapper() {
    }

    public static ObjectMapper objectMapper() {
        return Jackson2ObjectMapperBuilder.json()
                .modules(new LenientEnumModule())
                .build();
    }
}
