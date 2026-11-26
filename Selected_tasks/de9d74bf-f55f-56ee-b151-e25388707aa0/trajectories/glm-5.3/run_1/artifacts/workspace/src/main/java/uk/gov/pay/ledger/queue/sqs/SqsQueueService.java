package uk.gov.pay.ledger.queue.sqs;

import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import software.amazon.awssdk.services.sqs.SqsClient;
import software.amazon.awssdk.services.sqs.model.ChangeMessageVisibilityRequest;
import software.amazon.awssdk.services.sqs.model.ChangeMessageVisibilityResponse;
import software.amazon.awssdk.services.sqs.model.DeleteMessageRequest;
import software.amazon.awssdk.services.sqs.model.DeleteMessageResponse;
import software.amazon.awssdk.services.sqs.model.ReceiveMessageRequest;
import software.amazon.awssdk.services.sqs.model.ReceiveMessageResponse;
import uk.gov.pay.ledger.queue.QueueException;
import uk.gov.pay.ledger.queue.model.QueueMessage;

import java.util.List;
import org.springframework.stereotype.Component;

/**
 * Receives, deletes and defers messages of a queue in Amazon SQS, as the original service's
 * shared queue client does: messages are received in batches with all their message
 * attributes, and failures of the SDK are reported as queue exceptions.
 */
@Component
public class SqsQueueService {

    private static final Logger LOGGER = LoggerFactory.getLogger(SqsQueueService.class);

    private final SqsClient sqsClient;
    private final int messageMaximumWaitTimeInSeconds;
    private final int messageMaximumBatchSize;

    public SqsQueueService(SqsClient sqsClient, int messageMaximumWaitTimeInSeconds, int messageMaximumBatchSize) {
        this.sqsClient = sqsClient;
        this.messageMaximumWaitTimeInSeconds = messageMaximumWaitTimeInSeconds;
        this.messageMaximumBatchSize = messageMaximumBatchSize;
    }

    public List<QueueMessage> receiveMessages(String queueUrl, String messageAttributes) throws QueueException {
        try {
            ReceiveMessageResponse response = sqsClient.receiveMessage(ReceiveMessageRequest.builder()
                    .queueUrl(queueUrl)
                    .messageAttributeNames(messageAttributes)
                    .waitTimeSeconds(messageMaximumWaitTimeInSeconds)
                    .maxNumberOfMessages(messageMaximumBatchSize)
                    .build());
            return QueueMessage.of(response);
        } catch (RuntimeException e) {
            LOGGER.warn("Failed to receive messages from SQS queue - {}", e.getMessage());
            throw new QueueException(e.getMessage());
        }
    }

    public DeleteMessageResponse deleteMessage(String queueUrl, String receiptHandle) throws QueueException {
        try {
            return sqsClient.deleteMessage(DeleteMessageRequest.builder()
                    .queueUrl(queueUrl)
                    .receiptHandle(receiptHandle)
                    .build());
        } catch (RuntimeException e) {
            LOGGER.warn("Failed to delete message from SQS queue - {}", e.getMessage());
            throw new QueueException(e.getMessage());
        }
    }

    public ChangeMessageVisibilityResponse deferMessage(String queueUrl, String receiptHandle, int delayInSeconds)
            throws QueueException {
        try {
            return sqsClient.changeMessageVisibility(ChangeMessageVisibilityRequest.builder()
                    .queueUrl(queueUrl)
                    .receiptHandle(receiptHandle)
                    .visibilityTimeout(delayInSeconds)
                    .build());
        } catch (RuntimeException e) {
            LOGGER.warn("Failed to defer message from SQS queue - {}", e.getMessage());
            throw new QueueException(e.getMessage());
        }
    }
}
