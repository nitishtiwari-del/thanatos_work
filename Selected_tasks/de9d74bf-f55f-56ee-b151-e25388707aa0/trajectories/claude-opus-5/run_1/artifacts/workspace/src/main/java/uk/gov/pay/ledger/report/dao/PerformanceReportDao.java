package uk.gov.pay.ledger.report.dao;

import org.springframework.jdbc.core.namedparam.MapSqlParameterSource;
import org.springframework.jdbc.core.namedparam.NamedParameterJdbcTemplate;
import org.springframework.stereotype.Repository;
import uk.gov.pay.ledger.report.entity.PerformanceReportEntity;
import uk.gov.pay.ledger.report.mapper.PerformanceReportEntityMapper;
import uk.gov.pay.ledger.transaction.state.TransactionState;

import java.time.ZonedDateTime;

@Repository
public class PerformanceReportDao {

    private static final String PERFORMANCE_REPORT =
            "select coalesce(count(amount),0) as volume, coalesce(sum(amount),0) total_amount, " +
                    "coalesce(avg(amount),0) avg_amount from transaction " +
            "where type='PAYMENT' and live=true";

    private static final String WITH_STATE = " and state=:state";

    private static final String WITH_DATE_RANGE = " and created_date between :startDate and :toDate";

    private final NamedParameterJdbcTemplate jdbcTemplate;

    public PerformanceReportDao(NamedParameterJdbcTemplate jdbcTemplate) {
        this.jdbcTemplate = jdbcTemplate;
    }

    public PerformanceReportEntity performanceReportForPaymentTransactions(String fromDate, String toDate, String state) {
        StringBuilder queryString = new StringBuilder(PERFORMANCE_REPORT);

        if (fromDate != null && toDate != null) queryString.append(WITH_DATE_RANGE);
        if (state != null) queryString.append(WITH_STATE);

        MapSqlParameterSource parameters = new MapSqlParameterSource();
        if (state != null) parameters.addValue("state", TransactionState.from(state).name());
        if (fromDate != null && toDate != null) {
            parameters.addValue("startDate", ZonedDateTime.parse(fromDate).toOffsetDateTime());
            parameters.addValue("toDate", ZonedDateTime.parse(toDate).toOffsetDateTime());
        }

        return jdbcTemplate.queryForObject(queryString.toString(), parameters,
                new PerformanceReportEntityMapper());
    }
}
