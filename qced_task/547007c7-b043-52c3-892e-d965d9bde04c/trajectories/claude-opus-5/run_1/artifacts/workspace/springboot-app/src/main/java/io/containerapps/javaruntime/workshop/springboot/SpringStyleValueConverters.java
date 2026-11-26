package io.containerapps.javaruntime.workshop.springboot;

import io.micronaut.core.convert.ConversionService;
import io.micronaut.core.convert.MutableConversionService;
import io.micronaut.core.convert.TypeConverter;
import io.micronaut.core.convert.TypeConverterRegistrar;
import jakarta.inject.Singleton;

import java.util.Iterator;
import java.util.List;
import java.util.Optional;

/**
 * Converts the values of a request the way Spring MVC does: a value given more than once is taken
 * from its first occurrence, a blank boolean is discarded so the default value of the argument
 * applies and any other boolean than the accepted words rejects the request.
 */
@Singleton
public class SpringStyleValueConverters implements TypeConverterRegistrar {

    private static final List<String> TRUE_VALUES = List.of("true", "on", "yes", "1");
    private static final List<String> FALSE_VALUES = List.of("false", "off", "no", "0");

    @Override
    public void register(MutableConversionService conversionService) {
        conversionService.addConverter(CharSequence.class, Boolean.class, (value, targetType, context) -> {
            String booleanValue = value.toString().trim().toLowerCase();
            if (booleanValue.isEmpty()) {
                return Optional.empty();
            }
            if (TRUE_VALUES.contains(booleanValue)) {
                return Optional.of(Boolean.TRUE);
            }
            if (FALSE_VALUES.contains(booleanValue)) {
                return Optional.of(Boolean.FALSE);
            }
            context.reject(value, new IllegalArgumentException("Invalid boolean value [" + value + "]"));
            return Optional.empty();
        });
        conversionService.addConverter(Iterable.class, Boolean.class, first(conversionService, Boolean.class));
        conversionService.addConverter(Iterable.class, Long.class, first(conversionService, Long.class));
        conversionService.addConverter(Iterable.class, Integer.class, first(conversionService, Integer.class));
    }

    @SuppressWarnings("rawtypes")
    private static <T> TypeConverter<Iterable, T> first(ConversionService conversionService, Class<T> targetType) {
        return (values, type, context) -> {
            Iterator<?> iterator = values.iterator();
            return iterator.hasNext() ? conversionService.convert(iterator.next(), targetType, context) : Optional.empty();
        };
    }
}
