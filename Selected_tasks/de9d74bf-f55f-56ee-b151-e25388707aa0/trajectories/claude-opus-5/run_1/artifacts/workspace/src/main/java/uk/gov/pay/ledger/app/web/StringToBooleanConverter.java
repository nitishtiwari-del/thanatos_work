package uk.gov.pay.ledger.app.web;

import org.springframework.core.convert.converter.Converter;

/**
 * Reads a boolean parameter the way the service always has: anything but "true", in any case, is false.
 */
public class StringToBooleanConverter implements Converter<String, Boolean> {

    @Override
    public Boolean convert(String source) {
        return Boolean.valueOf(source);
    }
}
