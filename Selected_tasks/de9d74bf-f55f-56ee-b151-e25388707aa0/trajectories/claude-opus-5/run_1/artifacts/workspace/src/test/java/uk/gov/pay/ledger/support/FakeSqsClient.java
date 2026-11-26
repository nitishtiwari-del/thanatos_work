package uk.gov.pay.ledger.support;

import software.amazon.awssdk.services.sqs.SqsClient;
import software.amazon.awssdk.services.sqs.model.ChangeMessageVisibilityRequest;
import software.amazon.awssdk.services.sqs.model.ChangeMessageVisibilityResponse;
import software.amazon.awssdk.services.sqs.model.DeleteMessageRequest;
import software.amazon.awssdk.services.sqs.model.DeleteMessageResponse;
import software.amazon.awssdk.services.sqs.model.GetQueueAttributesRequest;
import software.amazon.awssdk.services.sqs.model.GetQueueAttributesResponse;
import software.amazon.awssdk.services.sqs.model.Message;
import software.amazon.awssdk.services.sqs.model.QueueAttributeName;
import software.amazon.awssdk.services.sqs.model.ReceiveMessageRequest;
import software.amazon.awssdk.services.sqs.model.ReceiveMessageResponse;
import software.amazon.awssdk.services.sqs.model.SendMessageRequest;
import software.amazon.awssdk.services.sqs.model.SendMessageResponse;

import java.util.ArrayList;
import java.util.List;
import java.util.Map;
import java.util.UUID;
import java.util.concurrent.ConcurrentLinkedQueue;
import java.util.stream.Collectors;

/**
 * An in-process stand-in for Amazon SQS: it keeps the messages sent to a queue in memory and remembers
 * which of them the service deleted and which it made visible again.
 */
public class FakeSqsClient implements SqsClient {

    public static final String EVENT_QUEUE_URL = "http://sqs.test/queue/event-queue";

    private final ConcurrentLinkedQueue<Message> messages = new ConcurrentLinkedQueue<>();
    private final List<String> deletedReceiptHandles = new ArrayList<>();
    private final List<ChangeMessageVisibilityRequest> visibilityChanges = new ArrayList<>();

    @Override
    public SendMessageResponse sendMessage(SendMessageRequest request) {
        String messageId = UUID.randomUUID().toString();
        messages.add(Message.builder()
                .messageId(messageId)
                .receiptHandle("receipt-" + messageId)
                .body(request.messageBody())
                .build());
        return SendMessageResponse.builder().messageId(messageId).build();
    }

    @Override
    public ReceiveMessageResponse receiveMessage(ReceiveMessageRequest request) {
        List<Message> received = new ArrayList<>();
        Message message;
        while (received.size() < request.maxNumberOfMessages() && (message = messages.poll()) != null) {
            received.add(message);
        }
        return ReceiveMessageResponse.builder().messages(received).build();
    }

    @Override
    public DeleteMessageResponse deleteMessage(DeleteMessageRequest request) {
        synchronized (deletedReceiptHandles) {
            deletedReceiptHandles.add(request.receiptHandle());
        }
        return DeleteMessageResponse.builder().build();
    }

    @Override
    public ChangeMessageVisibilityResponse changeMessageVisibility(ChangeMessageVisibilityRequest request) {
        synchronized (visibilityChanges) {
            visibilityChanges.add(request);
        }
        return ChangeMessageVisibilityResponse.builder().build();
    }

    @Override
    public GetQueueAttributesResponse getQueueAttributes(GetQueueAttributesRequest request) {
        return GetQueueAttributesResponse.builder()
                .attributes(Map.of(QueueAttributeName.APPROXIMATE_NUMBER_OF_MESSAGES,
                        String.valueOf(messages.size())))
                .build();
    }

    public List<String> getDeletedReceiptHandles() {
        synchronized (deletedReceiptHandles) {
            return List.copyOf(deletedReceiptHandles);
        }
    }

    public List<Integer> getVisibilityTimeouts() {
        synchronized (visibilityChanges) {
            return visibilityChanges.stream()
                    .map(ChangeMessageVisibilityRequest::visibilityTimeout)
                    .collect(Collectors.toList());
        }
    }

    public void clear() {
        messages.clear();
        synchronized (deletedReceiptHandles) {
            deletedReceiptHandles.clear();
        }
        synchronized (visibilityChanges) {
            visibilityChanges.clear();
        }
    }

    @Override
    public String serviceName() {
        return SERVICE_NAME;
    }

    @Override
    public void close() {
    }
}
