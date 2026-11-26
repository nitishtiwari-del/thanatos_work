package uk.gov.pay.ledger.app.config;

public class ReportingConfig {

    private int streamingCsvPageSize;

    private int searchQueryTimeoutInSeconds;

    public int getStreamingCsvPageSize() {
        return streamingCsvPageSize;
    }

    public void setStreamingCsvPageSize(int streamingCsvPageSize) {
        this.streamingCsvPageSize = streamingCsvPageSize;
    }

    public int getSearchQueryTimeoutInSeconds() {
        return searchQueryTimeoutInSeconds;
    }

    public void setSearchQueryTimeoutInSeconds(int searchQueryTimeoutInSeconds) {
        this.searchQueryTimeoutInSeconds = searchQueryTimeoutInSeconds;
    }
}
