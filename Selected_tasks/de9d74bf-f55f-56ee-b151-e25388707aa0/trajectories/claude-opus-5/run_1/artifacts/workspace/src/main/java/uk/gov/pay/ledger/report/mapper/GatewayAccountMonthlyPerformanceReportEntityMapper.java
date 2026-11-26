package uk.gov.pay.ledger.report.mapper;

import org.springframework.jdbc.core.RowMapper;
import uk.gov.pay.ledger.report.entity.GatewayAccountMonthlyPerformanceReportEntity;

import java.math.BigDecimal;
import java.sql.ResultSet;
import java.sql.SQLException;

public class GatewayAccountMonthlyPerformanceReportEntityMapper implements RowMapper<GatewayAccountMonthlyPerformanceReportEntity> {

    @Override
    public GatewayAccountMonthlyPerformanceReportEntity mapRow(ResultSet rs, int rowNumber) throws SQLException {
        return new GatewayAccountMonthlyPerformanceReportEntity(
                rs.getLong("gateway_account_id"),
                rs.getLong("volume"),
                new BigDecimal(rs.getString("total_amount")),
                new BigDecimal(rs.getString("avg_amount")),
                rs.getLong("year"),
                rs.getLong("month")
        );
    }
}
