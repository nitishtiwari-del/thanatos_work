package uk.gov.pay.ledger.pact.event;

import au.com.dius.pact.consumer.MessagePactBuilder;
import au.com.dius.pact.consumer.junit5.PactConsumerTestExt;
import au.com.dius.pact.consumer.junit5.PactTestFor;
import au.com.dius.pact.consumer.junit5.ProviderType;
import au.com.dius.pact.core.model.messaging.Message;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.extension.ExtendWith;
import org.junit.jupiter.api.extension.RegisterExtension;
import au.com.dius.pact.core.model.annotations.Pact;
import au.com.dius.pact.core.model.messaging.MessagePact;
import com.google.gson.Gson;
import software.amazon.awssdk.services.sqs.model.SendMessageRequest;
import uk.gov.pay.ledger.payout.dao.PayoutDao;
import uk.gov.pay.ledger.payout.entity.PayoutEntity;
import uk.gov.pay.ledger.rule.AppWithPostgresAndSqsRule;
import uk.gov.pay.ledger.rule.SqsTestDocker;
import uk.gov.pay.ledger.util.fixture.QueuePayoutEventFixture;

import java.time.ZonedDateTime;
import java.util.HashMap;
import java.util.List;
import java.util.Map;
import java.util.Optional;
import java.util.concurrent.TimeUnit;

import static uk.gov.pay.ledger.extension.ConfigOverride.config;
import static org.awaitility.Awaitility.await;
import static org.hamcrest.CoreMatchers.is;
import static org.hamcrest.MatcherAssert.assertThat;
import static uk.gov.pay.ledger.payout.state.PayoutState.IN_TRANSIT;

@ExtendWith(PactConsumerTestExt.class)
@PactTestFor(providerName = "connector", providerType = ProviderType.ASYNCH)
public class PayoutCreatedEventQueueConsumerIT {
    @RegisterExtension
    public static AppWithPostgresAndSqsRule appRule = new AppWithPostgresAndSqsRule(
            config("queueMessageReceiverConfig.backgroundProcessingEnabled", "true")
    );

    private String gatewayPayoutId = "po_1234567890";
    private ZonedDateTime eventDate = ZonedDateTime.parse("2020-05-13T18:45:00.000000Z");

    @Pact(provider = "connector", consumer = "ledger")
    public MessagePact createPayoutCreatedEventPact(MessagePactBuilder builder) {
        QueuePayoutEventFixture payoutEventFixture = QueuePayoutEventFixture.aQueuePayoutEventFixture()
                .withResourceExternalId("po_1234567890")
                .withEventDate(eventDate)
                .withDefaultEventDataForEventType("PAYOUT_CREATED");

        Map<String, String> metadata = new HashMap<>();
        metadata.put("contentType", "application/json");

        return builder
                .expectsToReceive("a payout created message")
                .withMetadata(metadata)
                .withContent(payoutEventFixture.getAsPact())
                .toPact();
    }

    @Test
    public void test(List<Message> messages) {
        SendMessageRequest messageRequest = SendMessageRequest.builder()
                .queueUrl(SqsTestDocker.getQueueUrl("event-queue"))
                .messageBody(messages.get(0).contentsAsString())
                .build();
        appRule.getSqsClient().sendMessage(messageRequest);

        PayoutDao payoutDao = new PayoutDao(appRule.getJdbcTemplate());

        await().atMost(1, TimeUnit.SECONDS).until(
                () -> payoutDao.findByGatewayPayoutId(gatewayPayoutId).isPresent()
        );

        Optional<PayoutEntity> payoutEntity = payoutDao.findByGatewayPayoutId(gatewayPayoutId);
        assertThat(payoutEntity.isPresent(), is(true));
        assertThat(payoutEntity.get().getCreatedDate().toString(), is("2020-05-13T18:45Z"));
        assertThat(payoutEntity.get().getGatewayPayoutId(), is(gatewayPayoutId));
        assertThat(payoutEntity.get().getGatewayAccountId(), is("123456789"));
        assertThat(payoutEntity.get().getAmount(), is(1000L));
        assertThat(payoutEntity.get().getState(), is(IN_TRANSIT));

        Map<String, Object> payoutDetails = new Gson().fromJson(payoutEntity.get().getPayoutDetails(), Map.class);

        assertThat(payoutDetails.get("estimated_arrival_date_in_bank"), is("2020-05-13T18:45:33.000000Z"));
        assertThat(payoutDetails.get("gateway_status"), is("pending"));
        assertThat(payoutDetails.get("destination_type"), is("bank_account"));
        assertThat(payoutDetails.get("statement_descriptor"), is("SERVICE NAME"));
    }

}
