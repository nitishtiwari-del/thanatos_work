package uk.gov.pay.ledger.payout.resource;

import io.swagger.v3.oas.annotations.Operation;
import io.swagger.v3.oas.annotations.Parameter;
import io.swagger.v3.oas.annotations.media.Content;
import io.swagger.v3.oas.annotations.media.Schema;
import io.swagger.v3.oas.annotations.responses.ApiResponse;
import io.swagger.v3.oas.annotations.tags.Tag;
import org.springframework.http.MediaType;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RestController;
import uk.gov.pay.ledger.app.web.QueryParam;
import uk.gov.pay.ledger.app.web.QueryParams;
import uk.gov.pay.ledger.payout.model.PayoutSearchResponse;
import uk.gov.pay.ledger.payout.search.PayoutSearchParams;
import uk.gov.pay.ledger.payout.service.PayoutService;
import uk.gov.pay.ledger.transaction.service.AccountIdListSupplierManager;
import uk.gov.pay.ledger.util.CommaDelimitedSetParameter;
import uk.gov.pay.ledger.util.pagination.RequestUri;

import java.util.List;
import java.util.Optional;

@RestController
@RequestMapping(path = "/v1/payout", produces = MediaType.APPLICATION_JSON_VALUE)
@Tag(name = "Payouts")
public class PayoutResource {

    private static final String ACCOUNT_MANAGER_FIELD_NAME = "gateway_account_id";
    private final PayoutService payoutService;

    public PayoutResource(PayoutService payoutService) {
        this.payoutService = payoutService;
    }

    @GetMapping
    @Operation(
            summary = "Search payouts by gateway_account_id and state",
            responses = {
                    @ApiResponse(responseCode = "200", description = "OK", content = @Content(schema = @Schema(implementation = PayoutSearchResponse.class))),
                    @ApiResponse(responseCode = "404", description = "Not found")
            }
    )
    public PayoutSearchResponse search(@QueryParams PayoutSearchParams searchParams,
                                       @QueryParam("override_account_id_restriction") @Parameter(description = "Set to true to list all payouts.")
                                       Boolean overrideAccountRestriction,
                                       @QueryParam("gateway_account_id") @Parameter(description = "Comma delimited gateway account IDs. Required except when override_account_id_restriction=true", required = true, example = "1,2", schema = @Schema(type = "string", implementation = String.class))
                                       CommaDelimitedSetParameter gatewayAccountIds,
                                       RequestUri requestUri) {

        return searchForPayouts(searchParams, overrideAccountRestriction, gatewayAccountIds, requestUri);
    }

    private PayoutSearchResponse searchForPayouts(PayoutSearchParams searchParams,
                                                  Boolean overrideAccountRestriction,
                                                  CommaDelimitedSetParameter commaSeparatedGatewayAccountIds,
                                                  RequestUri requestUri) {
        PayoutSearchParams transactionSearchParams = Optional.ofNullable(searchParams)
                .orElse(new PayoutSearchParams());
        List<String> gatewayAccountIds = commaSeparatedGatewayAccountIds != null ? commaSeparatedGatewayAccountIds.getParameters() : List.of();
        AccountIdListSupplierManager<PayoutSearchResponse> accountIdSupplierManager =
                AccountIdListSupplierManager.of(overrideAccountRestriction, gatewayAccountIds);

        return accountIdSupplierManager
                .withSupplier(accountId -> payoutService.searchPayouts(gatewayAccountIds, transactionSearchParams, requestUri))
                .withPrivilegedSupplier(() -> payoutService.searchPayouts(transactionSearchParams, requestUri))
                .validateAndGet(ACCOUNT_MANAGER_FIELD_NAME);
    }
}
