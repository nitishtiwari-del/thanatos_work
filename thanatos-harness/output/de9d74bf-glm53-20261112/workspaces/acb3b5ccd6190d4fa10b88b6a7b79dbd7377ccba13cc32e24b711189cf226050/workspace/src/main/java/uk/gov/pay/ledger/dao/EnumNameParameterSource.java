package uk.gov.pay.ledger.dao;

import org.springframework.jdbc.core.namedparam.BeanPropertySqlParameterSource;
import org.springframework.jdbc.core.namedparam.MapSqlParameterSource;
import org.springframework.jdbc.core.namedparam.SqlParameterSource;

import java.time.ZonedDateTime;
import java.util.List;
import java.util.Map;

/**
 * The properties of a bean as the values of a statement's named parameters, as the original
 * service's data access layer binds them: an enumerated value as its name and a date and time
 * in UTC as the offset date and time the database driver carries.
 */
public class EnumNameParameterSource implements SqlParameterSource {

    private final MapSqlParameterSource parameters;

    public EnumNameParameterSource(Object bean) {
        BeanPropertySqlParameterSource beanParameters = new BeanPropertySqlParameterSource(bean);
        MapSqlParameterSource parameters = new MapSqlParameterSource();
        for (String name : beanParameters.getParameterNames()) {
            parameters.addValue(name, convert(beanParameters.getValue(name)));
        }
        this.parameters = parameters;
    }

    public EnumNameParameterSource(Map<String, Object> values) {
        MapSqlParameterSource parameters = new MapSqlParameterSource();
        values.forEach((name, value) -> {
            if (value instanceof List<?> list && list.isEmpty()) {
                // as the original service's data access layer rejects an empty list bound to an IN clause
                throw new IllegalArgumentException(
                        "argument is null or empty; this is forbidden on this call to `bindList`");
            }
            parameters.addValue(name, convert(value));
        });
        this.parameters = parameters;
    }

    /**
     * Adds a value, as the original service's data access layer binds one.
     */
    public EnumNameParameterSource addValue(String paramName, Object value) {
        parameters.addValue(paramName, convert(value));
        return this;
    }

    @Override
    public boolean hasValue(String paramName) {
        return parameters.hasValue(paramName);
    }

    @Override
    public Object getValue(String paramName) throws IllegalArgumentException {
        return parameters.getValue(paramName);
    }

    @Override
    public int getSqlType(String paramName) {
        return parameters.getSqlType(paramName);
    }

    @Override
    public String getTypeName(String paramName) {
        return parameters.getTypeName(paramName);
    }

    public String[] getParameterNames() {
        return parameters.getParameterNames();
    }

    public static Object convert(Object value) {
        if (value instanceof Enum<?> enumValue) {
            return enumValue.name();
        }
        if (value instanceof ZonedDateTime dateTime) {
            return dateTime.toOffsetDateTime();
        }
        return value;
    }
}
