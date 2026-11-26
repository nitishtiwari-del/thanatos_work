package uk.gov.pay.ledger.event.dao;

import org.springframework.jdbc.core.namedparam.MapSqlParameterSource;
import org.springframework.jdbc.core.namedparam.NamedParameterJdbcTemplate;
import org.springframework.stereotype.Component;

@Component
public class ResourceTypeDao {

    private final NamedParameterJdbcTemplate jdbcTemplate;

    public ResourceTypeDao(NamedParameterJdbcTemplate jdbcTemplate) {
        this.jdbcTemplate = jdbcTemplate;
    }

    public int getResourceTypeIdByName(String name) {
        Integer id = jdbcTemplate.queryForObject("SELECT id FROM resource_type WHERE upper(name) = :name",
                new MapSqlParameterSource("name", name), Integer.class);
        return id == null ? 0 : id;
    }
}
