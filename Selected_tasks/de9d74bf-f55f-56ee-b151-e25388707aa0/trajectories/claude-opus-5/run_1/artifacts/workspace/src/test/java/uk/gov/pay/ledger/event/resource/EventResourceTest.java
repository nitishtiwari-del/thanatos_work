package uk.gov.pay.ledger.event.resource;

import org.junit.jupiter.api.Test;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.boot.test.autoconfigure.web.servlet.WebMvcTest;
import org.springframework.test.context.ContextConfiguration;
import org.springframework.http.MediaType;
import org.springframework.test.context.bean.override.mockito.MockitoBean;
import org.springframework.test.web.servlet.MockMvc;
import uk.gov.pay.ledger.app.LedgerApp;
import uk.gov.pay.ledger.event.dao.EventDao;
import uk.gov.pay.ledger.queue.EventMessageHandler;

import static org.hamcrest.Matchers.containsString;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.get;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.post;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.content;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.status;

@WebMvcTest(EventResource.class)
@ContextConfiguration(classes = LedgerApp.class)
public class EventResourceTest {

    @Autowired
    private MockMvc mockMvc;

    @MockitoBean
    private EventDao eventDao;

    @MockitoBean
    private EventMessageHandler eventMessageHandler;

    @Test
    public void shouldReturn422IfFromAndToDatesNotSuppliedToTickerEndpoint() throws Exception {
        mockMvc.perform(get("/v1/event/ticker"))
                .andExpect(status().isUnprocessableEntity());
    }

    @Test
    public void shouldReturn422IfEventTypeNotSuppliedToWriteEventsEndpoint() throws Exception {
        postEvents("""
                [{"service_id": "service-Id", "resource_type": "agreement", "live": false,
                  "timestamp": "2022-03-29T16:58:49.298765Z", "event_details": {},
                  "resource_external_id": "agreement-Id"}]""")
                .andExpect(status().isUnprocessableEntity())
                .andExpect(content().string(containsString("Field [event_type] cannot be null")));
    }

    @Test
    public void shouldReturn422IfTimestampNotSuppliedToWriteEventsEndpoint() throws Exception {
        postEvents("""
                [{"event_type": "AGREEMENT_CREATED", "service_id": "service-Id",
                  "resource_type": "agreement", "live": false, "event_details": {},
                  "resource_external_id": "agreement-Id"}]""")
                .andExpect(status().isUnprocessableEntity())
                .andExpect(content().string(containsString("Field [timestamp] cannot be null")));
    }

    @Test
    public void shouldReturn422IfResourceExternalIdNotSuppliedToWriteEventsEndpoint() throws Exception {
        postEvents("""
                [{"event_type": "AGREEMENT_CREATED", "service_id": "service-Id",
                  "resource_type": "agreement", "live": false,
                  "timestamp": "2022-03-29T16:58:49.298765Z", "event_details": {}}]""")
                .andExpect(status().isUnprocessableEntity())
                .andExpect(content().string(containsString("Field [resource_external_id] cannot be null")));
    }

    @Test
    public void shouldReturn422IfResourceTypeNotSuppliedToWriteEventsEndpoint() throws Exception {
        postEvents("""
                [{"event_type": "AGREEMENT_CREATED", "service_id": "service-Id", "live": false,
                  "timestamp": "2022-03-29T16:58:49.298765Z", "event_details": {},
                  "resource_external_id": "agreement-Id"}]""")
                .andExpect(status().isUnprocessableEntity())
                .andExpect(content().string(containsString("Field [resource_type] cannot be null")));
    }

    @Test
    public void shouldReturn422AndTwoMessagesIfEventTypeAndTimestampNotSuppliedToWriteEventsEndpoint() throws Exception {
        postEvents("""
                [{"service_id": "service-Id", "resource_type": "agreement", "live": false,
                  "event_details": {}, "resource_external_id": "agreement-Id"}]""")
                .andExpect(status().isUnprocessableEntity())
                .andExpect(content().string(containsString("Field [event_type] cannot be null")))
                .andExpect(content().string(containsString("Field [timestamp] cannot be null")));
    }

    private org.springframework.test.web.servlet.ResultActions postEvents(String body) throws Exception {
        return mockMvc.perform(post("/v1/event").contentType(MediaType.APPLICATION_JSON).content(body));
    }
}
