package uk.gov.pay.ledger.app;

public class DataSourceConfig {

    private final String url;
    private final String user;
    private final String password;
    private final int minSize;
    private final int maxSize;

    public DataSourceConfig(String url, String user, String password, int minSize, int maxSize) {
        this.url = url;
        this.user = user;
        this.password = password;
        this.minSize = minSize;
        this.maxSize = maxSize;
    }

    public String getUrl() {
        return url;
    }

    public String getUser() {
        return user;
    }

    public String getPassword() {
        return password;
    }

    public int getMinSize() {
        return minSize;
    }

    public int getMaxSize() {
        return maxSize;
    }
}
