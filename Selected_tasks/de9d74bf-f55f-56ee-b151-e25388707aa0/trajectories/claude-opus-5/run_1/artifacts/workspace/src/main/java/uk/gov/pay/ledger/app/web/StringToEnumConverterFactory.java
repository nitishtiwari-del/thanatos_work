package uk.gov.pay.ledger.app.web;

import org.springframework.core.convert.converter.Converter;
import org.springframework.core.convert.converter.ConverterFactory;

import java.util.Arrays;

import static java.lang.String.format;

/**
 * Reads an enum parameter the way the service always has: ignoring case, spaces and the difference
 * between dashes, dots and underscores, and matching either the name or the string value of a constant.
 */
public class StringToEnumConverterFactory implements ConverterFactory<String, Enum> {

    @Override
    public <T extends Enum> Converter<String, T> getConverter(Class<T> enumType) {
        return source -> {
            String value = source
                    .replace(" ", "")
                    .replace("\n", "")
                    .replace("\r", "")
                    .replace("\t", "")
                    .replace('-', '_')
                    .replace('.', '_');
            return Arrays.stream(enumType.getEnumConstants())
                    .filter(constant -> constant.name().equalsIgnoreCase(value)
                            || constant.toString().equalsIgnoreCase(value))
                    .findFirst()
                    .orElseThrow(() -> new IllegalArgumentException(
                            format("%s is not a valid %s", source, enumType.getSimpleName())));
        };
    }
}
