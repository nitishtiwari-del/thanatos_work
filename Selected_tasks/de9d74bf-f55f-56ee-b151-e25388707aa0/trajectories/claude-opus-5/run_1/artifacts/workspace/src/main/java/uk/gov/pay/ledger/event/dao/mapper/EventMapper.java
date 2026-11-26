package uk.gov.pay.ledger.event.dao.mapper;

import org.springframework.jdbc.core.RowMapper;
import uk.gov.pay.ledger.event.entity.EventEntity;
import uk.gov.pay.ledger.event.model.ResourceType;

import java.sql.ResultSet;
import java.sql.SQLException;
import java.time.ZoneOffset;
import java.time.ZonedDateTime;

import static uk.gov.pay.ledger.util.dao.MapperUtils.getBooleanWithNullCheck;

public class EventMapper implements RowMapper<EventEntity> {

    @Override
    public EventEntity mapRow(ResultSet resultSet, int rowNumber) throws SQLException {
        return new EventEntity(resultSet.getLong("id"),
                resultSet.getString("sqs_message_id"),
                resultSet.getString("service_id"),
                getBooleanWithNullCheck(resultSet, "live"),
                ResourceType.valueOf(resultSet.getString("resource_type_name").toUpperCase()),
                resultSet.getString("resource_external_id"),
                resultSet.getString("parent_resource_external_id"),
                ZonedDateTime.ofInstant(resultSet.getTimestamp("event_date").toInstant(), ZoneOffset.UTC),
                resultSet.getString("event_type"),
                resultSet.getString("event_data"),
                false
        );
    }
}
