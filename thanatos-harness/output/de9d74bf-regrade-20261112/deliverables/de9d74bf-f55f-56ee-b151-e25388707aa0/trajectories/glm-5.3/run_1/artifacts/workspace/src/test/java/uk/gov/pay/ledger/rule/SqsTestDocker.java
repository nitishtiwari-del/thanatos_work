package uk.gov.pay.ledger.rule;

import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import software.amazon.awssdk.auth.credentials.AwsBasicCredentials;
import software.amazon.awssdk.auth.credentials.StaticCredentialsProvider;
import software.amazon.awssdk.regions.Region;
import software.amazon.awssdk.services.sqs.SqsClient;
import software.amazon.awssdk.services.sqs.model.CreateQueueRequest;

import java.net.URI;
import java.util.List;

/**
 * The in-process stand-in for Amazon SQS the tests publish their events to: a queue of every
 * name the tests create, served over the AWS JSON protocol, as the shared queue of a local
 * Amazon SQS service is in the original service's build.
 */
public class SqsTestDocker {
    private static final Logger logger = LoggerFactory.getLogger(SqsTestDocker.class);

    private static SqsStandIn standIn;

    public static synchronized SqsClient initialise(List<String> queueNames) {
        try {
            createContainer();
            return createQueues(queueNames);
        } catch (Exception e) {
            logger.error("Exception initialising SQS stand-in - {}", e.getMessage());
            throw new RuntimeException(e);
        }
    }

    private static void createContainer() {
        if (standIn == null) {
            logger.info("Creating SQS stand-in");
            standIn = SqsStandIn.start();
        }
    }

    public static synchronized void stopContainer() {
        if (standIn != null) {
            standIn.stop();
            standIn = null;
        }
    }

    private static SqsClient createQueues(List<String> queueNames) {
        SqsClient amazonSQS = getSqsClient();

        queueNames.forEach(queueName -> {
            CreateQueueRequest createQueueRequest = CreateQueueRequest.builder()
                    .queueName(queueName)
                    .build();

            amazonSQS.createQueue(createQueueRequest);
        });

        return amazonSQS;
    }

    public static String getQueueUrl(String queueName) {
        return getEndpoint() + "/queue/" + queueName;
    }

    public static String getEndpoint() {
        return standIn.endpoint();
    }

    private static SqsClient getSqsClient() {
        // random credentials required by AWS SDK to build SQS client
        AwsBasicCredentials awsCreds = AwsBasicCredentials.create("x", "x");

        return SqsClient.builder()
                .credentialsProvider(StaticCredentialsProvider.create(awsCreds))
                .endpointOverride(URI.create(getEndpoint()))
                .region(Region.of("region-1"))
                .build();
    }
}

