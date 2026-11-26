package uk.gov.pay.ledger.expungeorredact.dao;

import org.springframework.jdbc.core.namedparam.MapSqlParameterSource;
import org.springframework.jdbc.core.namedparam.NamedParameterJdbcTemplate;
import org.springframework.stereotype.Repository;

import java.sql.Timestamp;
import java.time.ZoneOffset;
import java.time.ZonedDateTime;

@Repository
public class TransactionRedactionInfoDao {

    private static final String INSERT = "INSERT INTO transaction_redaction_info(last_processed_transaction_created_date) " +
            "VALUES (:createdDateOfLastProcessedTransaction)";

    private static final String GET_CREATED_DATE_OF_LAST_PROCESSED_TRANSACTION =
            "select max(last_processed_transaction_created_date) from transaction_redaction_info";

    private static final String UPDATE = "UPDATE transaction_redaction_info " +
            " SET last_processed_transaction_created_date = :createdDateOfLastProcessedTransaction";

    private final NamedParameterJdbcTemplate jdbcTemplate;

    public TransactionRedactionInfoDao(NamedParameterJdbcTemplate jdbcTemplate) {
        this.jdbcTemplate = jdbcTemplate;
    }

    public void insert(ZonedDateTime createdDateOfLastProcessedTransaction) {
        jdbcTemplate.update(INSERT, parameters(createdDateOfLastProcessedTransaction));
    }

    public ZonedDateTime getCreatedDateOfLastProcessedTransaction() {
        Timestamp timestamp = jdbcTemplate.queryForObject(GET_CREATED_DATE_OF_LAST_PROCESSED_TRANSACTION,
                new MapSqlParameterSource(), Timestamp.class);
        return timestamp == null ? null : ZonedDateTime.ofInstant(timestamp.toInstant(), ZoneOffset.UTC);
    }

    public void update(ZonedDateTime createdDateOfLastProcessedTransaction) {
        jdbcTemplate.update(UPDATE, parameters(createdDateOfLastProcessedTransaction));
    }

    private MapSqlParameterSource parameters(ZonedDateTime createdDateOfLastProcessedTransaction) {
        return new MapSqlParameterSource("createdDateOfLastProcessedTransaction",
                createdDateOfLastProcessedTransaction.toOffsetDateTime());
    }
}
