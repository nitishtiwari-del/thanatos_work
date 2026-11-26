package uk.gov.pay.ledger.event.dao;

import org.springframework.jdbc.core.namedparam.MapSqlParameterSource;
import org.springframework.jdbc.core.namedparam.NamedParameterJdbcTemplate;
import org.springframework.jdbc.core.namedparam.SqlParameterSource;
import org.springframework.jdbc.support.GeneratedKeyHolder;
import org.springframework.jdbc.support.KeyHolder;
import org.springframework.stereotype.Repository;
import org.springframework.transaction.annotation.Transactional;
import uk.gov.pay.ledger.event.dao.mapper.EventMapper;
import uk.gov.pay.ledger.event.dao.mapper.EventTickerMapper;
import uk.gov.pay.ledger.event.entity.EventEntity;
import uk.gov.pay.ledger.event.model.EventTicker;
import uk.gov.pay.ledger.util.dao.SqlParameters;

import java.time.ZonedDateTime;
import java.util.List;
import java.util.Optional;
import java.util.Set;

import static uk.gov.pay.ledger.transaction.service.TransactionService.REDACTED_REFERENCE_NUMBER;

@Repository
public class EventDao {

    private static final String GET_BY_ID =
            "SELECT e.id, e.sqs_message_id, e.service_id, e.live, rt.name AS resource_type_name, e.resource_external_id, e.parent_resource_external_id," +
                    " e.event_date, e.event_type, e.event_data" +
                    " FROM event e, resource_type rt WHERE e.id = :eventId AND e.resource_type_id = rt.id";

    private static final String INSERT =
            "INSERT INTO event(sqs_message_id, service_id, live, resource_type_id, resource_external_id, parent_resource_external_id, " +
                    "event_date, event_type, event_data) " +
                    "VALUES (:sqsMessageId, :serviceId, :live, :resourceTypeId, :resourceExternalId, :parentResourceExternalId, " +
                    ":eventDate, :eventType, CAST(:eventData as jsonb))";

    private static final String INSERT_IF_DOES_NOT_EXIST =
            "INSERT INTO event(sqs_message_id, service_id, live, resource_type_id, resource_external_id, parent_resource_external_id, " +
                    "event_date, event_type, event_data) " +
                    "SELECT :sqsMessageId, :serviceId, :live, :resourceTypeId, :resourceExternalId, :parentResourceExternalId, " +
                    "       :eventDate, :eventType, CAST(:eventData as jsonb) " +
                    "WHERE NOT EXISTS ( " +
                    "    SELECT 1 " +
                    "    FROM event " +
                    "    WHERE resource_type_id = :resourceTypeId AND " +
                    "          resource_external_id = :resourceExternalId AND  " +
                    "          event_date = :eventDate AND   " +
                    "          event_type = :eventType) ";

    private static final String GET_EVENTS_BY_RESOURCE_EXTERNAL_ID =
            "SELECT  e.id, e.sqs_message_id, e.service_id, e.live, rt.name AS resource_type_name, e.resource_external_id, " +
                    "e.parent_resource_external_id, e.event_date," +
                    "e.event_type, e.event_data FROM event e, resource_type rt WHERE e.resource_external_id = :resourceExternalId" +
                    " AND e.resource_type_id = rt.id ORDER BY e.event_date DESC";

    private static final String FIND_EVENTS_FOR_EXTERNAL_IDS =
            "SELECT  e.id, e.sqs_message_id, e.service_id, e.live, rt.name AS resource_type_name, e.resource_external_id, " +
                    "          e.parent_resource_external_id, e.event_date," +
                    "          e.event_type, e.event_data FROM event e, resource_type rt" +
                    " WHERE e.resource_external_id in (:externalIds)" +
                    " AND e.resource_type_id = rt.id" +
                    " ORDER BY e.event_date ASC";

    private static final String FIND_EVENTS_TICKER = """
            SELECT
            e.id, e.event_type, e.resource_external_id, e.event_date, t.card_brand, t.amount,
            t.transaction_details->>'wallet' as wallet_type, t.transaction_details->>'authorisation_mode' as authorisation_mode,
            t.transaction_details->>'payment_provider' as payment_provider, t.gateway_account_id, t.source, t.service_id, t.type, t.moto
            FROM
            event e
            LEFT JOIN transaction t
            ON e.resource_external_id = t.external_id
            WHERE (e.event_date between :fromDate AND :toDate)
            %s
            AND t.live
            ORDER BY e.event_date DESC
            """;

    private static final String FILTER_BY_EVENT_TYPES = "AND e.event_type IN (:eventTypes)";

    private static final String REDACT_REFERENCE =
            "UPDATE event SET event_data = jsonb_set(event_data, '{reference}', '\"" + REDACTED_REFERENCE_NUMBER + "\"', false) " +
                    "WHERE resource_external_id = :resourceExternalId";

    private static final String DELETE_EVENTS_FOR_TRANSACTIONS =
            "DELETE from event WHERE resource_external_id IN (:transactionIds)";

    private final NamedParameterJdbcTemplate jdbcTemplate;
    private final ResourceTypeDao resourceTypeDao;

    public EventDao(NamedParameterJdbcTemplate jdbcTemplate, ResourceTypeDao resourceTypeDao) {
        this.jdbcTemplate = jdbcTemplate;
        this.resourceTypeDao = resourceTypeDao;
    }

    public Optional<EventEntity> getById(Long eventId) {
        return jdbcTemplate.query(GET_BY_ID, new MapSqlParameterSource("eventId", eventId), new EventMapper())
                .stream()
                .findFirst();
    }

    public Long insert(EventEntity event, int resourceTypeId) {
        KeyHolder keyHolder = new GeneratedKeyHolder();
        jdbcTemplate.update(INSERT, eventParameters(event, resourceTypeId), keyHolder, new String[]{"id"});
        return keyHolder.getKey().longValue();
    }

    public Optional<Long> insertIfDoesNotExist(EventEntity event, int resourceTypeId) {
        KeyHolder keyHolder = new GeneratedKeyHolder();
        jdbcTemplate.update(INSERT_IF_DOES_NOT_EXIST, eventParameters(event, resourceTypeId), keyHolder,
                new String[]{"id"});
        return keyHolder.getKeyList().isEmpty()
                ? Optional.empty()
                : Optional.of(keyHolder.getKey().longValue());
    }

    @Transactional
    public Long insertEventWithResourceTypeId(EventEntity event) {
        int resourceTypeId = resourceTypeDao.getResourceTypeIdByName(event.getResourceType().name());
        return insert(event, resourceTypeId);
    }

    @Transactional
    public Optional<Long> insertEventIfDoesNotExistWithResourceTypeId(EventEntity event) {
        int resourceTypeId = resourceTypeDao.getResourceTypeIdByName(event.getResourceType().name());
        return insertIfDoesNotExist(event, resourceTypeId);
    }

    public List<EventEntity> getEventsByResourceExternalId(String resourceExternalId) {
        return jdbcTemplate.query(GET_EVENTS_BY_RESOURCE_EXTERNAL_ID,
                new MapSqlParameterSource("resourceExternalId", resourceExternalId), new EventMapper());
    }

    public List<EventEntity> findEventsForExternalIds(Set<String> externalIds) {
        return jdbcTemplate.query(FIND_EVENTS_FOR_EXTERNAL_IDS,
                new MapSqlParameterSource("externalIds", externalIds), new EventMapper());
    }

    public List<EventTicker> findEventsTickerFromDateAndType(ZonedDateTime fromDate, ZonedDateTime toDate,
                                                             boolean filterByType, List<String> eventTypes) {
        MapSqlParameterSource parameters = new MapSqlParameterSource()
                .addValue("fromDate", fromDate.toOffsetDateTime())
                .addValue("toDate", toDate.toOffsetDateTime());
        if (filterByType) {
            parameters.addValue("eventTypes", eventTypes);
        }
        String query = FIND_EVENTS_TICKER.formatted(filterByType ? FILTER_BY_EVENT_TYPES : "");
        return jdbcTemplate.query(query, parameters, new EventTickerMapper());
    }

    public void redactReference(String resourceExternalId) {
        jdbcTemplate.update(REDACT_REFERENCE,
                new MapSqlParameterSource("resourceExternalId", resourceExternalId));
    }

    public int deleteEventsForTransactions(List<String> transactionIds) {
        return jdbcTemplate.update(DELETE_EVENTS_FOR_TRANSACTIONS,
                new MapSqlParameterSource("transactionIds", transactionIds));
    }

    private SqlParameterSource eventParameters(EventEntity event, int resourceTypeId) {
        return new MapSqlParameterSource()
                .addValue("sqsMessageId", event.getSqsMessageId())
                .addValue("serviceId", event.getServiceId())
                .addValue("live", event.getLive())
                .addValue("resourceTypeId", resourceTypeId)
                .addValue("resourceExternalId", event.getResourceExternalId())
                .addValue("parentResourceExternalId", event.getParentResourceExternalId())
                .addValue("eventDate", SqlParameters.databaseValue(event.getEventDate()))
                .addValue("eventType", event.getEventType())
                .addValue("eventData", event.getEventData());
    }
}
