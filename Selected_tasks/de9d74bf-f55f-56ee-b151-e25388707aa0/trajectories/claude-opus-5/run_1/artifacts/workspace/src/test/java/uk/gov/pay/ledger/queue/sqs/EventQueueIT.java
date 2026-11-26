package uk.gov.pay.ledger.queue.sqs;

import org.junit.jupiter.api.Test;
import org.springframework.beans.factory.annotation.Autowired;
import uk.gov.pay.ledger.event.entity.EventEntity;
import uk.gov.pay.ledger.queue.EventMessage;
import uk.gov.pay.ledger.queue.EventQueue;
import uk.gov.pay.ledger.queue.QueueException;
import uk.gov.pay.ledger.support.IntegrationTest;

import java.util.List;

import static org.hamcrest.MatcherAssert.assertThat;
import static org.hamcrest.Matchers.hasSize;
import static org.hamcrest.Matchers.is;
import static uk.gov.pay.ledger.util.fixture.QueuePaymentEventFixture.aQueuePaymentEventFixture;

public class EventQueueIT extends IntegrationTest {

    @Autowired
    private EventQueue eventQueue;

    @Test
    public void shouldGetEventMessageFromTheQueue() throws QueueException {
        EventEntity event = aQueuePaymentEventFixture()
                .insert(sqsClient)
                .toEntity();

        List<EventMessage> messages = eventQueue.retrieveEvents();

        assertThat(messages, hasSize(1));
        assertThat(messages.get(0).getEvent().getResourceExternalId(), is(event.getResourceExternalId()));
        assertThat(messages.get(0).getEvent().getEventType(), is(event.getEventType()));
        assertThat(messages.get(0).getQueueMessageId().isPresent(), is(true));
    }

    @Test
    public void shouldDeleteAMessageThatHasBeenProcessed() throws QueueException {
        aQueuePaymentEventFixture().insert(sqsClient);

        EventMessage message = eventQueue.retrieveEvents().get(0);
        eventQueue.markMessageAsProcessed(message);

        assertThat(fakeSqsClient().getDeletedReceiptHandles(),
                is(List.of(message.getQueueMessageReceiptHandle().get())));
    }

    @Test
    public void shouldMakeAMessageVisibleAgainAfterTheRetryDelay() throws QueueException {
        aQueuePaymentEventFixture().insert(sqsClient);

        eventQueue.scheduleMessageForRetry(eventQueue.retrieveEvents().get(0));

        assertThat(fakeSqsClient().getVisibilityTimeouts(), is(List.of(900)));
    }
}
