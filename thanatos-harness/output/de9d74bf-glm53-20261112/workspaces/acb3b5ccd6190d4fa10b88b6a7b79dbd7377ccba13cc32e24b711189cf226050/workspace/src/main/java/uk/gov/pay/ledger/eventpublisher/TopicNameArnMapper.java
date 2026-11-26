package uk.gov.pay.ledger.eventpublisher;

import org.springframework.stereotype.Component;
import uk.gov.pay.ledger.app.LedgerConfig;
import uk.gov.pay.ledger.app.config.SnsConfig;

import java.util.Map;

@Component
public class TopicNameArnMapper {
    private final SnsConfig snsConfig;

    public TopicNameArnMapper(LedgerConfig ledgerConfig) {
        this.snsConfig = ledgerConfig.getSnsConfig();
    }

    public String getArnForTopicName(TopicName topicName) {
        return Map.of(
                        TopicName.CARD_PAYMENT_EVENTS, snsConfig.getCardPaymentEventsTopicArn(),
                        TopicName.CARD_PAYMENT_DISPUTE_EVENTS, snsConfig.getCardPaymentDisputeEventsTopicArn())
                .get(topicName);
    }
}
