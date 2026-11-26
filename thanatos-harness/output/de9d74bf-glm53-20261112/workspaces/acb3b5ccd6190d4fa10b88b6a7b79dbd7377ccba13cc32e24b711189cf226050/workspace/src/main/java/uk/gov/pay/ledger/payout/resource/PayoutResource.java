package uk.gov.pay.ledger.payout.resource;

import com.codahale.metrics.annotation.Timed;
import io.swagger.v3.oas.annotations.Operation;
import io.swagger.v3.oas.annotations.Parameter;
import io.swagger.v3.oas.annotations.media.Content;
import io.swagger.v3.oas.annotations.media.Schema;
import io.swagger.v3.oas.annotations.responses.ApiResponse;
import io.swagger.v3.oas.annotations.tags.Tag;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RequestParam;
import org.springframework.web.bind.annotation.RestController;
import uk.gov.pay.ledger.common.RequestUriInfo;
import uk.gov.pay.ledger.payout.model.PayoutSearchResponse;
import uk.gov.pay.ledger.payout.search.PayoutSearchParams;
import uk.gov.pay.ledger.payout.service.PayoutService;
import uk.gov.pay.ledger.transaction.service.AccountIdListSupplierManager;
import uk.gov.pay.ledger.util.CommaDelimitedSetParameter;
import uk.gov.pay.ledger.web.QueryParameters;

import java.util.List;
import java.util.Optional;

import static org.springframework.http.MediaType.APPLICATION_JSON_VALUE;
import static org.springframework.web.bind.annotation.RequestMethod.GET;

@RestController
@RequestMapping(value = "/v1/payout", produces = APPLICATION_JSON_VALUE)
@Tag(name = "Payouts")
public class PayoutResource {

    private static final String ACCOUNT_MANAGER_FIELD_NAME = "gateway_account_id";
    private PayoutService payoutService;

    public PayoutResource(PayoutService payoutService) {
        this.payoutService = payoutService;
    }

    @RequestMapping(value = "/", method = GET)
    @Timed
    @Operation(
            summary = "Search payouts by gateway_account_id and state",
            responses = {
                    @ApiResponse(responseCode = "200", description = "OK", content = @Content(schema = @Schema(implementation = PayoutSearchResponse.class))),
                    @ApiResponse(responseCode = "404", description = "Not found")
            }
    )
    public PayoutSearchResponse search(@QueryParameters PayoutSearchParams searchParams,
                                       @RequestParam("override_account_id_restriction") @Parameter(description = "Set to true to list all payouts.")
                                               Boolean overrideAccountRestriction,
                                       @RequestParam("gateway_account_id") @Parameter(description = "Comma delimited gateway account IDs. Required except when override_account_id_restriction=true", required = true, example = "1,2", schema = @Schema(type = "string", implementation = String.class))
                                               CommaDelimitedSetParameter gatewayAccountIds,
                                       RequestUriInfo uriInfo) {

        return searchForPayouts(searchParams, overrideAccountRestriction, gatewayAccountIds, uriInfo);
    }

    private PayoutSearchResponse searchForPayouts(PayoutSearchParams searchParams,
                                                  Boolean overrideAccountRestriction,
                                                  CommaDelimitedSetParameter commaSeparatedGatewayAccountIds,
                                                  RequestUriInfo uriInfo) {
        PayoutSearchParams transactionSearchParams = Optional.ofNullable(searchParams)
                .orElse(new PayoutSearchParams());
        List<String> gatewayAccountIds = commaSeparatedGatewayAccountIds != null ? commaSeparatedGatewayAccountIds.getParameters() : List.of();
        AccountIdListSupplierManager<PayoutSearchResponse> accountIdSupplierManager =
                AccountIdListSupplierManager.of(overrideAccountRestriction, gatewayAccountIds);

        return accountIdSupplierManager
                .withSupplier(accountId -> payoutService.searchPayouts(gatewayAccountIds, transactionSearchParams, uriInfo))
                .withPrivilegedSupplier(() -> payoutService.searchPayouts(transactionSearchParams, uriInfo))
                .validateAndGet(ACCOUNT_MANAGER_FIELD_NAME);
    }
}
