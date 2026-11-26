package uk.gov.pay.ledger.agreement.resource;

import io.swagger.v3.oas.annotations.Operation;
import io.swagger.v3.oas.annotations.Parameter;
import io.swagger.v3.oas.annotations.media.Content;
import io.swagger.v3.oas.annotations.media.Schema;
import io.swagger.v3.oas.annotations.responses.ApiResponse;
import io.swagger.v3.oas.annotations.tags.Tag;
import jakarta.validation.Valid;
import org.springframework.http.HttpStatus;
import org.springframework.http.MediaType;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.PathVariable;
import org.springframework.web.bind.annotation.RequestHeader;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RestController;
import org.springframework.web.server.ResponseStatusException;
import uk.gov.pay.ledger.agreement.model.Agreement;
import uk.gov.pay.ledger.agreement.model.AgreementEventsResponse;
import uk.gov.pay.ledger.agreement.model.AgreementSearchResponse;
import uk.gov.pay.ledger.agreement.service.AgreementService;
import uk.gov.pay.ledger.app.web.QueryParam;
import uk.gov.pay.ledger.app.web.QueryParams;
import uk.gov.pay.ledger.util.pagination.RequestUri;

import java.util.Optional;

import static uk.gov.pay.ledger.common.consistent.ConsistentKeys.HEADER_PARAM_X_CONSISTENT;

@RestController
@RequestMapping(path = "/v1/agreement", produces = MediaType.APPLICATION_JSON_VALUE)
@Tag(name = "Agreements")
public class AgreementResource {

    private final AgreementService agreementService;

    public AgreementResource(AgreementService agreementService) {
        this.agreementService = agreementService;
    }

    @GetMapping
    @Operation(
            summary = "Search agreements by query params",
            responses = {
                    @ApiResponse(responseCode = "200", description = "OK", content = @Content(schema = @Schema(implementation = AgreementSearchResponse.class))),
                    @ApiResponse(responseCode = "404", description = "Not found")
            }
    )
    public AgreementSearchResponse search(@Valid
                                          @QueryParams AgreementSearchParams querySearchParams,
                                          RequestUri requestUri) {
        var searchParams = Optional.ofNullable(querySearchParams).orElse(new AgreementSearchParams());
        return agreementService.searchAgreements(searchParams, requestUri);
    }

    @GetMapping("/{agreementExternalId}")
    @Operation(
            summary = "Find agreement by ID",
            responses = {
                    @ApiResponse(responseCode = "200", description = "OK", content = @Content(schema = @Schema(implementation = Agreement.class))),
                    @ApiResponse(responseCode = "404", description = "Not found"),
                    @ApiResponse(responseCode = "422", description = "Invalid parameters. " +
                            "One of service_id or account_id fields is required unless override_account_or_service_id_restriction=true")
            }
    )
    public Agreement get(@Parameter(description = "The unique external id for the agreement", example = "cgc1ocvh0pt9fqs0ma67r42l58")
                         @PathVariable("agreementExternalId") String agreementExternalId,
                         @Parameter(description = "If true, an additional check will be carried out to ensure that ledger database is up-to-date with latest events before responding", example = "true")
                         @RequestHeader(value = HEADER_PARAM_X_CONSISTENT, required = false) Boolean isConsistent,
                         @Parameter(description = "The gateway account id linked to the agreement", example = "1")
                         @QueryParam("account_id") String accountId,
                         @Parameter(description = "The service id linked to the agreement", example = "1")
                         @QueryParam("service_id") String serviceId,
                         @Parameter(description = "If false, the account_id or service_id must be specified", example = "false")
                         @QueryParam("override_account_or_service_id_restriction") Boolean overrideFilterRestrictions) {
        if (!Boolean.TRUE.equals(overrideFilterRestrictions) && accountId == null && serviceId == null) {
            throw new ResponseStatusException(HttpStatus.UNPROCESSABLE_ENTITY,
                    "One of [service_id] or [account_id] fields is required");
        }

        return agreementService.findAgreementEntity(agreementExternalId, Boolean.TRUE.equals(isConsistent), accountId, serviceId)
                .map(Agreement::from)
                .orElseThrow(() -> new ResponseStatusException(HttpStatus.NOT_FOUND));
    }

    @GetMapping("/{agreementExternalId}/event")
    @Operation(
            summary = "Find agreement events by agreement ID",
            responses = {
                    @ApiResponse(responseCode = "200", description = "OK", content = @Content(schema = @Schema(implementation = AgreementEventsResponse.class))),
                    @ApiResponse(responseCode = "404", description = "Not found")
            }
    )
    public AgreementEventsResponse getEvents(@Parameter(description = "The unique external id for the agreement", example = "cgc1ocvh0pt9fqs0ma67r42l58")
                                             @PathVariable("agreementExternalId") String agreementExternalId,
                                             @Parameter(description = "The service id linked to the agreement", example = "1")
                                             @QueryParam("service_id") String serviceId) {
        return new AgreementEventsResponse(agreementService.findEvents(agreementExternalId, serviceId));
    }
}
