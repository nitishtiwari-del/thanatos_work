package uk.gov.pay.ledger.app.config;

import java.net.URI;

public class SqsConfig {

    private final String eventQueueUrl;
    private final String region;
    private final String accessKey;
    private final String secretKey;
    private final int messageMaximumWaitTimeInSeconds;
    private final int messageMaximumBatchSize;
    private final boolean nonStandardServiceEndpoint;
    private final URI endpoint;

    public SqsConfig(boolean nonStandardServiceEndpoint,
                     URI endpoint,
                     String region,
                     String secretKey,
                     String accessKey,
                     String eventQueueUrl,
                     int messageMaximumWaitTimeInSeconds,
                     int messageMaximumBatchSize) {
        this.nonStandardServiceEndpoint = nonStandardServiceEndpoint;
        this.endpoint = endpoint;
        this.region = region;
        this.secretKey = secretKey;
        this.accessKey = accessKey;
        this.eventQueueUrl = eventQueueUrl;
        this.messageMaximumWaitTimeInSeconds = messageMaximumWaitTimeInSeconds;
        this.messageMaximumBatchSize = messageMaximumBatchSize;
    }

    public String getEventQueueUrl() {
        return eventQueueUrl;
    }

    public int getMessageMaximumBatchSize() {
        return messageMaximumBatchSize;
    }

    public int getMessageMaximumWaitTimeInSeconds() {
        return messageMaximumWaitTimeInSeconds;
    }

    public String getSecretKey() {
        return secretKey;
    }

    public String getAccessKey() {
        return accessKey;
    }

    public String getRegion() {
        return region;
    }

    public URI getEndpoint() {
        return endpoint;
    }

    public boolean isNonStandardServiceEndpoint() {
        return nonStandardServiceEndpoint;
    }
}
