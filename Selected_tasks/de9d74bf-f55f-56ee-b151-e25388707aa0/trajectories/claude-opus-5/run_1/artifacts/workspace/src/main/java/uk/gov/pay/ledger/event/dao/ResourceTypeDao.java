package uk.gov.pay.ledger.event.dao;

import org.springframework.jdbc.core.namedparam.MapSqlParameterSource;
import org.springframework.jdbc.core.namedparam.NamedParameterJdbcTemplate;
import org.springframework.stereotype.Repository;

@Repository
public class ResourceTypeDao {

    private static final String GET_RESOURCE_TYPE_ID_BY_NAME =
            "SELECT id FROM resource_type WHERE upper(name) = :name";

    private final NamedParameterJdbcTemplate jdbcTemplate;

    public ResourceTypeDao(NamedParameterJdbcTemplate jdbcTemplate) {
        this.jdbcTemplate = jdbcTemplate;
    }

    public int getResourceTypeIdByName(String name) {
        return jdbcTemplate.queryForObject(GET_RESOURCE_TYPE_ID_BY_NAME,
                new MapSqlParameterSource("name", name), Integer.class);
    }
}
