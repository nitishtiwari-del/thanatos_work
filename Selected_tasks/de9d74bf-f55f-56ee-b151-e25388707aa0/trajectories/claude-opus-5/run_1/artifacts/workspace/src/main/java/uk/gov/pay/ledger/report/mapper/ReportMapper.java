package uk.gov.pay.ledger.report.mapper;

import org.springframework.jdbc.core.RowMapper;
import uk.gov.pay.ledger.report.entity.TimeseriesReportSlice;

import java.sql.ResultSet;
import java.sql.SQLException;
import java.time.ZoneOffset;
import java.time.ZonedDateTime;

public class ReportMapper implements RowMapper<TimeseriesReportSlice>  {

    @Override
    public TimeseriesReportSlice mapRow(ResultSet rs, int rowNumber) throws SQLException {
        return new TimeseriesReportSlice(
                ZonedDateTime.ofInstant(rs.getTimestamp("timestamp").toInstant(), ZoneOffset.UTC),
                rs.getInt("all_payments"),
                rs.getInt("errored_payments"),
                rs.getInt("completed_payments"),
                rs.getInt("amount"),
                rs.getInt("net_amount"),
                rs.getInt("total_amount"),
                rs.getInt("fee")
        );
    }
}
