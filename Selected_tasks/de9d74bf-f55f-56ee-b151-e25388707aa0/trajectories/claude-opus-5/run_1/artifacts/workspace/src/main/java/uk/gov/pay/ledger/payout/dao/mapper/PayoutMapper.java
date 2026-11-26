package uk.gov.pay.ledger.payout.dao.mapper;

import org.springframework.jdbc.core.RowMapper;
import uk.gov.pay.ledger.payout.entity.PayoutEntity;
import uk.gov.pay.ledger.payout.state.PayoutState;

import java.sql.ResultSet;
import java.sql.SQLException;
import java.sql.Timestamp;
import java.time.ZoneOffset;
import java.time.ZonedDateTime;
import java.util.Optional;

import static uk.gov.pay.ledger.util.dao.MapperUtils.getBooleanWithNullCheck;

public class PayoutMapper implements RowMapper<PayoutEntity> {

    @Override
    public PayoutEntity mapRow(ResultSet rs, int rowNumber) throws SQLException {
       var builder = PayoutEntity.PayoutEntityBuilder.aPayoutEntity()
               .withId(rs.getLong("id"))
               .withGatewayPayoutId(rs.getString("gateway_payout_id"))
               .withServiceId(rs.getString("service_id"))
               .withLive(getBooleanWithNullCheck(rs,"live"))
               .withAmount(rs.getLong("amount"))
               .withState(PayoutState.from(rs.getString("state")))
               .withCreatedDate(getZonedDateTime(rs, "created_date").orElse(null))
               .withPaidOutDate(getZonedDateTime(rs, "paid_out_date").orElse(null))
               .withEventCount(rs.getInt("event_count"))
               .withPayoutDetails(rs.getString("payout_details"))
               .withGatewayAccountId(rs.getString("gateway_account_id"));
        return builder.build();
    }

    private Optional<ZonedDateTime> getZonedDateTime(ResultSet rs, String columnLabel) throws SQLException {
        Timestamp timestamp = rs.getTimestamp(columnLabel);

        return Optional.ofNullable(timestamp)
                .map(t -> ZonedDateTime.ofInstant(t.toInstant(), ZoneOffset.UTC));
    }
}
