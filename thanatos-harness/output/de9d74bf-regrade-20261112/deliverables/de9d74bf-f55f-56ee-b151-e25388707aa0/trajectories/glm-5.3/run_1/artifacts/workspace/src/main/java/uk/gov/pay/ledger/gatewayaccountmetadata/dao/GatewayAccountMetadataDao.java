package uk.gov.pay.ledger.gatewayaccountmetadata.dao;

import org.springframework.jdbc.core.namedparam.MapSqlParameterSource;
import org.springframework.jdbc.core.namedparam.NamedParameterJdbcTemplate;

import java.util.List;
import org.springframework.stereotype.Component;

@Component
public class GatewayAccountMetadataDao {

    private static final String FIND_METADATA_KEYS = "SELECT distinct mk.key FROM gateway_account_metadata gam, metadata_key mk " +
            " WHERE gam.metadata_key_id = mk.id" +
            " AND gateway_account_id in (:gatewayAccountIDs) ";

    private static final String UPSERT_STRING = "INSERT INTO gateway_account_metadata(gateway_account_id, metadata_key_id) " +
            "VALUES(:gatewayAccountId, (select id from metadata_key where key = :key )) " +
            "ON CONFLICT ON CONSTRAINT gateway_account_id_and_metadata_key_id_key " +
            "DO NOTHING ";

    private final NamedParameterJdbcTemplate jdbcTemplate;

    public GatewayAccountMetadataDao(NamedParameterJdbcTemplate jdbcTemplate) {
        this.jdbcTemplate = jdbcTemplate;
    }

    public void upsert(String gatewayAccountId, String key) {
        MapSqlParameterSource parameters = new MapSqlParameterSource()
                .addValue("gatewayAccountId", gatewayAccountId)
                .addValue("key", key);
        jdbcTemplate.update(UPSERT_STRING, parameters);
    }

    public List<String> findMetadataKeysForGatewayAccounts(List<String> gatewayAccountIDs) {
        return jdbcTemplate.queryForList(FIND_METADATA_KEYS,
                new MapSqlParameterSource("gatewayAccountIDs", gatewayAccountIDs), String.class);
    }
}
