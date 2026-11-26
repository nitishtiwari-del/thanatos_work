package uk.gov.pay.ledger.util;

import org.springframework.jdbc.core.namedparam.MapSqlParameterSource;
import org.springframework.jdbc.core.namedparam.NamedParameterJdbcTemplate;
import uk.gov.pay.ledger.transaction.model.TransactionType;
import uk.gov.pay.ledger.transaction.state.TransactionState;

import java.time.LocalDate;
import java.util.List;
import java.util.Map;

public class DatabaseTestHelper {

    private final NamedParameterJdbcTemplate jdbcTemplate;

    private DatabaseTestHelper(NamedParameterJdbcTemplate jdbcTemplate) {
        this.jdbcTemplate = jdbcTemplate;
    }

    public static DatabaseTestHelper aDatabaseTestHelper(NamedParameterJdbcTemplate jdbcTemplate) {
        return new DatabaseTestHelper(jdbcTemplate);
    }

    public List<Map<String, Object>> getEventsByExternalId(String externalId) {
        return jdbcTemplate.queryForList("SELECT * FROM event WHERE resource_external_id = :external_id",
                new MapSqlParameterSource("external_id", externalId));
    }

    public Map<String, Object> getEventByExternalId(String externalId) {
        return getEventsByExternalId(externalId).stream().findFirst().get();
    }

    public void truncateAllData() {
        jdbcTemplate.getJdbcOperations().execute(
                "TRUNCATE TABLE event CASCADE; "
                        + "TRUNCATE TABLE transaction CASCADE;"
                        + "TRUNCATE TABLE gateway_account_metadata CASCADE;"
                        + "TRUNCATE TABLE agreement CASCADE;"
                        + "TRUNCATE TABLE payment_instrument CASCADE;"
                        + "TRUNCATE TABLE transaction_redaction_info");
    }

    public void truncateAllPayoutData() {
        jdbcTemplate.getJdbcOperations().execute("TRUNCATE TABLE payout CASCADE");
    }

    public void truncateTransactionSummaryData() {
        jdbcTemplate.getJdbcOperations().execute("TRUNCATE TABLE transaction_summary");
    }

    public int getEventsCountByExternalId(String externalId) {
        return jdbcTemplate.queryForObject("SELECT COUNT(*) FROM event WHERE resource_external_id = :external_id",
                new MapSqlParameterSource("external_id", externalId), Integer.class);
    }

    public List<Map<String, Object>> getAllTransactions() {
        return jdbcTemplate.queryForList("SELECT * FROM transaction", new MapSqlParameterSource());
    }

    public Map<String, Object> getTransaction(String externalId) {
        return jdbcTemplate.queryForList("SELECT * FROM transaction WHERE external_id = :externalId",
                        new MapSqlParameterSource("externalId", externalId))
                .stream()
                .findFirst()
                .get();
    }

    public List<Map<String, Object>> getMetadataKey(String key) {
        return jdbcTemplate.queryForList("SELECT * FROM metadata_key where key = :key",
                new MapSqlParameterSource("key", key));
    }

    public List<Map<String, Object>> getTransactionMetadata(Long transactionId, String key) {
        return jdbcTemplate.queryForList("SELECT * FROM transaction_metadata where transaction_id = :transactionId"
                        + " and metadata_key_id = (select id from metadata_key where key = :key)",
                new MapSqlParameterSource()
                        .addValue("transactionId", transactionId)
                        .addValue("key", key));
    }

    public List<Map<String, Object>> getGatewayAccountMetadata(String gatewayAccountId, String key) {
        return jdbcTemplate.queryForList("SELECT * FROM gateway_account_metadata where gateway_account_id = :gatewayAccountId"
                        + " and metadata_key_id = (select id from metadata_key where key = :key)",
                new MapSqlParameterSource()
                        .addValue("gatewayAccountId", gatewayAccountId)
                        .addValue("key", key));
    }

    public List<Map<String, Object>> getTransactionSummary(String gatewayAccountId, TransactionType type,
                                                           TransactionState state, LocalDate transactionDate,
                                                           boolean live, boolean moto) {
        return jdbcTemplate.queryForList("SELECT * FROM transaction_summary where gateway_account_id = :gatewayAccountId"
                        + " and transaction_date = :transactionDate"
                        + " and type = :type"
                        + " and state = :state"
                        + " and live = :live"
                        + " and moto = :moto",
                new MapSqlParameterSource()
                        .addValue("gatewayAccountId", gatewayAccountId)
                        .addValue("transactionDate", transactionDate)
                        .addValue("state", state.name())
                        .addValue("type", type.name())
                        .addValue("live", live)
                        .addValue("moto", moto));
    }

    public List<Map<String, Object>> getTransactionSummary(String gatewayAccountId) {
        return jdbcTemplate.queryForList("SELECT * FROM transaction_summary where gateway_account_id = :gatewayAccountId",
                new MapSqlParameterSource("gatewayAccountId", gatewayAccountId));
    }
}
