package uk.gov.pay.ledger.agreement.resource;

import com.codahale.metrics.annotation.Timed;
import io.swagger.v3.oas.annotations.Operation;
import io.swagger.v3.oas.annotations.Parameter;
import io.swagger.v3.oas.annotations.media.Content;
import io.swagger.v3.oas.annotations.media.Schema;
import io.swagger.v3.oas.annotations.responses.ApiResponse;
import io.swagger.v3.oas.annotations.tags.Tag;
import jakarta.validation.Valid;
import org.springframework.web.bind.annotation.PathVariable;
import org.springframework.web.bind.annotation.RequestHeader;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RequestParam;
import org.springframework.web.bind.annotation.RestController;
import uk.gov.pay.ledger.agreement.model.Agreement;
import uk.gov.pay.ledger.agreement.model.AgreementEventsResponse;
import uk.gov.pay.ledger.agreement.model.AgreementSearchResponse;
import uk.gov.pay.ledger.agreement.service.AgreementService;
import uk.gov.pay.ledger.common.RequestUriInfo;
import uk.gov.pay.ledger.exception.HttpStatusException;
import uk.gov.pay.ledger.web.QueryParameters;

import java.util.Optional;

import static org.springframework.web.bind.annotation.RequestMethod.GET;
import static org.springframework.http.MediaType.APPLICATION_JSON_VALUE;
import static uk.gov.pay.ledger.common.consistent.ConsistentKeys.HEADER_PARAM_X_CONSISTENT;

@RestController
@RequestMapping("/v1/agreement")
@Tag(name = "Agreements")
public class AgreementResource {
    private final AgreementService agreementService;

    public AgreementResource(AgreementService agreementService) {
        this.agreementService = agreementService;
    }

    @RequestMapping(value = "/", method = GET, produces = APPLICATION_JSON_VALUE)
    @Timed
    @Operation(
            summary = "Search agreements by query params",
            responses = {
                    @ApiResponse(responseCode = "200", description = "OK", content = @Content(schema = @Schema(implementation = AgreementSearchResponse.class))),
                    @ApiResponse(responseCode = "404", description = "Not found")
            }
    )
    public AgreementSearchResponse search(@Valid
                                          @QueryParameters AgreementSearchParams querySearchParams,
                                          RequestUriInfo uriInfo) {
        var searchParams = Optional.ofNullable(querySearchParams).orElse(new AgreementSearchParams());
        return agreementService.searchAgreements(searchParams, uriInfo);
    }

    @RequestMapping(value = "/{agreementExternalId}", method = GET, produces = APPLICATION_JSON_VALUE)
    @Timed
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
                         @RequestHeader(HEADER_PARAM_X_CONSISTENT) Boolean isConsistent,
                         @Parameter(description = "The gateway account id linked to the agreement", example = "1")
                         @RequestParam("account_id") String accountId,
                         @Parameter(description = "The service id linked to the agreement", example = "1")
                         @RequestParam("service_id") String serviceId,
                         @Parameter(description = "If false, the account_id or service_id must be specified", example = "false")
                         @RequestParam("override_account_or_service_id_restriction") Boolean overrideFilterRestrictions,
                         RequestUriInfo uriInfo) {
        if (!Boolean.TRUE.equals(overrideFilterRestrictions) && accountId == null && serviceId == null) {
            throw new HttpStatusException("One of [service_id] or [account_id] fields is required", 422);
        }

        return agreementService.findAgreementEntity(agreementExternalId, Boolean.TRUE.equals(isConsistent), accountId, serviceId)
                .map(Agreement::from)
                .orElseThrow(() -> new HttpStatusException(404));
    }

    @RequestMapping(value = "/{agreementExternalId}/event", method = GET, produces = APPLICATION_JSON_VALUE)
    @Timed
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
                                 @RequestParam("service_id") String serviceId,
                                 RequestUriInfo uriInfo) {
        return new AgreementEventsResponse(agreementService.findEvents(agreementExternalId, serviceId));
    }
}

