package uk.gov.pay.ledger.queue.eventprocessor;

import org.springframework.stereotype.Component;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import uk.gov.pay.ledger.agreement.service.AgreementService;
import uk.gov.pay.ledger.event.entity.EventEntity;
import uk.gov.pay.ledger.event.service.EventService;

@Component
public class PaymentInstrumentEventProcessor extends EventProcessor {
    private EventService eventService;
    private AgreementService agreementService;
    private static final Logger LOGGER = LoggerFactory.getLogger(PaymentInstrumentEventProcessor.class);

    public PaymentInstrumentEventProcessor(EventService eventService, AgreementService agreementService) {
        this.eventService = eventService;
        this.agreementService = agreementService;
    }

    @Override
    public void process(EventEntity event, boolean isANewEvent) {
        agreementService.upsertPaymentInstrumentFor(eventService.getEventDigestForResource(event));
    }
}
