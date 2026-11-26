package uk.gov.pay.ledger.app.config;

import java.net.URI;

public class SnsConfig {

    private final boolean snsEnabled;
    private final String region;
    private final String accessKey;
    private final String secretKey;
    private final String cardPaymentEventsTopicArn;
    private final String cardPaymentDisputeEventsTopicArn;
    private final boolean publishCardPaymentEventsToSns;
    private final boolean publishCardPaymentDisputeEventsToSns;
    private final boolean nonStandardServiceEndpoint;
    private final URI endpoint;

    public SnsConfig(boolean snsEnabled,
                     boolean nonStandardServiceEndpoint,
                     URI endpoint,
                     String secretKey,
                     String accessKey,
                     String region,
                     String cardPaymentEventsTopicArn,
                     String cardPaymentDisputeEventsTopicArn,
                     boolean publishCardPaymentEventsToSns,
                     boolean publishCardPaymentDisputeEventsToSns) {
        this.snsEnabled = snsEnabled;
        this.nonStandardServiceEndpoint = nonStandardServiceEndpoint;
        this.endpoint = endpoint;
        this.secretKey = secretKey;
        this.accessKey = accessKey;
        this.region = region;
        this.cardPaymentEventsTopicArn = cardPaymentEventsTopicArn;
        this.cardPaymentDisputeEventsTopicArn = cardPaymentDisputeEventsTopicArn;
        this.publishCardPaymentEventsToSns = publishCardPaymentEventsToSns;
        this.publishCardPaymentDisputeEventsToSns = publishCardPaymentDisputeEventsToSns;
    }

    public boolean isSnsEnabled() {
        return snsEnabled;
    }

    public String getRegion() {
        return region;
    }

    public URI getEndpoint() {
        return endpoint;
    }

    public String getSecretKey() {
        return secretKey;
    }

    public String getAccessKey() {
        return accessKey;
    }

    public boolean isNonStandardServiceEndpoint() {
        return nonStandardServiceEndpoint;
    }

    public String getCardPaymentEventsTopicArn() {
        return cardPaymentEventsTopicArn;
    }

    public String getCardPaymentDisputeEventsTopicArn() {
        return cardPaymentDisputeEventsTopicArn;
    }

    public boolean isPublishCardPaymentEventsToSns() {
        return publishCardPaymentEventsToSns;
    }

    public boolean isPublishCardPaymentDisputeEventsToSns() {
        return publishCardPaymentDisputeEventsToSns;
    }
}
