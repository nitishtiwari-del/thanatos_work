package uk.gov.pay.ledger.web;

import uk.gov.pay.ledger.exception.HttpStatusException;

import java.lang.reflect.ParameterizedType;
import java.util.ArrayList;
import java.util.Arrays;
import java.util.List;
import java.util.stream.Collectors;

/**
 * Converts query parameter values the way the original service's JAX-RS runtime does: an
 * unparsable value of a converted parameter is a not-found response, an unparsable value of an
 * enumerated parameter a bad request naming the parameter and its values, an empty value of a
 * converted parameter means the parameter was not sent, and a value absent from the request
 * falls back to the declared default.
 */
final class QueryParameterConverter {

    private QueryParameterConverter() {
    }

    /**
     * The values of a query parameter repeated in the request, each converted to the element type
     * of the target list type. The reported name is the parameter name as the original service
     * reports it ("query param x").
     */
    static List<?> convertList(String[] rawValues, Class<?> targetType, String reportedName) {
        Class<?> elementType = elementType(targetType);
        List<Object> converted = new ArrayList<>();
        for (String rawValue : rawValues) {
            Object value = convert(rawValue, elementType, null, reportedName);
            if (value != null) {
                converted.add(value);
            }
        }
        return converted;
    }

    private static Class<?> elementType(Class<?> targetType) {
        for (var genericInterface : targetType.getGenericInterfaces()) {
            if (genericInterface instanceof ParameterizedType parameterized
                    && parameterized.getRawType() == List.class) {
                return (Class<?>) parameterized.getActualTypeArguments()[0];
            }
        }
        return String.class;
    }

    /**
     * The value of the named query parameter, converted to the target type. The reported name
     * is the parameter name as the original service reports it ("query param x").
     */
    static Object convert(String rawValue, Class<?> targetType, String defaultValueString,
                          String reportedName) {
        try {
            return convertValue(rawValue, targetType, defaultValueString, reportedName);
        } catch (NumberFormatException e) {
            throw new HttpStatusException(404);
        }
    }

    private static Object convertValue(String rawValue, Class<?> targetType, String defaultValueString,
                                       String reportedName) {
        if (String.class.equals(targetType)) {
            return rawValue != null ? rawValue : defaultValueString;
        }
        if (targetType.isEnum()) {
            Object constant = convertEnum(rawValue, targetType, reportedName);
            return constant != null ? constant : convertEnum(defaultValueString, targetType, reportedName);
        }
        if (targetType.isPrimitive()) {
            String value = rawValue != null && !rawValue.trim().isEmpty() ? rawValue : defaultValueString;
            Object converted = convertSimple(value, targetType);
            return converted != null ? converted : primitiveDefaultValue(targetType);
        }
        Object converted = convertSimple(rawValue != null ? rawValue : defaultValueString, targetType);
        return converted != null ? converted : convertSimple(defaultValueString, targetType);
    }

    /**
     * Jersey's AbstractStringReader: an empty value converts to no value.
     */
    private static Object convertSimple(String value, Class<?> targetType) {
        if (value == null || value.isEmpty()) {
            return null;
        }
        if (Integer.class.equals(targetType) || Integer.TYPE.equals(targetType)) {
            return Integer.valueOf(value);
        }
        if (Long.class.equals(targetType) || Long.TYPE.equals(targetType)) {
            return Long.valueOf(value);
        }
        if (Boolean.class.equals(targetType) || Boolean.TYPE.equals(targetType)) {
            return Boolean.valueOf(value);
        }
        return fromStringConstructor(value, targetType);
    }

    private static Object fromStringConstructor(String value, Class<?> targetType) {
        try {
            return targetType.getConstructor(String.class).newInstance(value);
        } catch (ReflectiveOperationException e) {
            if (e.getCause() instanceof RuntimeException runtimeException) {
                throw runtimeException;
            }
            throw new IllegalArgumentException("Unsupported query parameter type " + targetType.getName(), e);
        }
    }

    /**
     * Dropwizard's FuzzyEnumParamConverter: an empty value means no value, the value is matched
     * against the constant names ignoring case and ignoring white space and the '-' and '.'
     * characters, then against the string form of the constants; no match is a bad request.
     */
    private static Object convertEnum(String value, Class<?> targetType, String reportedName) {
        if (value == null || value.isEmpty()) {
            return null;
        }
        for (Object constant : targetType.getEnumConstants()) {
            if (((Enum<?>) constant).name().equalsIgnoreCase(normalize(value))) {
                return constant;
            }
        }
        for (Object constant : targetType.getEnumConstants()) {
            if (((Enum<?>) constant).toString().equalsIgnoreCase(value)) {
                return constant;
            }
        }
        String values = Arrays.stream(targetType.getEnumConstants())
                .map(constant -> ((Enum<?>) constant).name())
                .collect(Collectors.joining(", "));
        throw new HttpStatusException(reportedName + " must be one of [" + values + "]", 400);
    }

    private static String normalize(String value) {
        return value.replace(" ", "").replace("\n", "").replace("\r", "").replace("\t", "")
                .replace("-", "_").replace(".", "_");
    }

    private static Object primitiveDefaultValue(Class<?> targetType) {
        if (Integer.TYPE.equals(targetType)) {
            return 0;
        }
        if (Long.TYPE.equals(targetType)) {
            return 0L;
        }
        if (Boolean.TYPE.equals(targetType)) {
            return false;
        }
        throw new IllegalArgumentException("Unsupported primitive query parameter type " + targetType.getName());
    }
}
