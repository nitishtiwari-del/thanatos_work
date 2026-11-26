package uk.gov.pay.ledger.app.config;

public class ExpungeOrRedactHistoricalDataConfig {

    private final boolean expungeAndRedactHistoricalDataEnabled;
    private final int expungeOrRedactDataOlderThanDays;
    private final int noOfTransactionsToRedact;

    public ExpungeOrRedactHistoricalDataConfig(boolean expungeAndRedactHistoricalDataEnabled,
                                               int expungeOrRedactDataOlderThanDays,
                                               int noOfTransactionsToRedact) {
        this.expungeAndRedactHistoricalDataEnabled = expungeAndRedactHistoricalDataEnabled;
        this.expungeOrRedactDataOlderThanDays = expungeOrRedactDataOlderThanDays;
        this.noOfTransactionsToRedact = noOfTransactionsToRedact;
    }

    public boolean isExpungeAndRedactHistoricalDataEnabled() {
        return expungeAndRedactHistoricalDataEnabled;
    }

    public int getExpungeOrRedactDataOlderThanDays() {
        return expungeOrRedactDataOlderThanDays;
    }

    public int getNoOfTransactionsToRedact() {
        return noOfTransactionsToRedact;
    }
}
