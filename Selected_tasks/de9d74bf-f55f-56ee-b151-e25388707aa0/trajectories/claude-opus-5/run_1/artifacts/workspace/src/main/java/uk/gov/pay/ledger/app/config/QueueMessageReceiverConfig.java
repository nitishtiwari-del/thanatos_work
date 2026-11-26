package uk.gov.pay.ledger.app.config;

public class QueueMessageReceiverConfig {

    private boolean backgroundProcessingEnabled;

    private int threadDelayInMilliseconds;

    private int numberOfThreads;

    private int messageRetryDelayInSeconds;

    public int getThreadDelayInMilliseconds() {
        return threadDelayInMilliseconds;
    }

    public void setThreadDelayInMilliseconds(int threadDelayInMilliseconds) {
        this.threadDelayInMilliseconds = threadDelayInMilliseconds;
    }

    public int getNumberOfThreads() {
        return numberOfThreads;
    }

    public void setNumberOfThreads(int numberOfThreads) {
        this.numberOfThreads = numberOfThreads;
    }

    public int getMessageRetryDelayInSeconds() {
        return messageRetryDelayInSeconds;
    }

    public void setMessageRetryDelayInSeconds(int messageRetryDelayInSeconds) {
        this.messageRetryDelayInSeconds = messageRetryDelayInSeconds;
    }

    public boolean isBackgroundProcessingEnabled() {
        return backgroundProcessingEnabled;
    }

    public void setBackgroundProcessingEnabled(boolean backgroundProcessingEnabled) {
        this.backgroundProcessingEnabled = backgroundProcessingEnabled;
    }
}
