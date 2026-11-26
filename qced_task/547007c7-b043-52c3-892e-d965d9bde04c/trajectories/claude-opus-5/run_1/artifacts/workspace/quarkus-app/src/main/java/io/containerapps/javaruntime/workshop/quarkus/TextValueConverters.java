package io.containerapps.javaruntime.workshop.quarkus;

import io.micronaut.core.convert.MutableConversionService;
import io.micronaut.core.convert.TypeConverterRegistrar;
import jakarta.inject.Singleton;

import java.util.Optional;

/**
 * Reads the booleans of a request from their text: only the word {@code true} is true, whatever its
 * case, and any other text, including no text at all, is false.
 */
@Singleton
public class TextValueConverters implements TypeConverterRegistrar {

    @Override
    public void register(MutableConversionService conversionService) {
        conversionService.addConverter(CharSequence.class, Boolean.class,
            (value, targetType, context) -> Optional.of(Boolean.parseBoolean(value.toString())));
    }
}
