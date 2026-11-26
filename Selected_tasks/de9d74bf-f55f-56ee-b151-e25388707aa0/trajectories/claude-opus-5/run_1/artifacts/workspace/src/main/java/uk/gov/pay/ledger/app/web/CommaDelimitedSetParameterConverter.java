package uk.gov.pay.ledger.app.web;

import org.springframework.core.convert.converter.Converter;
import uk.gov.pay.ledger.util.CommaDelimitedSetParameter;

public class CommaDelimitedSetParameterConverter implements Converter<String, CommaDelimitedSetParameter> {

    @Override
    public CommaDelimitedSetParameter convert(String source) {
        return new CommaDelimitedSetParameter(source);
    }
}
