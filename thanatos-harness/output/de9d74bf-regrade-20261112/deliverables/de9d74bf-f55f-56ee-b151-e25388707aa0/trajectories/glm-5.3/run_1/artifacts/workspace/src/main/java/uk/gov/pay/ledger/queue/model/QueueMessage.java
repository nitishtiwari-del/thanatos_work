package uk.gov.pay.ledger.queue.model;

import software.amazon.awssdk.services.sqs.model.ReceiveMessageResponse;

import java.util.List;

/**
 * A message taken from the payment event queue, as the original service's shared queue client
 * models it.
 */
public class QueueMessage {

    private final String messageId;
    private final String receiptHandle;
    private final String messageBody;

    private QueueMessage(String messageId, String receiptHandle, String messageBody) {
        this.messageId = messageId;
        this.receiptHandle = receiptHandle;
        this.messageBody = messageBody;
    }

    public static List<QueueMessage> of(ReceiveMessageResponse response) {
        return response.messages().stream()
                .map(message -> new QueueMessage(message.messageId(), message.receiptHandle(), message.body()))
                .toList();
    }

    public String getMessageId() {
        return messageId;
    }

    public String getReceiptHandle() {
        return receiptHandle;
    }

    public String getMessageBody() {
        return messageBody;
    }
}
