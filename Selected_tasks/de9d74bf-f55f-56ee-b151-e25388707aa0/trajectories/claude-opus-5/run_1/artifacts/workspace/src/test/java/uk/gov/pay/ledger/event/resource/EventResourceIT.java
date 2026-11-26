package uk.gov.pay.ledger.event.resource;

import org.json.JSONArray;
import org.json.JSONObject;
import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.Test;
import uk.gov.pay.ledger.event.entity.EventEntity;
import uk.gov.pay.ledger.support.IntegrationTest;

import org.springframework.http.HttpStatus;

import java.util.List;

import static io.restassured.RestAssured.given;
import static io.restassured.http.ContentType.JSON;
import static org.hamcrest.Matchers.contains;
import static org.hamcrest.CoreMatchers.is;
import static uk.gov.pay.ledger.event.model.SalientEventType.CANCELLED_BY_EXPIRATION;
import static uk.gov.pay.ledger.event.model.SalientEventType.PAYMENT_CREATED;
import static uk.gov.pay.ledger.event.model.SalientEventType.USER_APPROVED_FOR_CAPTURE;
import static uk.gov.pay.ledger.util.fixture.EventFixture.anEventFixture;
import static uk.gov.pay.ledger.util.fixture.TransactionFixture.aTransactionFixture;
import static org.hamcrest.MatcherAssert.assertThat;

public class EventResourceIT extends IntegrationTest {




    @BeforeEach
    public void setUp() throws Exception {
        databaseTestHelper.truncateAllData();
    }

    @Test
    void shouldWriteEvent() throws Exception {
        var params = new JSONArray();

        var event = new JSONObject()
                .put("event_type", "PAYMENT_CREATED")
                .put("service_id", "a-service-id")
                .put("resource_type", "payment")
                .put("live", false)
                .put("timestamp", "2022-03-23T22:08:02.123456Z")
                .put("event_details", new JSONObject())
                .put("resource_external_id", "a-valid-external-id");
        params.put(event);

        given().port(port)
                .contentType(JSON)
                .body(params.toString())
                .post("/v1/event")
                .then()
                .statusCode(HttpStatus.ACCEPTED.value());

        var results = databaseTestHelper.getEventsByExternalId("a-valid-external-id");
        assertThat(results.size(), is(1));
    }

    @Test
    void shouldWriteNoEventsIfAnyFail() throws Exception {
        var params = new JSONArray();

        var aValidEvent = new JSONObject()
                .put("event_type", "PAYMENT_CREATED")
                .put("service_id", "a-service-id")
                .put("resource_type", "payment")
                .put("live", false)
                .put("timestamp", "2022-03-23T22:08:02.123456Z")
                .put("event_details", new JSONObject())
                .put("resource_external_id", "a-valid-external-id");
        var anInvalidEventMissingResourceId = new JSONObject()
                .put("event_type", "PAYMENT_UPDATED")
                .put("service_id", "a-service-id")
                .put("resource_type", "payment")
                .put("live", false)
                .put("timestamp", "2022-03-23T23:08:02.123456Z")
                .put("event_details", new JSONObject());
        params.put(aValidEvent);
        params.put(anInvalidEventMissingResourceId);

        given().port(port)
                .contentType(JSON)
                .body(params.toString())
                .post("/v1/event")
                .then()
                .statusCode(422)
                .body("message", contains("Field [resource_external_id] cannot be null"));

        // assert no events are persisted
        var eventsResult = databaseTestHelper.getEventsByExternalId("a-valid-external-id");
        assertThat(eventsResult.size(), is(0));

        // assert no projections persisted
        var transactionsResult = databaseTestHelper.getAllTransactions();
        assertThat(transactionsResult.size(), is(0));
    }

    @Test
    void shouldGetEventTickerOfSearchedTimeFrame() throws Exception {
        aTransactionFixture()
                .withExternalId("an-external-id")
                .withLive(true)
                .insert(jdbcTemplate)
                .toEntity();

        EventEntity event = anEventFixture()
                .withResourceExternalId("an-external-id")
                .insert(jdbcTemplate)
                .toEntity();

        anEventFixture()
                .withResourceExternalId("an-external-id")
                .withEventDate(event.getEventDate().minusHours(1))
                .insert(jdbcTemplate)
                .toEntity();

        anEventFixture()
                .withResourceExternalId("an-external-id")
                .withEventDate(event.getEventDate().plusHours(1))
                .insert(jdbcTemplate)
                .toEntity();

        given().port(port)
                .contentType(JSON)
                .queryParam("from_date", event.getEventDate().minusMinutes(1).toString())
                .queryParam("to_date", event.getEventDate().plusMinutes(1).toString())
                .get("/v1/event/ticker")
                .then()
                .statusCode(HttpStatus.OK.value())
                .contentType(JSON)
                .body("[0].resource_external_id", is("an-external-id"))
                .body("[0].event_type", is("PAYMENT_CREATED"))
                .body("size()", is(1));
    }

    @Test
    void shouldGetEventTickerOfSearchedType() throws Exception {
        aTransactionFixture()
                .withExternalId("an-external-id")
                .withLive(true)
                .insert(jdbcTemplate)
                .toEntity();

        EventEntity event = anEventFixture()
                .withResourceExternalId("an-external-id")
                .withEventType(PAYMENT_CREATED.name())
                .insert(jdbcTemplate)
                .toEntity();

        anEventFixture()
                .withResourceExternalId("an-external-id")
                .withEventType(CANCELLED_BY_EXPIRATION.name())
                .insert(jdbcTemplate)
                .toEntity();

        anEventFixture()
                .withResourceExternalId("an-external-id")
                .withEventType(USER_APPROVED_FOR_CAPTURE.name())
                .insert(jdbcTemplate)
                .toEntity();

        given().port(port)
                .contentType(JSON)
                .queryParam("from_date", event.getEventDate().minusMinutes(1).toString())
                .queryParam("to_date", event.getEventDate().plusMinutes(1).toString())
                .queryParam("event_types", List.of(PAYMENT_CREATED.name(), CANCELLED_BY_EXPIRATION.name()))
                .get("/v1/event/ticker")
                .then()
                .statusCode(HttpStatus.OK.value())
                .contentType(JSON)
                .body("size()", is(2));
    }
}
