package uk.gov.pay.ledger.app.config;

public class QueueMessageReceiverConfig {

    private final boolean backgroundProcessingEnabled;
    private final int threadDelayInMilliseconds;
    private final int numberOfThreads;
    private final int messageRetryDelayInSeconds;

    public QueueMessageReceiverConfig(boolean backgroundProcessingEnabled,
                                      int threadDelayInMilliseconds,
                                      int numberOfThreads,
                                      int messageRetryDelayInSeconds) {
        this.backgroundProcessingEnabled = backgroundProcessingEnabled;
        this.threadDelayInMilliseconds = threadDelayInMilliseconds;
        this.numberOfThreads = numberOfThreads;
        this.messageRetryDelayInSeconds = messageRetryDelayInSeconds;
    }

    public int getThreadDelayInMilliseconds() {
        return threadDelayInMilliseconds;
    }

    public int getNumberOfThreads() {
        return numberOfThreads;
    }

    public int getMessageRetryDelayInSeconds() {
        return messageRetryDelayInSeconds;
    }

    public boolean isBackgroundProcessingEnabled() {
        return backgroundProcessingEnabled;
    }
}
