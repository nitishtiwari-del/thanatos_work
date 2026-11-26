package uk.gov.pay.ledger.util.fixture;

import org.springframework.jdbc.core.namedparam.NamedParameterJdbcTemplate;

public class MetadataKeyFixture {

    public static void insertMedataKeyIfNotExists(NamedParameterJdbcTemplate jdbcTemplate, String metadataKey) {
        DbFixture.execute(jdbcTemplate,
                        "INSERT INTO metadata_key(key) " +
                                "SELECT ? " +
                                "WHERE NOT EXISTS ( " +
                                "    SELECT 1 " +
                                "    FROM metadata_key " +
                                "    WHERE key = ? )"
                        ,
                        metadataKey,
                        metadataKey
                );
    }
}
