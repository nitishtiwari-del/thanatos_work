package uk.gov.pay.ledger.transactionsummary.dao;

import org.springframework.jdbc.core.namedparam.MapSqlParameterSource;
import org.springframework.jdbc.core.namedparam.NamedParameterJdbcTemplate;
import org.springframework.stereotype.Repository;
import uk.gov.pay.ledger.report.entity.GatewayAccountMonthlyPerformanceReportEntity;
import uk.gov.pay.ledger.report.entity.PerformanceReportEntity;
import uk.gov.pay.ledger.report.mapper.GatewayAccountMonthlyPerformanceReportEntityMapper;
import uk.gov.pay.ledger.report.mapper.PerformanceReportEntityMapper;
import uk.gov.pay.ledger.report.params.PerformanceReportParams;
import uk.gov.pay.ledger.transaction.state.TransactionState;

import java.time.LocalDate;
import java.util.List;

@Repository
public class TransactionSummaryDao {

    private static final String UPSERT_STRING = "INSERT INTO transaction_summary AS ts(gateway_account_id, type, " +
            " transaction_date, state, live, moto, total_amount_in_pence, no_of_transactions, total_fee_in_pence)" +
            " VALUES(:gatewayAccountId, :type, :transactionDate, :state, :live, :moto, :amountInPence, 1,0)" +
            " ON CONFLICT ON CONSTRAINT transaction_summmary_unique_key " +
            " DO UPDATE SET no_of_transactions = ts.no_of_transactions + 1, " +
            " total_amount_in_pence = :amountInPence + ts.total_amount_in_pence" +
            " WHERE ts.gateway_account_id = :gatewayAccountId " +
            " AND ts.transaction_date = :transactionDate " +
            " AND ts.state = :state " +
            " AND ts.type = :type" +
            " AND ts.live = :live" +
            " AND ts.moto = :moto";

    private static final String DEDUCT_TRANSACTION_SUMMARY = "UPDATE transaction_summary ts " +
            " SET no_of_transactions = ts.no_of_transactions - 1, " +
            " total_amount_in_pence = ts.total_amount_in_pence - :amountInPence, " +
            " total_fee_in_pence = ts.total_fee_in_pence - :feeInPence " +
            " WHERE ts.gateway_account_id = :gatewayAccountId " +
            " AND ts.transaction_date = :transactionDate " +
            " AND ts.state = :state " +
            " AND ts.type = :type" +
            " AND ts.live = :live" +
            " AND ts.moto = :moto";

    private static final String UPDATE_FEE = "UPDATE transaction_summary ts " +
            " SET total_fee_in_pence = ts.total_fee_in_pence + :feeInPence " +
            " WHERE ts.gateway_account_id = :gatewayAccountId " +
            " AND ts.transaction_date = :transactionDate " +
            " AND ts.state = :state " +
            " AND ts.type = :type" +
            " AND ts.live = :live" +
            " AND ts.moto = :moto";

    private static final String MONTHLY_GATEWAY_ACCOUNT_PERFORMANCE_STATISTICS = "SELECT " + "t.gateway_account_id, " +
            "COALESCE(SUM(t.no_of_transactions), 0) AS volume, " +
            "COALESCE(SUM(t.total_amount_in_pence), 0) AS total_amount, " +
            "COALESCE(SUM(t.total_amount_in_pence)/SUM(t.no_of_transactions), 0) AS avg_amount, " +
            "EXTRACT(YEAR from transaction_date) AS year, " +
            "EXTRACT(MONTH from transaction_date) AS month " +
            "FROM transaction_summary t " +
            "WHERE t.state = 'SUCCESS' " +
            "AND t.type = 'PAYMENT' " +
            "AND t.live = TRUE " +
            "AND transaction_date BETWEEN :startDate AND :endDate " +
            "GROUP BY t.gateway_account_id, year, month " +
            "ORDER BY t.gateway_account_id, year, month";

    private static final String PERFORMANCE_REPORT_QUERY = "SELECT COALESCE(SUM(t.no_of_transactions),0) AS volume, " +
            "COALESCE(SUM(t.total_amount_in_pence), 0) AS total_amount, " +
            "COALESCE(SUM(t.total_amount_in_pence)/SUM(t.no_of_transactions), 0) AS avg_amount " +
            "FROM transaction_summary t " +
            "WHERE t.type= 'PAYMENT' " +
            "AND t.live= TRUE";

    private static final String WITH_STATE = " AND t.state=:state";

    private static final String WITH_DATE_RANGE = " AND t.transaction_date BETWEEN :startDate AND :toDate";

    private final NamedParameterJdbcTemplate jdbcTemplate;

    public TransactionSummaryDao(NamedParameterJdbcTemplate jdbcTemplate) {
        this.jdbcTemplate = jdbcTemplate;
    }

    public void upsert(String gatewayAccountId, String transactionType, LocalDate transactionDate,
                       TransactionState state, Boolean live, boolean moto, Long amount) {
        jdbcTemplate.update(UPSERT_STRING, new MapSqlParameterSource()
                .addValue("gatewayAccountId", gatewayAccountId)
                .addValue("type", transactionType)
                .addValue("transactionDate", transactionDate)
                .addValue("state", state.name())
                .addValue("live", live)
                .addValue("moto", moto)
                .addValue("amountInPence", amount));
    }

    public void updateFee(String gatewayAccountId, String transactionType, LocalDate transactionDate,
                          TransactionState state, boolean live, boolean moto, Long fee) {
        jdbcTemplate.update(UPDATE_FEE, new MapSqlParameterSource()
                .addValue("gatewayAccountId", gatewayAccountId)
                .addValue("type", transactionType)
                .addValue("transactionDate", transactionDate)
                .addValue("state", state.name())
                .addValue("live", live)
                .addValue("moto", moto)
                .addValue("feeInPence", fee));
    }

    public void deductTransactionSummaryFor(String gatewayAccountId, String transactionType,
                                            LocalDate transactionDate, TransactionState state, boolean live,
                                            boolean moto, Long amount, Long fee) {
        jdbcTemplate.update(DEDUCT_TRANSACTION_SUMMARY, new MapSqlParameterSource()
                .addValue("gatewayAccountId", gatewayAccountId)
                .addValue("type", transactionType)
                .addValue("transactionDate", transactionDate)
                .addValue("state", state.name())
                .addValue("live", live)
                .addValue("moto", moto)
                .addValue("amountInPence", amount)
                .addValue("feeInPence", fee));
    }

    public List<GatewayAccountMonthlyPerformanceReportEntity> monthlyPerformanceReportForGatewayAccounts(LocalDate startDate, LocalDate endDate) {
        return jdbcTemplate.query(MONTHLY_GATEWAY_ACCOUNT_PERFORMANCE_STATISTICS,
                new MapSqlParameterSource()
                        .addValue("startDate", startDate)
                        .addValue("endDate", endDate),
                new GatewayAccountMonthlyPerformanceReportEntityMapper());
    }

    public PerformanceReportEntity performanceReportForPaymentTransactions(PerformanceReportParams params) {
        StringBuilder queryString = new StringBuilder(PERFORMANCE_REPORT_QUERY);
        params.getState().ifPresent(state -> queryString.append(WITH_STATE));
        params.getDateRange().ifPresent(dateRange -> queryString.append(WITH_DATE_RANGE));

        MapSqlParameterSource parameters = new MapSqlParameterSource();
        params.getState().ifPresent(state -> parameters.addValue("state", state.name()));
        params.getDateRange().ifPresent(dateRange -> {
            parameters.addValue("startDate", dateRange.getFromDate());
            parameters.addValue("toDate", dateRange.getToDate());
        });

        return jdbcTemplate.queryForObject(queryString.toString(), parameters,
                new PerformanceReportEntityMapper());
    }
}
