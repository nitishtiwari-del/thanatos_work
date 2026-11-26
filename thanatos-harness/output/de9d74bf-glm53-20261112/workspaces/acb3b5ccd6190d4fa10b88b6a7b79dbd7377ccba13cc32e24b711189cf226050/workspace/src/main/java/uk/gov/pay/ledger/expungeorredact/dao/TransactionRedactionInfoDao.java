package uk.gov.pay.ledger.expungeorredact.dao;

import org.springframework.jdbc.core.namedparam.MapSqlParameterSource;
import org.springframework.jdbc.core.namedparam.NamedParameterJdbcTemplate;

import java.time.ZonedDateTime;
import org.springframework.stereotype.Component;

@Component
public class TransactionRedactionInfoDao {

    private final NamedParameterJdbcTemplate jdbcTemplate;

    public TransactionRedactionInfoDao(NamedParameterJdbcTemplate jdbcTemplate) {
        this.jdbcTemplate = jdbcTemplate;
    }

    public void insert(ZonedDateTime createdDateOfLastProcessedTransaction) {
        jdbcTemplate.update("INSERT INTO transaction_redaction_info(last_processed_transaction_created_date) " +
                        "VALUES (:createdDateOfLastProcessedTransaction)",
                new MapSqlParameterSource("createdDateOfLastProcessedTransaction",
                        createdDateOfLastProcessedTransaction.toOffsetDateTime()));
    }

    public ZonedDateTime getCreatedDateOfLastProcessedTransaction() {
        java.time.OffsetDateTime date = jdbcTemplate.queryForObject(
                "select max(last_processed_transaction_created_date) from transaction_redaction_info",
                new MapSqlParameterSource(), java.time.OffsetDateTime.class);
        return date == null ? null : date.toZonedDateTime();
    }

    public void update(ZonedDateTime createdDateOfLastProcessedTransaction) {
        jdbcTemplate.update("UPDATE transaction_redaction_info " +
                        " SET last_processed_transaction_created_date = :createdDateOfLastProcessedTransaction",
                new MapSqlParameterSource("createdDateOfLastProcessedTransaction",
                        createdDateOfLastProcessedTransaction.toOffsetDateTime()));
    }
}
