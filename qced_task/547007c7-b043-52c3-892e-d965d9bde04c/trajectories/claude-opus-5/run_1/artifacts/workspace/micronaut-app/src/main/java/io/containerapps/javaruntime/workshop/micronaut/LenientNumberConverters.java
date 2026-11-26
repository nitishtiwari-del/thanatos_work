package io.containerapps.javaruntime.workshop.micronaut;

import io.micronaut.core.convert.ConversionService;
import io.micronaut.core.convert.MutableConversionService;
import io.micronaut.core.convert.TypeConverter;
import io.micronaut.core.convert.TypeConverterRegistrar;
import jakarta.inject.Singleton;

import java.util.Iterator;
import java.util.Optional;
import java.util.function.Function;

/**
 * Converts the numbers of a request leniently: a value that cannot be parsed as a number, or that
 * is given more than once, is discarded so the default value declared on the argument applies
 * instead of the request being rejected.
 */
@Singleton
public class LenientNumberConverters implements TypeConverterRegistrar {

    @Override
    public void register(MutableConversionService conversionService) {
        conversionService.addConverter(CharSequence.class, Long.class, parsed(Long::parseLong));
        conversionService.addConverter(CharSequence.class, Integer.class, parsed(Integer::parseInt));
        conversionService.addConverter(Iterable.class, Long.class, single(conversionService, Long.class));
        conversionService.addConverter(Iterable.class, Integer.class, single(conversionService, Integer.class));
    }

    private static <T extends Number> TypeConverter<CharSequence, T> parsed(Function<String, T> parser) {
        return (value, targetType, context) -> {
            try {
                return Optional.of(parser.apply(value.toString().trim()));
            } catch (NumberFormatException e) {
                return Optional.empty();
            }
        };
    }

    @SuppressWarnings("rawtypes")
    private static <T extends Number> TypeConverter<Iterable, T> single(ConversionService conversionService, Class<T> numberType) {
        return (values, targetType, context) -> {
            Iterator<?> iterator = values.iterator();
            if (!iterator.hasNext()) {
                return Optional.empty();
            }
            Object value = iterator.next();
            return iterator.hasNext() ? Optional.empty() : conversionService.convert(value, numberType);
        };
    }
}
