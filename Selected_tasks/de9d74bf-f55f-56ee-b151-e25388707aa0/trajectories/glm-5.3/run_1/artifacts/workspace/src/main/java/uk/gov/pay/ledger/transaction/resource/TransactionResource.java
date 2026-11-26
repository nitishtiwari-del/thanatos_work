package uk.gov.pay.ledger.transaction.resource;

import com.codahale.metrics.annotation.Timed;
import com.fasterxml.jackson.databind.ObjectWriter;
import com.google.common.base.Stopwatch;
import io.swagger.v3.oas.annotations.Hidden;
import io.swagger.v3.oas.annotations.Operation;
import io.swagger.v3.oas.annotations.Parameter;
import io.swagger.v3.oas.annotations.media.ArraySchema;
import io.swagger.v3.oas.annotations.media.Content;
import io.swagger.v3.oas.annotations.media.Schema;
import io.swagger.v3.oas.annotations.responses.ApiResponse;
import io.swagger.v3.oas.annotations.tags.Tag;
import jakarta.validation.Valid;
import jakarta.validation.constraints.NotEmpty;
import org.springframework.dao.DataAccessException;
import org.springframework.web.bind.annotation.PathVariable;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RequestParam;
import org.springframework.web.bind.annotation.RestController;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import uk.gov.pay.ledger.app.LedgerConfig;
import uk.gov.pay.ledger.common.RequestUriInfo;
import uk.gov.pay.ledger.exception.ErrorResponse;
import uk.gov.pay.ledger.exception.HttpStatusException;
import uk.gov.pay.ledger.transaction.entity.TransactionEntity;
import uk.gov.pay.ledger.transaction.model.TransactionEventResponse;
import uk.gov.pay.ledger.transaction.model.TransactionSearchResponse;
import uk.gov.pay.ledger.transaction.model.TransactionType;
import uk.gov.pay.ledger.transaction.model.TransactionsForTransactionResponse;
import uk.gov.pay.ledger.transaction.search.common.TransactionSearchParams;
import uk.gov.pay.ledger.transaction.search.model.TransactionView;
import uk.gov.pay.ledger.transaction.service.AccountIdListSupplierManager;
import uk.gov.pay.ledger.transaction.service.AccountIdSupplierManager;
import uk.gov.pay.ledger.transaction.service.CsvService;
import uk.gov.pay.ledger.transaction.service.TransactionService;
import uk.gov.pay.ledger.util.CommaDelimitedSetParameter;
import uk.gov.pay.ledger.web.QueryParameters;
import uk.gov.pay.ledger.web.StreamingOutput;

import java.sql.SQLException;
import java.time.ZonedDateTime;
import java.util.List;
import java.util.Map;
import java.util.Optional;
import java.util.concurrent.TimeUnit;

import static net.logstash.logback.argument.StructuredArguments.kv;
import static uk.gov.pay.ledger.transaction.search.common.TransactionSearchParamsValidator.validateSearchParams;
import static uk.gov.pay.ledger.transaction.search.common.TransactionSearchParamsValidator.validateSearchParamsForCsv;
import static org.springframework.web.bind.annotation.RequestMethod.GET;
import static org.springframework.web.bind.annotation.RequestMethod.POST;

@RestController
@RequestMapping(value = "/v1/transaction", produces = "application/json; qs=1")
@Tag(name = "Transactions")
public class TransactionResource {

    private static final Logger LOGGER = LoggerFactory.getLogger(TransactionResource.class);
    private static final String ACCOUNT_MANAGER_FIELD_NAME = "account_id";
    private static final String SQL_PROCESSING_WAS_INTERRUPTED_BY_A_CANCEL_REQUEST_FROM_A_CLIENT_PROGRAM_STATE_CODE = "57014";
    private final TransactionService transactionService;
    private final CsvService csvService;
    private final LedgerConfig configuration;

    public TransactionResource(TransactionService transactionService, CsvService csvService, LedgerConfig configuration) {
        this.transactionService = transactionService;
        this.csvService = csvService;
        this.configuration = configuration;
    }

    @RequestMapping(value = "/redact-reference/{transactionExternalId}", method = POST)
    @Timed
    public org.springframework.http.ResponseEntity<Void> redactReference(@PathVariable("transactionExternalId") String transactionExternalId) {
        transactionService.redactReference(transactionExternalId);
        return org.springframework.http.ResponseEntity.ok().<Void>build();
    }

    @RequestMapping(value = "/{transactionExternalId}", method = GET)
    @Timed
    @Operation(
            summary = "Get transaction by external ID",
            responses = {
                    @ApiResponse(responseCode = "200", description = "OK", content = @Content(array = @ArraySchema(schema = @Schema(implementation = TransactionView.class)))),
                    @ApiResponse(responseCode = "400", description = "Missing required query parameters", content = @Content(schema = @Schema(implementation = ErrorResponse.class))),
                    @ApiResponse(responseCode = "500", description = "Internal Server Error for invalid query parameter values")
            }
    )
    public TransactionView getById(@PathVariable("transactionExternalId") String transactionExternalId,
                                   @RequestParam("account_id") String gatewayAccountId,
                                   @RequestParam("override_account_id_restriction") Boolean overrideAccountRestriction,
                                   @RequestParam("transaction_type") TransactionType transactionType,
                                   @RequestParam("parent_external_id") String parentTransactionExternalId,
                                   @RequestParam(value = "status_version", defaultValue = "2") int statusVersion
    ) {
        AccountIdSupplierManager<Optional<TransactionView>> accountIdSupplierManager =
                AccountIdSupplierManager.of(overrideAccountRestriction, gatewayAccountId);

        return accountIdSupplierManager
                .withSupplier((accountId) -> transactionService.getTransactionForGatewayAccount(accountId,
                        transactionExternalId, transactionType,
                        parentTransactionExternalId, statusVersion))
                .withPrivilegedSupplier(() -> transactionService.getTransaction(transactionExternalId, statusVersion))
                .validateAndGet()
                .orElseThrow(() -> new HttpStatusException(404));
    }

    @RequestMapping(value = "/", method = GET)
    @Timed
    @Operation(
            summary = "Search transactions by query params. Same endpoint can be used to download CSV (with  Accept header=\"text/csv\"). Refer to code for details",
            operationId = "search transactions",
            responses = {
                    @ApiResponse(responseCode = "200", description = "OK", content = @Content(array = @ArraySchema(schema = @Schema(implementation = TransactionSearchResponse.class)),  mediaType = "application/json")),
                    @ApiResponse(responseCode = "400", description = "Missing required query parameters", content = @Content(schema = @Schema(implementation = ErrorResponse.class))),
                    @ApiResponse(responseCode = "504", description = "Search query cancelled due to query timeout")
            }
    )
    public TransactionSearchResponse search(@Valid
                                            @Parameter(schema = @Schema(implementation = TransactionSearchParams.class))
                                            @QueryParameters TransactionSearchParams searchParams,
                                            @Parameter(description = "Set to true to list transactions for all accounts.")
                                            @RequestParam("override_account_id_restriction") Boolean overrideAccountRestriction,
                                            @Parameter(description = "Comma delimited gateway account IDs. Required except when override_account_id_restriction=true", example = "1,2", schema = @Schema(type = "string", implementation = String.class))
                                            @RequestParam("account_id") CommaDelimitedSetParameter gatewayAccountIds,
                                            RequestUriInfo uriInfo) {
        try {
            return searchForTransactions(searchParams, overrideAccountRestriction, gatewayAccountIds, uriInfo);
        } catch (DataAccessException e) {
            SQLException sqlException = sqlExceptionOf(e);
            if (sqlException != null && SQL_PROCESSING_WAS_INTERRUPTED_BY_A_CANCEL_REQUEST_FROM_A_CLIENT_PROGRAM_STATE_CODE
                    .equals(sqlException.getSQLState())) {
                // a query specified timeout was reached
                LOGGER.warn("Search query cancelled by client query timeout");
                throw new HttpStatusException("could not get the requested page", 504);
            }
            throw new HttpStatusException();
        }
    }

    @RequestMapping(value = "/", method = GET, produces = "text/csv; qs=.5")
    @Timed
    @Hidden
    public StreamingOutput streamCsv(@Valid @QueryParameters TransactionSearchParams searchParams,
                              @RequestParam("account_id") CommaDelimitedSetParameter gatewayAccountIds,
                              @RequestParam("fee_headers") boolean includeFeeHeaders,
                              @RequestParam("include_additional_fee_headers") boolean includeAdditionalFeeHeaders,
                              @RequestParam("moto_header") boolean includeMotoHeader,
                              RequestUriInfo uriInfo) {
        return outputStream -> {
            TransactionSearchParams csvSearchParams = Optional.ofNullable(searchParams).orElse(new TransactionSearchParams());

            validateSearchParamsForCsv(csvSearchParams, gatewayAccountIds);

            csvSearchParams.overrideMaxDisplaySize((long) configuration.getReportingConfig().getStreamingCsvPageSize());
            csvSearchParams.setAccountIds(gatewayAccountIds.getParameters());

            List<TransactionEntity> page;
            ZonedDateTime startingAfterCreatedDate = null;
            Long startingAfterId = null;
            int count = 0;

            Map<String, Object> headers = csvService.csvHeaderFrom(csvSearchParams, includeFeeHeaders, includeMotoHeader, includeAdditionalFeeHeaders);
            ObjectWriter writer = csvService.writerFrom(headers);
            Stopwatch stopwatch = Stopwatch.createStarted();
            outputStream.write(csvService.csvStringFrom(headers, writer).getBytes());
            do {
                page = transactionService.searchTransactionAfter(csvSearchParams, startingAfterCreatedDate, startingAfterId);
                count += page.size();

                if (!page.isEmpty()) {
                    var lastEntity = page.get(page.size() - 1);
                    startingAfterCreatedDate = lastEntity.getCreatedDate();
                    startingAfterId = lastEntity.getId();

                    outputStream.write(
                            csvService.csvStringFrom(page, writer).getBytes()
                    );
                    outputStream.flush();
                }
            } while (!page.isEmpty());
            outputStream.close();
            long elapsed = stopwatch.stop().elapsed(TimeUnit.MILLISECONDS);
            LOGGER.info("CSV stream took:",
                    kv("time_taken_in_milli_seconds", elapsed),
                    kv("number_of_transactions_streamed", count));
        };
    }

    private TransactionSearchResponse searchForTransactions(TransactionSearchParams searchParams, Boolean overrideAccountRestriction, CommaDelimitedSetParameter commaSeparatedGatewayAccountIds, RequestUriInfo uriInfo) {
        TransactionSearchParams transactionSearchParams = Optional.ofNullable(searchParams)
                .orElse(new TransactionSearchParams());
        validateSearchParams(transactionSearchParams, commaSeparatedGatewayAccountIds);
        List<String> gatewayAccountIds = commaSeparatedGatewayAccountIds != null ? commaSeparatedGatewayAccountIds.getParameters() : List.of();
        AccountIdListSupplierManager<TransactionSearchResponse> accountIdSupplierManager =
                AccountIdListSupplierManager.of(overrideAccountRestriction, gatewayAccountIds);
        return accountIdSupplierManager
                .withSupplier(accountId -> transactionService.searchTransactions(gatewayAccountIds, transactionSearchParams, uriInfo))
                .withPrivilegedSupplier(() -> transactionService.searchTransactions(transactionSearchParams, uriInfo))
                .validateAndGet(ACCOUNT_MANAGER_FIELD_NAME);
    }

    @RequestMapping(value = "{transactionExternalId}/event", method = GET)
    @Timed
    @Operation(
            summary = "Get events for transaction external ID",
            responses = {
                    @ApiResponse(responseCode = "200", description = "OK", content = @Content(schema = @Schema(implementation = TransactionEventResponse.class))),
                    @ApiResponse(responseCode = "422", description = "Missing required query parameters", content = @Content(schema = @Schema(implementation = ErrorResponse.class))),
                    @ApiResponse(responseCode = "404", description = "Not found")
            }
    )
    public TransactionEventResponse events(@Parameter(example = "9np5pocnotgkpp029d5kdfau5f", description = "Transaction external ID")
                                           @PathVariable("transactionExternalId") String transactionExternalId,
                                           @Parameter(example = "1") @RequestParam("gateway_account_id") @NotEmpty String gatewayAccountId,
                                           @Parameter(description = "Set to 'true' to return all events. By default events that do not map to an external state are removed" +
                                                   " and duplicate events mapping to same external state are reduced to one event.", schema = @Schema(defaultValue = "false"))
                                           @RequestParam("include_all_events") boolean includeAllEvents,
                                           @Parameter(description = "Set to '2' to return failed transaction states FAILED_REJECTED/FAILED_EXPIRED/FAILED_CANCELLED" +
                                                   " mapped to declined/timedout/cancelled status respectively." +
                                                   "Otherwise these transaction states will all be mapped to `failed` status", schema = @Schema(defaultValue = "2"))
                                           @RequestParam(value = "status_version", defaultValue = "2") int statusVersion,
                                           RequestUriInfo uriInfo) {
        return transactionService.findTransactionEvents(transactionExternalId, gatewayAccountId, includeAllEvents, statusVersion);
    }

    @RequestMapping(value = "/{parentTransactionExternalId}/transaction", method = GET)
    @Timed
    @Operation(
            summary = "Get transactions (ex: refunds) related to parent transaction (payment)",
            responses = {
                    @ApiResponse(responseCode = "200", description = "OK", content = @Content(schema = @Schema(implementation = TransactionsForTransactionResponse.class))),
                    @ApiResponse(responseCode = "422", description = "Missing required query parameter (gateway_account_id)", content = @Content(schema = @Schema(implementation = ErrorResponse.class))),
                    @ApiResponse(responseCode = "404", description = "Not found")
            }
    )
    public TransactionsForTransactionResponse getTransactionsForParentTransaction(
            @Parameter(example = "d0sk01d9amdk3ks0dk2dj03kd", description = "Parent transaction external ID", required = true)
            @PathVariable("parentTransactionExternalId") String parentTransactionExternalId,
            @Parameter(example = "1", description = "Gateway account ID")
            @RequestParam("gateway_account_id") @NotEmpty String gatewayAccountId,
            @Parameter(example = "REFUND", description = "The type of transactions to return")
            @RequestParam("transaction_type") TransactionType transactionType
    ) {
        return transactionService.getTransactions(parentTransactionExternalId, gatewayAccountId, transactionType);
    }

    @RequestMapping(value = "/gateway-transaction", method = GET)
    @Timed
    @Operation(
            summary = "Get transaction for a gateway transaction ID",
            responses = {
                    @ApiResponse(responseCode = "200", description = "OK", content = @Content(schema = @Schema(implementation = TransactionView.class))),
                    @ApiResponse(responseCode = "422", description = "If payment_provider and/or gateway_transaction_id query parameter is missing", content = @Content(schema = @Schema(implementation = ErrorResponse.class))),
                    @ApiResponse(responseCode = "404", description = "Not found")
            }
    )
    public TransactionView findByGatewayTransactionId(@Parameter(example = "a14f0926-b44d-4160-8184-1b1f66e576ab", description = "Transaction ID from payment provider", required = true)
                                                      @RequestParam("gateway_transaction_id") @NotEmpty String gatewayTransactionId,
                                                      @Parameter(example = "sandbox", required = true) @RequestParam("payment_provider") @NotEmpty String paymentProvider
    ) {
        return transactionService.findByGatewayTransactionId(gatewayTransactionId, paymentProvider)
                .orElseThrow(() -> new HttpStatusException(404));
    }

    private static SQLException sqlExceptionOf(Throwable throwable) {
        for (Throwable cause = throwable; cause != null; cause = cause.getCause()) {
            if (cause instanceof SQLException sqlException) {
                return sqlException;
            }
        }
        return null;
    }
}

