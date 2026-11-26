package uk.gov.pay.ledger.util.fixture;

import org.springframework.jdbc.core.namedparam.NamedParameterJdbcTemplate;

public class TransactionMetadataFixture {

    private long transactionId;
    private String metadataKey;
    private String value;

    public static TransactionMetadataFixture aTransactionMetadataFixture() {
        return new TransactionMetadataFixture();
    }

    public TransactionMetadataFixture insert(NamedParameterJdbcTemplate jdbcTemplate) {
        DbFixture.execute(jdbcTemplate,
                        "INSERT INTO" +
                                "    transaction_metadata(" +
                                "        transaction_id," +
                                "        metadata_key_id," +
                                "        value" +
                                "    )" +
                                "VALUES(?, (select id from metadata_key where key = ?), ?)",
                        transactionId,
                        metadataKey,
                        value
                );
        return this;
    }

    public TransactionMetadataFixture withTransactionId(long transactionId) {
        this.transactionId = transactionId;
        return this;
    }

    public TransactionMetadataFixture withMetadataKey(String metadataKey) {
        this.metadataKey = metadataKey;
        return this;
    }

    public TransactionMetadataFixture withValue(String value) {
        this.value = value;
        return this;
    }
}
