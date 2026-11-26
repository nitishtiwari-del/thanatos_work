package uk.gov.pay.ledger.metadatakey.dao;

import org.springframework.jdbc.core.namedparam.MapSqlParameterSource;
import org.springframework.jdbc.core.namedparam.NamedParameterJdbcTemplate;
import org.springframework.jdbc.support.GeneratedKeyHolder;
import org.springframework.jdbc.support.KeyHolder;

import java.util.Optional;
import org.springframework.stereotype.Component;

@Component
public class MetadataKeyDao {

    private final NamedParameterJdbcTemplate jdbcTemplate;

    public MetadataKeyDao(NamedParameterJdbcTemplate jdbcTemplate) {
        this.jdbcTemplate = jdbcTemplate;
    }

    public Optional<Long> insertIfNotExist(String key) {
        KeyHolder keyHolder = new GeneratedKeyHolder();
        int inserted = jdbcTemplate.update("INSERT INTO metadata_key(key) " +
                        "SELECT :key " +
                        "WHERE NOT EXISTS ( " +
                        "    SELECT 1 " +
                        "    FROM metadata_key " +
                        "    WHERE key = :key )",
                new MapSqlParameterSource("key", key), keyHolder, new String[]{"id"});
        if (inserted == 0) {
            return Optional.empty();
        }
        Number id = keyHolder.getKey();
        return id == null ? Optional.empty() : Optional.of(id.longValue());
    }
}
