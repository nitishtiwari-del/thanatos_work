package uk.gov.pay.ledger.report.mapper;

import org.springframework.jdbc.core.RowMapper;
import uk.gov.pay.ledger.report.entity.PerformanceReportEntity;

import java.math.BigDecimal;
import java.sql.ResultSet;
import java.sql.SQLException;

public class PerformanceReportEntityMapper implements RowMapper<PerformanceReportEntity>  {

    @Override
    public PerformanceReportEntity mapRow(ResultSet rs, int rowNumber) throws SQLException {
        return new PerformanceReportEntity(
                rs.getLong("volume"),
                new BigDecimal(rs.getString("total_amount")),
                new BigDecimal(rs.getString("avg_amount"))
        );
    }
}
