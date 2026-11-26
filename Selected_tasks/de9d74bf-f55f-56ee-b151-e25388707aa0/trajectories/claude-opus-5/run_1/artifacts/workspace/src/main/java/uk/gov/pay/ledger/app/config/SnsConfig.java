package uk.gov.pay.ledger.app.config;

import jakarta.validation.constraints.NotNull;

import java.net.URI;

public class SnsConfig {

    private boolean snsEnabled;
    @NotNull
    private String region;
    private String accessKey;
    private String secretKey;
    private String cardPaymentEventsTopicArn;
    private String cardPaymentDisputeEventsTopicArn;
    private boolean publishCardPaymentEventsToSns;
    private boolean publishCardPaymentDisputeEventsToSns;

    private boolean nonStandardServiceEndpoint;
    private URI endpoint;

    public boolean isSnsEnabled() {
        return snsEnabled;
    }

    public void setSnsEnabled(boolean snsEnabled) {
        this.snsEnabled = snsEnabled;
    }

    public String getRegion() {
        return region;
    }

    public void setRegion(String region) {
        this.region = region;
    }

    public URI getEndpoint() {
        return endpoint;
    }

    public void setEndpoint(URI endpoint) {
        this.endpoint = endpoint;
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

    public boolean isNonStandardServiceEndpoint() {
        return nonStandardServiceEndpoint;
    }

    public void setNonStandardServiceEndpoint(boolean nonStandardServiceEndpoint) {
        this.nonStandardServiceEndpoint = nonStandardServiceEndpoint;
    }

    public String getCardPaymentEventsTopicArn() {
        return cardPaymentEventsTopicArn;
    }

    public void setCardPaymentEventsTopicArn(String cardPaymentEventsTopicArn) {
        this.cardPaymentEventsTopicArn = cardPaymentEventsTopicArn;
    }

    public String getCardPaymentDisputeEventsTopicArn() {
        return cardPaymentDisputeEventsTopicArn;
    }

    public void setCardPaymentDisputeEventsTopicArn(String cardPaymentDisputeEventsTopicArn) {
        this.cardPaymentDisputeEventsTopicArn = cardPaymentDisputeEventsTopicArn;
    }

    public boolean isPublishCardPaymentEventsToSns() {
        return publishCardPaymentEventsToSns;
    }

    public void setPublishCardPaymentEventsToSns(boolean publishCardPaymentEventsToSns) {
        this.publishCardPaymentEventsToSns = publishCardPaymentEventsToSns;
    }

    public boolean isPublishCardPaymentDisputeEventsToSns() {
        return publishCardPaymentDisputeEventsToSns;
    }

    public void setPublishCardPaymentDisputeEventsToSns(boolean publishCardPaymentDisputeEventsToSns) {
        this.publishCardPaymentDisputeEventsToSns = publishCardPaymentDisputeEventsToSns;
    }
}
