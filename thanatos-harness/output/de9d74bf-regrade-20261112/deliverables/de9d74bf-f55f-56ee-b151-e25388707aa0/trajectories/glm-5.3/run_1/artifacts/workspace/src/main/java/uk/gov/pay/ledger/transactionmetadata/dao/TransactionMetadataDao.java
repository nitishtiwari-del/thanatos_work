package uk.gov.pay.ledger.transactionmetadata.dao;

import org.springframework.jdbc.core.namedparam.MapSqlParameterSource;
import org.springframework.jdbc.core.namedparam.NamedParameterJdbcTemplate;
import org.springframework.stereotype.Component;

@Component
public class TransactionMetadataDao {

    private static final String UPSERT_STRING = "INSERT INTO transaction_metadata(transaction_id, metadata_key_id, value) " +
            "VALUES(:transactionId, (select id from metadata_key where key = :key ), :value) " +
            "ON CONFLICT ON CONSTRAINT transaction_id_and_metadata_key_id_key " +
            "DO UPDATE SET value = EXCLUDED.value " +
            "WHERE transaction_metadata.transaction_id = EXCLUDED.transaction_id " +
            "AND transaction_metadata.metadata_key_id = EXCLUDED.metadata_key_id";

    private final NamedParameterJdbcTemplate jdbcTemplate;

    public TransactionMetadataDao(NamedParameterJdbcTemplate jdbcTemplate) {
        this.jdbcTemplate = jdbcTemplate;
    }

    public void upsert(Long transactionId, String key, String value) {
        MapSqlParameterSource parameters = new MapSqlParameterSource()
                .addValue("transactionId", transactionId)
                .addValue("key", key)
                .addValue("value", value);
        jdbcTemplate.update(UPSERT_STRING, parameters);
    }
}
