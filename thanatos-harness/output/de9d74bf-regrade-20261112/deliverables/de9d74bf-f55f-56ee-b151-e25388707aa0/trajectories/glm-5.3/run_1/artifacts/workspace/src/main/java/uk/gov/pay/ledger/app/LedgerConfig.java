package uk.gov.pay.ledger.app;

import uk.gov.pay.ledger.app.config.ExpungeOrRedactHistoricalDataConfig;
import uk.gov.pay.ledger.app.config.QueueMessageReceiverConfig;
import uk.gov.pay.ledger.app.config.ReportingConfig;
import uk.gov.pay.ledger.app.config.SnsConfig;
import uk.gov.pay.ledger.app.config.SqsConfig;

import java.net.URI;
import java.util.Optional;

public class LedgerConfig {

    private final String bindHost;
    private final int port;
    private final int adminPort;
    private final DataSourceConfig dataSource;
    private final SqsConfig sqsConfig;
    private final SnsConfig snsConfig;
    private final QueueMessageReceiverConfig queueMessageReceiverConfig;
    private final ReportingConfig reportingConfig;
    private final URI ecsContainerMetadataUriV4;
    private final ExpungeOrRedactHistoricalDataConfig expungeOrRedactHistoricalDataConfig;

    public LedgerConfig(String bindHost,
                        int port,
                        int adminPort,
                        DataSourceConfig dataSource,
                        SqsConfig sqsConfig,
                        SnsConfig snsConfig,
                        QueueMessageReceiverConfig queueMessageReceiverConfig,
                        ReportingConfig reportingConfig,
                        URI ecsContainerMetadataUriV4,
                        ExpungeOrRedactHistoricalDataConfig expungeOrRedactHistoricalDataConfig) {
        this.bindHost = bindHost;
        this.port = port;
        this.adminPort = adminPort;
        this.dataSource = dataSource;
        this.sqsConfig = sqsConfig;
        this.snsConfig = snsConfig;
        this.queueMessageReceiverConfig = queueMessageReceiverConfig;
        this.reportingConfig = reportingConfig;
        this.ecsContainerMetadataUriV4 = ecsContainerMetadataUriV4;
        this.expungeOrRedactHistoricalDataConfig = expungeOrRedactHistoricalDataConfig;
    }

    public String getBindHost() {
        return bindHost;
    }

    public int getPort() {
        return port;
    }

    public int getAdminPort() {
        return adminPort;
    }

    public DataSourceConfig getDataSource() {
        return dataSource;
    }

    public SqsConfig getSqsConfig() {
        return sqsConfig;
    }

    public SnsConfig getSnsConfig() {
        return snsConfig;
    }

    public QueueMessageReceiverConfig getQueueMessageReceiverConfig() {
        return queueMessageReceiverConfig;
    }

    public ReportingConfig getReportingConfig() {
        return reportingConfig;
    }

    public Optional<URI> getEcsContainerMetadataUriV4() {
        return Optional.ofNullable(ecsContainerMetadataUriV4);
    }

    public ExpungeOrRedactHistoricalDataConfig getExpungeOrRedactHistoricalDataConfig() {
        return expungeOrRedactHistoricalDataConfig;
    }
}
