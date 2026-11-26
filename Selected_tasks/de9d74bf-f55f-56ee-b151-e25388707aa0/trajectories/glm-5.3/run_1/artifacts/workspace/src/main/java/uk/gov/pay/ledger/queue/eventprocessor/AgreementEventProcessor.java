package uk.gov.pay.ledger.queue.eventprocessor;

import uk.gov.pay.ledger.agreement.service.AgreementService;
import uk.gov.pay.ledger.event.entity.EventEntity;
import uk.gov.pay.ledger.event.service.EventService;
import org.springframework.stereotype.Component;

@Component
public class AgreementEventProcessor extends EventProcessor {
    private final EventService eventService;
    private final AgreementService agreementService;

    public AgreementEventProcessor(EventService eventService, AgreementService agreementService) {
        this.eventService = eventService;
        this.agreementService = agreementService;
    }

    @Override
    public void process(EventEntity event, boolean isNewEvent) {
        agreementService.upsertAgreementFor(eventService.getEventDigestForResource(event));
    }
}
