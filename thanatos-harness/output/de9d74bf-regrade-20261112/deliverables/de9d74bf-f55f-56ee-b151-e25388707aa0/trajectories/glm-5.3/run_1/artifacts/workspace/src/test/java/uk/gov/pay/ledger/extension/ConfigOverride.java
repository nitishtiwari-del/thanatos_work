package uk.gov.pay.ledger.extension;

import java.util.Map;

/**
 * One configuration value of the service, given as the path of the setting in the original
 * service's configuration file, for the tests to run the service with it.
 */
public class ConfigOverride {

    private static final Map<String, String> SETTINGS = Map.ofEntries(
            Map.entry("queueMessageReceiverConfig.backgroundProcessingEnabled", "BACKGROUND_PROCESSING_ENABLED"),
            Map.entry("queueMessageReceiverConfig.threadDelayInMilliseconds", "QUEUE_MESSAGE_RECEIVER_THREAD_DELAY_IN_MILLISECONDS"),
            Map.entry("queueMessageReceiverConfig.numberOfThreads", "QUEUE_MESSAGE_RECEIVER_NUMBER_OF_THREADS"),
            Map.entry("queueMessageReceiverConfig.messageRetryDelayInSeconds", "QUEUE_MESSAGE_RETRY_DELAY_IN_SECONDS"),
            Map.entry("sqsConfig.eventQueueUrl", "AWS_SQS_PAYMENT_EVENT_QUEUE_URL"),
            Map.entry("sqsConfig.endpoint", "AWS_SQS_ENDPOINT"),
            Map.entry("sqsConfig.messageMaximumWaitTimeInSeconds", "AWS_SQS_MESSAGE_MAXIMUM_WAIT_TIME_IN_SECONDS"),
            Map.entry("sqsConfig.messageMaximumBatchSize", "AWS_SQS_MESSAGE_MAXIMUM_BATCH_SIZE"),
            Map.entry("snsConfig.snsEnabled", "SNS_ENABLED"),
            Map.entry("snsConfig.endpoint", "AWS_SNS_ENDPOINT"),
            Map.entry("snsConfig.cardPaymentEventsTopicArn", "SNS_TOPIC_CARD_PAYMENT_EVENTS_ARN"),
            Map.entry("snsConfig.cardPaymentDisputeEventsTopicArn", "SNS_TOPIC_CARD_PAYMENT_DISPUTE_EVENTS_ARN"),
            Map.entry("snsConfig.publishCardPaymentEventsToSns", "PUBLISH_CARD_PAYMENT_EVENTS_TO_SNS"),
            Map.entry("snsConfig.publishCardPaymentDisputeEventsToSns", "PUBLISH_CARD_PAYMENT_DISPUTE_EVENTS_TO_SNS"),
            Map.entry("reportingConfig.searchQueryTimeoutInSeconds", "REPORTING_SEARCH_QUERY_TIMEOUT_IN_SECONDS"),
            Map.entry("expungeOrRedactHistoricalDataConfig.expungeAndRedactHistoricalDataEnabled",
                    "EXPUNGE_AND_REDACT_HISTORICAL_DATA_ENABLED"),
            Map.entry("expungeOrRedactHistoricalDataConfig.expungeOrRedactDataOlderThanDays",
                    "EXPUNGE_OR_REDACT_DATA_OLDER_THAN_DAYS"),
            Map.entry("expungeOrRedactHistoricalDataConfig.noOfTransactionsToRedact",
                    "EXPUNGE_NO_OF_TRANSACTIONS_PER_TASK_RUN"));

    private final String name;
    private final String value;

    private ConfigOverride(String name, String value) {
        this.name = name;
        this.value = value;
    }

    /**
     * Overrides the setting at the given path of the original service's configuration file.
     */
    public static ConfigOverride config(String setting, String value) {
        return new ConfigOverride(SETTINGS.getOrDefault(setting, setting), value);
    }

    String getName() {
        return name;
    }

    String getValue() {
        return value;
    }
}
