package uk.gov.pay.ledger.queue.sqs;

import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.stereotype.Component;
import software.amazon.awssdk.awscore.exception.AwsServiceException;
import software.amazon.awssdk.services.sqs.SqsClient;
import software.amazon.awssdk.services.sqs.model.ChangeMessageVisibilityRequest;
import software.amazon.awssdk.services.sqs.model.ChangeMessageVisibilityResponse;
import software.amazon.awssdk.services.sqs.model.DeleteMessageRequest;
import software.amazon.awssdk.services.sqs.model.DeleteMessageResponse;
import software.amazon.awssdk.services.sqs.model.ReceiveMessageRequest;
import software.amazon.awssdk.services.sqs.model.ReceiveMessageResponse;
import software.amazon.awssdk.services.sqs.model.SqsException;
import uk.gov.pay.ledger.app.LedgerConfig;
import uk.gov.pay.ledger.queue.QueueException;

import java.util.List;

import static java.lang.String.format;

/**
 * Reads and acknowledges messages of an Amazon SQS queue.
 */
@Component
public class SqsQueueService {

    private static final Logger LOGGER = LoggerFactory.getLogger(SqsQueueService.class);

    private final SqsClient sqsClient;
    private final int messageMaximumWaitTimeInSeconds;
    private final int messageMaximumBatchSize;

    public SqsQueueService(SqsClient sqsClient, LedgerConfig ledgerConfig) {
        this.sqsClient = sqsClient;
        this.messageMaximumWaitTimeInSeconds = ledgerConfig.getSqsConfig().getMessageMaximumWaitTimeInSeconds();
        this.messageMaximumBatchSize = ledgerConfig.getSqsConfig().getMessageMaximumBatchSize();
    }

    public List<QueueMessage> receiveMessages(String queueUrl, String messageAttributeName) throws QueueException {
        ReceiveMessageRequest receiveMessageRequest = ReceiveMessageRequest.builder()
                .queueUrl(queueUrl)
                .messageAttributeNames(messageAttributeName)
                .waitTimeSeconds(messageMaximumWaitTimeInSeconds)
                .maxNumberOfMessages(messageMaximumBatchSize)
                .build();

        try {
            ReceiveMessageResponse receiveMessageResult = sqsClient.receiveMessage(receiveMessageRequest);
            return QueueMessage.of(receiveMessageResult);
        } catch (SqsException | UnsupportedOperationException e) {
            LOGGER.error("Failed to receive messages from SQS queue - {}", e.getMessage());
            throw new QueueException(e.getMessage());
        }
    }

    public DeleteMessageResponse deleteMessage(String queueUrl, String receiptHandle) throws QueueException {
        DeleteMessageRequest deleteMessageRequest = DeleteMessageRequest.builder()
                .queueUrl(queueUrl)
                .receiptHandle(receiptHandle)
                .build();

        try {
            return sqsClient.deleteMessage(deleteMessageRequest);
        } catch (SqsException | UnsupportedOperationException e) {
            LOGGER.error("Failed to delete message from SQS queue - {}", e.getMessage());
            throw new QueueException(e.getMessage());
        } catch (AwsServiceException e) {
            LOGGER.error("Failed to delete message from SQS queue - [errorMessage={}] [awsErrorCode={}]",
                    e.getMessage(), e.awsErrorDetails().errorCode());
            throw new QueueException(format("%s [%s]", e.getMessage(), e.awsErrorDetails().errorCode()));
        }
    }

    public ChangeMessageVisibilityResponse deferMessage(String queueUrl, String receiptHandle,
                                                        int timeoutInSeconds) throws QueueException {
        ChangeMessageVisibilityRequest changeMessageVisibilityRequest = ChangeMessageVisibilityRequest.builder()
                .queueUrl(queueUrl)
                .receiptHandle(receiptHandle)
                .visibilityTimeout(timeoutInSeconds)
                .build();

        try {
            return sqsClient.changeMessageVisibility(changeMessageVisibilityRequest);
        } catch (SqsException | UnsupportedOperationException e) {
            LOGGER.error("Failed to defer message from SQS queue - {}", e.getMessage());
            throw new QueueException(e.getMessage());
        }
    }
}
