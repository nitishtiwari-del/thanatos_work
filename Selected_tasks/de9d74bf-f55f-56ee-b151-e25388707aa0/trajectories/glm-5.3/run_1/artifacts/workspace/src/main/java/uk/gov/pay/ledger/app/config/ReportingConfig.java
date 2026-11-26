package uk.gov.pay.ledger.app.config;

public class ReportingConfig {

    private final int streamingCsvPageSize;
    private final int searchQueryTimeoutInSeconds;

    public ReportingConfig(int streamingCsvPageSize, int searchQueryTimeoutInSeconds) {
        this.streamingCsvPageSize = streamingCsvPageSize;
        this.searchQueryTimeoutInSeconds = searchQueryTimeoutInSeconds;
    }

    public int getStreamingCsvPageSize() {
        return streamingCsvPageSize;
    }

    public int getSearchQueryTimeoutInSeconds() {
        return searchQueryTimeoutInSeconds;
    }
}
