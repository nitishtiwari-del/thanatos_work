package uk.gov.pay.ledger.util.fixture;

import software.amazon.awssdk.services.sqs.SqsClient;
import software.amazon.awssdk.services.sqs.model.SendMessageRequest;
import software.amazon.awssdk.services.sqs.model.SendMessageResponse;
import uk.gov.pay.ledger.event.model.ResourceType;
import uk.gov.pay.ledger.support.FakeSqsClient;

import java.time.ZonedDateTime;

public class QueueEventFixtureUtil {

    public static String insert(SqsClient sqsClient, String eventType, ZonedDateTime eventDate, String serviceId, Boolean live, String resourceExternalId,
                                String parentResourceExternalId, ResourceType resourceType, String eventData) {
        String messageBody = String.format("{" +
                        "\"timestamp\": \"%s\"," +
                        "\"resource_external_id\": \"%s\"," +
                        "\"service_id\": \"%s\"," +
                        "\"live\": \"%s\"," +
                        (parentResourceExternalId == null || parentResourceExternalId.isEmpty() ? "%s" : "\"parent_resource_external_id\": \"%s\",") +
                        "\"event_type\":\"%s\"," +
                        "\"resource_type\": \"%s\"," +
                        "\"event_details\": %s" +
                        "}",
                eventDate.toString(),
                resourceExternalId,
                serviceId,
                live,
                parentResourceExternalId == null ? "" : parentResourceExternalId,
                eventType,
                resourceType.toString().toLowerCase(),
                eventData
        );

        SendMessageRequest messageRequest = SendMessageRequest.builder()
                .queueUrl(FakeSqsClient.EVENT_QUEUE_URL)
                .messageBody(messageBody)
                .build();
        SendMessageResponse result = sqsClient.sendMessage(messageRequest);
        return result.messageId();
    }
}
