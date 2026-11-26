package uk.gov.pay.ledger.metadatakey.dao;

import org.springframework.jdbc.core.namedparam.MapSqlParameterSource;
import org.springframework.jdbc.core.namedparam.NamedParameterJdbcTemplate;
import org.springframework.jdbc.support.GeneratedKeyHolder;
import org.springframework.jdbc.support.KeyHolder;
import org.springframework.stereotype.Repository;

import java.util.Optional;

@Repository
public class MetadataKeyDao {

    private static final String INSERT_IF_NOT_EXIST = "INSERT INTO metadata_key(key) " +
            "SELECT :key " +
            "WHERE NOT EXISTS ( " +
            "    SELECT 1 " +
            "    FROM metadata_key " +
            "    WHERE key = :key )";

    private final NamedParameterJdbcTemplate jdbcTemplate;

    public MetadataKeyDao(NamedParameterJdbcTemplate jdbcTemplate) {
        this.jdbcTemplate = jdbcTemplate;
    }

    public Optional<Long> insertIfNotExist(String key) {
        KeyHolder keyHolder = new GeneratedKeyHolder();
        jdbcTemplate.update(INSERT_IF_NOT_EXIST, new MapSqlParameterSource("key", key), keyHolder,
                new String[]{"id"});
        return keyHolder.getKeyList().isEmpty()
                ? Optional.empty()
                : Optional.of(keyHolder.getKey().longValue());
    }
}
