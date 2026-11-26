package uk.gov.pay.ledger.app.config;

import jakarta.validation.constraints.Max;
import jakarta.validation.constraints.NotNull;

public class SqsConfig {

    @NotNull
    private String eventQueueUrl;

    @NotNull
    private String region;
    private String accessKey;
    private String secretKey;

    @Max(20)
    private int messageMaximumWaitTimeInSeconds;
    @Max(10)
    private int messageMaximumBatchSize;

    private boolean nonStandardServiceEndpoint;
    private String endpoint;

    public String getEventQueueUrl() {
        return eventQueueUrl;
    }

    public void setEventQueueUrl(String eventQueueUrl) {
        this.eventQueueUrl = eventQueueUrl;
    }

    public int getMessageMaximumBatchSize() {
        return messageMaximumBatchSize;
    }

    public void setMessageMaximumBatchSize(int messageMaximumBatchSize) {
        this.messageMaximumBatchSize = messageMaximumBatchSize;
    }

    public int getMessageMaximumWaitTimeInSeconds() {
        return messageMaximumWaitTimeInSeconds;
    }

    public void setMessageMaximumWaitTimeInSeconds(int messageMaximumWaitTimeInSeconds) {
        this.messageMaximumWaitTimeInSeconds = messageMaximumWaitTimeInSeconds;
    }

    public String getSecretKey() {
        return secretKey;
    }

    public void setSecretKey(String secretKey) {
        this.secretKey = secretKey;
    }

    public String getAccessKey() {
        return accessKey;
    }

    public void setAccessKey(String accessKey) {
        this.accessKey = accessKey;
    }

    public String getRegion() {
        return region;
    }

    public void setRegion(String region) {
        this.region = region;
    }

    public String getEndpoint() {
        return endpoint;
    }

    public void setEndpoint(String endpoint) {
        this.endpoint = endpoint;
    }

    public boolean isNonStandardServiceEndpoint() {
        return nonStandardServiceEndpoint;
    }

    public void setNonStandardServiceEndpoint(boolean nonStandardServiceEndpoint) {
        this.nonStandardServiceEndpoint = nonStandardServiceEndpoint;
    }
}
