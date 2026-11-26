package uk.gov.pay.ledger.app;

import jakarta.validation.Valid;
import jakarta.validation.constraints.NotNull;
import org.springframework.boot.context.properties.ConfigurationProperties;
import org.springframework.validation.annotation.Validated;
import uk.gov.pay.ledger.app.config.ExpungeOrRedactHistoricalDataConfig;
import uk.gov.pay.ledger.app.config.QueueMessageReceiverConfig;
import uk.gov.pay.ledger.app.config.ReportingConfig;
import uk.gov.pay.ledger.app.config.SnsConfig;
import uk.gov.pay.ledger.app.config.SqsConfig;

import java.net.URI;
import java.util.Optional;

@ConfigurationProperties("ledger")
@Validated
public class LedgerConfig {

    private int adminPort;

    @Valid
    @NotNull
    private SqsConfig sqsConfig;

    @Valid
    @NotNull
    private SnsConfig snsConfig;

    @Valid
    @NotNull
    private QueueMessageReceiverConfig queueMessageReceiverConfig;

    @Valid
    @NotNull
    private ReportingConfig reportingConfig;

    private URI ecsContainerMetadataUriV4;

    @Valid
    private ExpungeOrRedactHistoricalDataConfig expungeOrRedactHistoricalDataConfig;

    public int getAdminPort() {
        return adminPort;
    }

    public void setAdminPort(int adminPort) {
        this.adminPort = adminPort;
    }

    public SqsConfig getSqsConfig() {
        return sqsConfig;
    }

    public void setSqsConfig(SqsConfig sqsConfig) {
        this.sqsConfig = sqsConfig;
    }

    public SnsConfig getSnsConfig() {
        return snsConfig;
    }

    public void setSnsConfig(SnsConfig snsConfig) {
        this.snsConfig = snsConfig;
    }

    public QueueMessageReceiverConfig getQueueMessageReceiverConfig() {
        return queueMessageReceiverConfig;
    }

    public void setQueueMessageReceiverConfig(QueueMessageReceiverConfig queueMessageReceiverConfig) {
        this.queueMessageReceiverConfig = queueMessageReceiverConfig;
    }

    public ReportingConfig getReportingConfig() {
        return reportingConfig;
    }

    public void setReportingConfig(ReportingConfig reportingConfig) {
        this.reportingConfig = reportingConfig;
    }

    public Optional<URI> getEcsContainerMetadataUriV4() {
        return Optional.ofNullable(ecsContainerMetadataUriV4);
    }

    public void setEcsContainerMetadataUriV4(URI ecsContainerMetadataUriV4) {
        this.ecsContainerMetadataUriV4 = ecsContainerMetadataUriV4;
    }

    public ExpungeOrRedactHistoricalDataConfig getExpungeOrRedactHistoricalDataConfig() {
        return expungeOrRedactHistoricalDataConfig;
    }

    public void setExpungeOrRedactHistoricalDataConfig(ExpungeOrRedactHistoricalDataConfig config) {
        this.expungeOrRedactHistoricalDataConfig = config;
    }
}
