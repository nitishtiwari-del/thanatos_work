package uk.gov.pay.ledger.queue.sqs;

import software.amazon.awssdk.services.sqs.model.Message;
import software.amazon.awssdk.services.sqs.model.ReceiveMessageResponse;

import java.util.List;
import java.util.stream.Collectors;

public class QueueMessage {

    private final String messageId;
    private final String receiptHandle;
    private final String messageBody;

    private QueueMessage(String messageId, String receiptHandle, String messageBody) {
        this.messageId = messageId;
        this.receiptHandle = receiptHandle;
        this.messageBody = messageBody;
    }

    public static List<QueueMessage> of(ReceiveMessageResponse receiveMessageResponse) {
        return receiveMessageResponse.messages()
                .stream()
                .map(QueueMessage::of)
                .collect(Collectors.toList());
    }

    public static QueueMessage of(Message message) {
        return new QueueMessage(message.messageId(), message.receiptHandle(), message.body());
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
