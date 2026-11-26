package uk.gov.pay.ledger.expungeorredact.resource;

import com.codahale.metrics.annotation.Timed;
import io.swagger.v3.oas.annotations.Operation;
import io.swagger.v3.oas.annotations.responses.ApiResponse;
import io.swagger.v3.oas.annotations.tags.Tag;
import org.slf4j.MDC;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RestController;
import uk.gov.pay.ledger.expungeorredact.service.ExpungeOrRedactService;

import java.util.UUID;

import static org.springframework.http.MediaType.APPLICATION_JSON_VALUE;
import static org.springframework.web.bind.annotation.RequestMethod.POST;
import static uk.gov.pay.ledger.logging.LoggingKeys.MDC_REQUEST_ID_KEY;

@RestController
@RequestMapping(value = "/v1/tasks", produces = APPLICATION_JSON_VALUE)
@Tag(name = "Tasks")
public class ExpungeOrRedactResource {

    private final ExpungeOrRedactService expungeOrRedactService;

    public ExpungeOrRedactResource(ExpungeOrRedactService expungeOrRedactService) {
        this.expungeOrRedactService = expungeOrRedactService;
    }

    @RequestMapping(value = "/expunge-or-redact-historical-data", method = POST)
    @Timed
    @Operation(
            summary = "Redacts/Removes historical data based on `expungeOrRedactHistoricalDataConfig`. Currently redacts PII from transactions and deletes related transaction events",
            responses = {
                    @ApiResponse(responseCode = "200", description = "OK"),
            }
    )
    public ResponseEntity<Void> expungeOrRedactData() {
        String correlationId = MDC.get(MDC_REQUEST_ID_KEY) == null ? "ExpungeOrRedactResource-" + UUID.randomUUID() : MDC.get(MDC_REQUEST_ID_KEY);
        MDC.put(MDC_REQUEST_ID_KEY, correlationId);

        expungeOrRedactService.redactOrDeleteData();

        MDC.remove(MDC_REQUEST_ID_KEY);
        return ResponseEntity.ok().<Void>build();
    }
}
