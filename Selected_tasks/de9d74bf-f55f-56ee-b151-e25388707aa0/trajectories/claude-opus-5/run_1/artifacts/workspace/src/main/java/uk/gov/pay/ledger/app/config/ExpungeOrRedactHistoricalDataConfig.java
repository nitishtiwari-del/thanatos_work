package uk.gov.pay.ledger.app.config;

public class ExpungeOrRedactHistoricalDataConfig {

    private boolean expungeAndRedactHistoricalDataEnabled;
    private int expungeOrRedactDataOlderThanDays;
    private int noOfTransactionsToRedact;

    public boolean isExpungeAndRedactHistoricalDataEnabled() {
        return expungeAndRedactHistoricalDataEnabled;
    }

    public void setExpungeAndRedactHistoricalDataEnabled(boolean expungeAndRedactHistoricalDataEnabled) {
        this.expungeAndRedactHistoricalDataEnabled = expungeAndRedactHistoricalDataEnabled;
    }

    public int getExpungeOrRedactDataOlderThanDays() {
        return expungeOrRedactDataOlderThanDays;
    }

    public void setExpungeOrRedactDataOlderThanDays(int expungeOrRedactDataOlderThanDays) {
        this.expungeOrRedactDataOlderThanDays = expungeOrRedactDataOlderThanDays;
    }

    public int getNoOfTransactionsToRedact() {
        return noOfTransactionsToRedact;
    }

    public void setNoOfTransactionsToRedact(int noOfTransactionsToRedact) {
        this.noOfTransactionsToRedact = noOfTransactionsToRedact;
    }
}
