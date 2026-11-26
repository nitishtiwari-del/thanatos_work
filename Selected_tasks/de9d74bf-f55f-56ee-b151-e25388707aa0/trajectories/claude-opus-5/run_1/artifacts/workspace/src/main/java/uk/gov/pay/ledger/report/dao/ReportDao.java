package uk.gov.pay.ledger.report.dao;

import org.apache.commons.lang3.StringUtils;
import org.springframework.jdbc.core.namedparam.MapSqlParameterSource;
import org.springframework.jdbc.core.namedparam.NamedParameterJdbcTemplate;
import org.springframework.stereotype.Repository;
import uk.gov.pay.ledger.report.dao.builder.TransactionStatisticQuery;
import uk.gov.pay.ledger.report.entity.PaymentCountByStateResult;
import uk.gov.pay.ledger.report.entity.TimeseriesReportSlice;
import uk.gov.pay.ledger.report.entity.TransactionsStatisticsResult;
import uk.gov.pay.ledger.report.mapper.ReportMapper;
import uk.gov.pay.ledger.transaction.model.TransactionType;
import uk.gov.pay.ledger.transaction.state.TransactionState;
import uk.gov.pay.ledger.util.dao.SqlParameters;

import java.time.ZonedDateTime;
import java.util.List;

@Repository
public class ReportDao {
    private static final String COUNT_TRANSACTIONS_BY_STATE = "SELECT state, count(1) AS count FROM transaction t " +
            "WHERE type = :transactionType::transaction_type " +
            ":searchExtraFields " +
            "GROUP BY state";

    private static final String TRANSACTION_SUMMARY_STATISTICS = "SELECT count(1) AS count, " +
            "SUM(CASE WHEN total_amount IS NULL THEN amount ELSE total_amount END) AS grossAmount " +
            "FROM transaction t " +
            "WHERE type = :transactionType::transaction_type " +
            "AND state = :state " +
            ":searchExtraFields ";

    private static final String TRANSACTIONS_VOLUME_BY_TIMESERIES = "SELECT " +
            "date_trunc('hour', t.created_date) as timestamp, " +
            "COUNT(*) as all_payments, " +
            "COUNT(*) filter (WHERE t.state IN ('ERROR', 'ERROR_GATEWAY')) as errored_payments, " +
            "COUNT(*) filter (WHERE t.state IN ('SUCCESS')) as completed_payments, " +
            "SUM(t.amount) as amount, SUM(t.net_amount) as net_amount, SUM(t.total_amount) as total_amount, SUM(t.fee) as fee " +
            "FROM transaction t " +
            "WHERE t.live AND (t.created_date BETWEEN :fromDate AND :toDate) " +
            "GROUP BY date_trunc('hour', t.created_date) " +
            "ORDER BY date_trunc('hour', t.created_date)";

    private final NamedParameterJdbcTemplate jdbcTemplate;

    public ReportDao(NamedParameterJdbcTemplate jdbcTemplate) {
        this.jdbcTemplate = jdbcTemplate;
    }

    public List<PaymentCountByStateResult> getPaymentCountsByState(TransactionStatisticQuery transactionStatisticQuery) {
        String template = createSearchTemplate(transactionStatisticQuery.getFilterTemplates(),
                COUNT_TRANSACTIONS_BY_STATE);

        MapSqlParameterSource parameters = SqlParameters.of(transactionStatisticQuery.getQueryMap())
                .addValue("transactionType", TransactionType.PAYMENT.name());

        return jdbcTemplate.query(template, parameters, (rs, rowNumber) -> {
            String state = rs.getString("state");
            Long count = rs.getLong("count");
            return new PaymentCountByStateResult(state, count);
        });
    }

    public TransactionsStatisticsResult getTransactionSummaryStatistics(TransactionStatisticQuery transactionStatisticQuery, TransactionType transactionType) {
        String template = createSearchTemplate(transactionStatisticQuery.getFilterTemplates(), TRANSACTION_SUMMARY_STATISTICS);

        MapSqlParameterSource parameters = SqlParameters.of(transactionStatisticQuery.getQueryMap())
                .addValue("transactionType", transactionType.name())
                .addValue("state", TransactionState.SUCCESS.name());

        return jdbcTemplate.queryForObject(template, parameters, (rs, rowNumber) -> {
            long count = rs.getLong("count");
            long grossAmount = rs.getLong("grossAmount");
            return new TransactionsStatisticsResult(count, grossAmount);
        });
    }

    public List<TimeseriesReportSlice> getTransactionsVolumeByTimeseries(ZonedDateTime fromDate, ZonedDateTime toDate) {
        MapSqlParameterSource parameters = new MapSqlParameterSource()
                .addValue("fromDate", fromDate.toOffsetDateTime())
                .addValue("toDate", toDate.toOffsetDateTime());
        return jdbcTemplate.query(TRANSACTIONS_VOLUME_BY_TIMESERIES, parameters, new ReportMapper());
    }

    private String createSearchTemplate(
            List<String> filterTemplates,
            String baseQueryString) {

        String searchClauseTemplate = String.join(" AND ", filterTemplates);
        searchClauseTemplate = StringUtils.isNotBlank(searchClauseTemplate) ?
                "AND " + searchClauseTemplate :
                "";

        return baseQueryString.replace(
                ":searchExtraFields",
                searchClauseTemplate);
    }
}
