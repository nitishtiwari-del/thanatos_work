package uk.gov.pay.ledger.util.dao;

import org.springframework.jdbc.core.namedparam.BeanPropertySqlParameterSource;
import org.springframework.jdbc.core.namedparam.MapSqlParameterSource;
import org.springframework.jdbc.core.namedparam.SqlParameterSource;

import java.time.ZonedDateTime;
import java.util.Collection;
import java.util.Map;

/**
 * Turns the values of entities and search parameters into the values the database driver understands.
 */
public final class SqlParameters {

    private SqlParameters() {
    }

    public static SqlParameterSource of(Object entity) {
        return new BeanPropertySqlParameterSource(entity) {
            @Override
            public Object getValue(String paramName) {
                return databaseValue(super.getValue(paramName));
            }
        };
    }

    public static MapSqlParameterSource of(Map<String, Object> values) {
        MapSqlParameterSource parameters = new MapSqlParameterSource();
        values.forEach((name, value) -> {
            if (value instanceof Collection<?> collection && collection.isEmpty()) {
                throw new IllegalArgumentException("Cannot bind an empty list of values to " + name);
            }
            parameters.addValue(name, databaseValue(value));
        });
        return parameters;
    }

    public static Object databaseValue(Object value) {
        if (value instanceof ZonedDateTime dateTime) {
            return dateTime.toOffsetDateTime();
        }
        if (value instanceof Enum<?> enumValue) {
            return enumValue.name();
        }
        return value;
    }
}
