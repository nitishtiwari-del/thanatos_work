package uk.gov.pay.ledger.queue.eventprocessor;

import org.springframework.stereotype.Component;
import uk.gov.pay.ledger.event.entity.EventEntity;
import uk.gov.pay.ledger.event.service.EventService;
import uk.gov.pay.ledger.payout.service.PayoutService;

@Component
public class PayoutEventProcessor extends EventProcessor {
    private EventService eventService;
    private PayoutService payoutService;

    public PayoutEventProcessor(EventService eventService, PayoutService payoutService) {
        this.eventService = eventService;
        this.payoutService = payoutService;
    }

    @Override
    public void process(EventEntity event, boolean isANewEvent) {
        payoutService.upsertPayoutFor(eventService.getEventDigestForResource(event));
    }
}
