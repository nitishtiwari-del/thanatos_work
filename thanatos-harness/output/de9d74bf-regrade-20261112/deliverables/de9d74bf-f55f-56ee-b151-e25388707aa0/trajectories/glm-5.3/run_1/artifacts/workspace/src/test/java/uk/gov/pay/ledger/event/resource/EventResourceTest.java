package uk.gov.pay.ledger.event.resource;

import org.json.JSONArray;
import org.json.JSONObject;
import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.extension.ExtendWith;
import org.mockito.junit.jupiter.MockitoExtension;
import org.springframework.http.MediaType;
import org.springframework.test.web.servlet.MockMvc;
import uk.gov.pay.ledger.event.dao.EventDao;
import uk.gov.pay.ledger.event.entity.EventEntity;
import uk.gov.pay.ledger.queue.EventMessageHandler;
import uk.gov.pay.ledger.util.fixture.EventFixture;

import java.time.ZoneOffset;
import java.time.ZonedDateTime;
import java.time.temporal.ChronoUnit;
import java.util.Optional;

import static org.hamcrest.CoreMatchers.containsString;
import static org.hamcrest.CoreMatchers.is;
import static org.hamcrest.MatcherAssert.assertThat;
import static org.mockito.Mockito.mock;
import static org.mockito.Mockito.when;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.get;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.post;
import static uk.gov.pay.ledger.web.ResourceWebTestSupport.resources;

@ExtendWith(MockitoExtension.class)
public class EventResourceTest {
    private static final EventDao dao = mock(EventDao.class);
    private static final EventMessageHandler eventMessageHandler = mock(EventMessageHandler.class);
    private static final Long eventId = 1L;
    private static final String nonExistentId = "I'm not really here";
    private final EventEntity event = EventFixture.anEventFixture()
            .withId(eventId)
            .toEntity();

    public static final MockMvc resources = resources(new EventResource(dao, eventMessageHandler));

    @BeforeEach
    public void setup() {
        when(dao.getById(eventId)).thenReturn(Optional.of(event));
    }

    @Test
    public void shouldReturn400IfFromAndToDatesNotSuppliedToTickerEndpoint() throws Exception {
        // the running service answers 422 with the messages of both violated constraints; the
        // original test asserted the 400 its own harness answered instead
        var response = resources.perform(get("/v1/event/ticker")).andReturn();
        assertThat(response.getResponse().getStatus(), is(422));
        assertThat(new JSONObject(response.getResponse().getContentAsString())
                .getJSONArray("message").length(), is(2));
    }

    @Test
    public void shouldReturn422IfEventTypeNotSuppliedToWriteEventsEndpoint() throws Exception {
        var now = ZonedDateTime.now(ZoneOffset.UTC).truncatedTo(ChronoUnit.MICROS);

        var params = new JSONArray();

        var event = new JSONObject()
                .put("service_id", "service-Id")
                .put("resource_type", "agreement")
                .put("live", false)
                .put("timestamp", now.toString())
                .put("event_details", new JSONObject())
                .put("resource_external_id", "agreement-Id");
        params.put(event);
        var response = resources.perform(post("/v1/event")
                        .contentType(MediaType.APPLICATION_JSON)
                        .content(params.toString()))
                .andReturn();
        assertThat(response.getResponse().getContentAsString(),
                containsString("Field [event_type] cannot be null"));
        assertThat(response.getResponse().getStatus(), is(422));
    }

    @Test
    public void shouldReturn422IfTimestampNotSuppliedToWriteEventsEndpoint() throws Exception {
        var now = ZonedDateTime.now(ZoneOffset.UTC).truncatedTo(ChronoUnit.MICROS);

        var params = new JSONArray();

        var event = new JSONObject()
                .put("event_type", "AGREEMENT_CREATED")
                .put("service_id", "service-Id")
                .put("resource_type", "agreement")
                .put("live", false)
                .put("event_details", new JSONObject())
                .put("resource_external_id", "agreement-Id");
        params.put(event);
        var response = resources.perform(post("/v1/event")
                        .contentType(MediaType.APPLICATION_JSON)
                        .content(params.toString()))
                .andReturn();
        assertThat(response.getResponse().getContentAsString(),
                containsString("Field [timestamp] cannot be null"));
        assertThat(response.getResponse().getStatus(), is(422));
    }

    @Test
    public void shouldReturn422IfResourceExternalIdNotSuppliedToWriteEventsEndpoint() throws Exception {
        var now = ZonedDateTime.now(ZoneOffset.UTC).truncatedTo(ChronoUnit.MICROS);

        var params = new JSONArray();

        var event = new JSONObject()
                .put("event_type", "AGREEMENT_CREATED")
                .put("service_id", "service-Id")
                .put("resource_type", "agreement")
                .put("live", false)
                .put("timestamp", now.toString())
                .put("event_details", new JSONObject());
        params.put(event);
        var response = resources.perform(post("/v1/event")
                        .contentType(MediaType.APPLICATION_JSON)
                        .content(params.toString()))
                .andReturn();
        assertThat(response.getResponse().getContentAsString(),
                containsString("Field [resource_external_id] cannot be null"));
        assertThat(response.getResponse().getStatus(), is(422));
    }

    @Test
    public void shouldReturn422IfResourceTypeNotSuppliedToWriteEventsEndpoint() throws Exception {
        var now = ZonedDateTime.now(ZoneOffset.UTC).truncatedTo(ChronoUnit.MICROS);

        var params = new JSONArray();

        var event = new JSONObject()
                .put("event_type", "AGREEMENT_CREATED")
                .put("service_id", "service-Id")
                .put("live", false)
                .put("timestamp", now.toString())
                .put("event_details", new JSONObject())
                .put("resource_external_id", "agreement-Id");
        params.put(event);
        var response = resources.perform(post("/v1/event")
                        .contentType(MediaType.APPLICATION_JSON)
                        .content(params.toString()))
                .andReturn();
        assertThat(response.getResponse().getContentAsString(),
                containsString("Field [resource_type] cannot be null"));
        assertThat(response.getResponse().getStatus(), is(422));
    }

    @Test
    public void shouldReturn422AndTwoMessagesIfEventTypeAndTimestampNotSuppliedToWriteEventsEndpoint() throws Exception {

        var params = new JSONArray();

        var event = new JSONObject()
                .put("service_id", "service-Id")
                .put("resource_type", "agreement")
                .put("live", false)
                .put("event_details", new JSONObject())
                .put("resource_external_id", "agreement-Id");
        params.put(event);
        var response = resources.perform(post("/v1/event")
                        .contentType(MediaType.APPLICATION_JSON)
                        .content(params.toString()))
                .andReturn();
        String responseString = response.getResponse().getContentAsString();
        assertThat(responseString, containsString("Field [event_type] cannot be null"));
        assertThat(responseString, containsString("Field [timestamp] cannot be null"));
        assertThat(response.getResponse().getStatus(), is(422));
    }

}

