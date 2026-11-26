package uk.gov.pay.ledger.transaction.resource;

import com.fasterxml.jackson.databind.ObjectWriter;
import com.google.common.base.Stopwatch;
import io.swagger.v3.oas.annotations.Operation;
import io.swagger.v3.oas.annotations.Parameter;
import io.swagger.v3.oas.annotations.media.ArraySchema;
import io.swagger.v3.oas.annotations.media.Content;
import io.swagger.v3.oas.annotations.media.Schema;
import io.swagger.v3.oas.annotations.responses.ApiResponse;
import io.swagger.v3.oas.annotations.tags.Tag;
import jakarta.servlet.http.HttpServletResponse;
import jakarta.validation.Valid;
import jakarta.validation.constraints.NotEmpty;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.dao.DataAccessException;
import org.springframework.http.HttpHeaders;
import org.springframework.http.HttpStatus;
import org.springframework.http.MediaType;
import org.springframework.http.ResponseEntity;
import org.springframework.web.HttpMediaTypeNotAcceptableException;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.PathVariable;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.RequestHeader;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RestController;
import org.springframework.web.server.ResponseStatusException;
import uk.gov.pay.ledger.app.LedgerConfig;
import uk.gov.pay.ledger.app.web.MediaTypeSelector;
import uk.gov.pay.ledger.app.web.MediaTypeSelector.Producible;
import uk.gov.pay.ledger.app.web.QueryParam;
import uk.gov.pay.ledger.app.web.QueryParams;
import uk.gov.pay.ledger.exception.ErrorResponse;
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
import uk.gov.pay.ledger.util.pagination.RequestUri;

import java.io.IOException;
import java.io.OutputStream;
import java.sql.SQLException;
import java.time.ZonedDateTime;
import java.util.List;
import java.util.Map;
import java.util.Optional;
import java.util.concurrent.TimeUnit;

import static net.logstash.logback.argument.StructuredArguments.kv;
import static uk.gov.pay.ledger.transaction.search.common.TransactionSearchParamsValidator.validateSearchParams;
import static uk.gov.pay.ledger.transaction.search.common.TransactionSearchParamsValidator.validateSearchParamsForCsv;

@RestController
@RequestMapping("/v1/transaction")
@Tag(name = "Transactions")
public class TransactionResource {

    private static final Logger LOGGER = LoggerFactory.getLogger(TransactionResource.class);
    private static final String ACCOUNT_MANAGER_FIELD_NAME = "account_id";
    private static final String SQL_PROCESSING_WAS_INTERRUPTED_BY_A_CANCEL_REQUEST_FROM_A_CLIENT_PROGRAM_STATE_CODE = "57014";
    private static final MediaType TEXT_CSV = MediaType.parseMediaType("text/csv");
    private static final List<Producible> SEARCH_MEDIA_TYPES = List.of(
            new Producible(MediaType.APPLICATION_JSON, 1), new Producible(TEXT_CSV, .5));

    private final TransactionService transactionService;
    private final CsvService csvService;
    private final LedgerConfig configuration;
    private final MediaTypeSelector mediaTypeSelector;

    public TransactionResource(TransactionService transactionService, CsvService csvService,
                               LedgerConfig configuration, MediaTypeSelector mediaTypeSelector) {
        this.transactionService = transactionService;
        this.csvService = csvService;
        this.configuration = configuration;
        this.mediaTypeSelector = mediaTypeSelector;
    }

    @PostMapping(path = "/redact-reference/{transactionExternalId}", produces = MediaType.APPLICATION_JSON_VALUE)
    public ResponseEntity<Void> redactReference(@PathVariable("transactionExternalId") String transactionExternalId) {
        transactionService.redactReference(transactionExternalId);
        return ResponseEntity.ok().build();
    }

    @GetMapping(path = "/{transactionExternalId}", produces = MediaType.APPLICATION_JSON_VALUE)
    @Operation(
            summary = "Get transaction by external ID",
            responses = {
                    @ApiResponse(responseCode = "200", description = "OK", content = @Content(array = @ArraySchema(schema = @Schema(implementation = TransactionView.class)))),
                    @ApiResponse(responseCode = "400", description = "Missing required query parameters", content = @Content(schema = @Schema(implementation = ErrorResponse.class))),
                    @ApiResponse(responseCode = "500", description = "Internal Server Error for invalid query parameter values")
            }
    )
    public TransactionView getById(@PathVariable("transactionExternalId") String transactionExternalId,
                                   @QueryParam("account_id") String gatewayAccountId,
                                   @QueryParam("override_account_id_restriction") Boolean overrideAccountRestriction,
                                   @QueryParam("transaction_type") TransactionType transactionType,
                                   @QueryParam("parent_external_id") String parentTransactionExternalId,
                                   @QueryParam(value = "status_version", defaultValue = "2") int statusVersion
    ) {
        AccountIdSupplierManager<Optional<TransactionView>> accountIdSupplierManager =
                AccountIdSupplierManager.of(overrideAccountRestriction, gatewayAccountId);

        return accountIdSupplierManager
                .withSupplier((accountId) -> transactionService.getTransactionForGatewayAccount(accountId,
                        transactionExternalId, transactionType,
                        parentTransactionExternalId, statusVersion))
                .withPrivilegedSupplier(() -> transactionService.getTransaction(transactionExternalId, statusVersion))
                .validateAndGet()
                .orElseThrow(() -> new ResponseStatusException(HttpStatus.NOT_FOUND));
    }

    @GetMapping
    @Operation(
            summary = "Search transactions by query params. Same endpoint can be used to download CSV (with  Accept header=\"text/csv\"). Refer to code for details",
            operationId = "search transactions",
            responses = {
                    @ApiResponse(responseCode = "200", description = "OK", content = @Content(array = @ArraySchema(schema = @Schema(implementation = TransactionSearchResponse.class)), mediaType = "application/json")),
                    @ApiResponse(responseCode = "400", description = "Missing required query parameters", content = @Content(schema = @Schema(implementation = ErrorResponse.class))),
                    @ApiResponse(responseCode = "504", description = "Search query cancelled due to query timeout")
            }
    )
    public ResponseEntity<Object> search(@Valid
                                         @Parameter(schema = @Schema(implementation = TransactionSearchParams.class))
                                         @QueryParams TransactionSearchParams searchParams,
                                         @Parameter(description = "Set to true to list transactions for all accounts.")
                                         @QueryParam("override_account_id_restriction") Boolean overrideAccountRestriction,
                                         @Parameter(description = "Comma delimited gateway account IDs. Required except when override_account_id_restriction=true", example = "1,2", schema = @Schema(type = "string", implementation = String.class))
                                         @QueryParam("account_id") CommaDelimitedSetParameter gatewayAccountIds,
                                         @QueryParam("fee_headers") boolean includeFeeHeaders,
                                         @QueryParam("include_additional_fee_headers") boolean includeAdditionalFeeHeaders,
                                         @QueryParam("moto_header") boolean includeMotoHeader,
                                         @RequestHeader(value = HttpHeaders.ACCEPT, required = false) String accept,
                                         RequestUri requestUri,
                                         HttpServletResponse response)
            throws HttpMediaTypeNotAcceptableException, IOException {
        MediaType mediaType = mediaTypeSelector.select(accept, SEARCH_MEDIA_TYPES);

        if (TEXT_CSV.equalsTypeAndSubtype(mediaType)) {
            streamCsv(searchParams, gatewayAccountIds, includeFeeHeaders, includeAdditionalFeeHeaders,
                    includeMotoHeader, mediaType, response);
            return null;
        }

        try {
            return ResponseEntity.ok()
                    .contentType(mediaType)
                    .body(searchForTransactions(searchParams, overrideAccountRestriction, gatewayAccountIds,
                            requestUri));
        } catch (DataAccessException e) {
            if (e.getRootCause() instanceof SQLException sqlException
                    && SQL_PROCESSING_WAS_INTERRUPTED_BY_A_CANCEL_REQUEST_FROM_A_CLIENT_PROGRAM_STATE_CODE
                    .equals(sqlException.getSQLState())) {
                // a query specified timeout was reached
                LOGGER.warn("Search query cancelled by client query timeout");
                throw new ResponseStatusException(HttpStatus.GATEWAY_TIMEOUT, "could not get the requested page");
            }
            throw new ResponseStatusException(HttpStatus.INTERNAL_SERVER_ERROR);
        }
    }

    private void streamCsv(TransactionSearchParams searchParams,
                           CommaDelimitedSetParameter gatewayAccountIds,
                           boolean includeFeeHeaders,
                           boolean includeAdditionalFeeHeaders,
                           boolean includeMotoHeader,
                           MediaType mediaType,
                           HttpServletResponse response) throws IOException {
        TransactionSearchParams csvSearchParams = Optional.ofNullable(searchParams).orElse(new TransactionSearchParams());

        validateSearchParamsForCsv(csvSearchParams, gatewayAccountIds);

        csvSearchParams.overrideMaxDisplaySize((long) configuration.getReportingConfig().getStreamingCsvPageSize());
        csvSearchParams.setAccountIds(gatewayAccountIds.getParameters());

        Map<String, Object> headers = csvService.csvHeaderFrom(csvSearchParams, includeFeeHeaders, includeMotoHeader, includeAdditionalFeeHeaders);
        ObjectWriter writer = csvService.writerFrom(headers);

        response.setStatus(HttpStatus.OK.value());
        response.setContentType(mediaType.toString());

        List<TransactionEntity> page;
        ZonedDateTime startingAfterCreatedDate = null;
        Long startingAfterId = null;
        int count = 0;

        OutputStream outputStream = response.getOutputStream();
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
    }

    private TransactionSearchResponse searchForTransactions(TransactionSearchParams searchParams, Boolean overrideAccountRestriction, CommaDelimitedSetParameter commaSeparatedGatewayAccountIds, RequestUri requestUri) {
        TransactionSearchParams transactionSearchParams = Optional.ofNullable(searchParams)
                .orElse(new TransactionSearchParams());
        validateSearchParams(transactionSearchParams, commaSeparatedGatewayAccountIds);
        List<String> gatewayAccountIds = commaSeparatedGatewayAccountIds != null ? commaSeparatedGatewayAccountIds.getParameters() : List.of();
        AccountIdListSupplierManager<TransactionSearchResponse> accountIdSupplierManager =
                AccountIdListSupplierManager.of(overrideAccountRestriction, gatewayAccountIds);
        return accountIdSupplierManager
                .withSupplier(accountId -> transactionService.searchTransactions(gatewayAccountIds, transactionSearchParams, requestUri))
                .withPrivilegedSupplier(() -> transactionService.searchTransactions(transactionSearchParams, requestUri))
                .validateAndGet(ACCOUNT_MANAGER_FIELD_NAME);
    }

    @GetMapping(path = "/{transactionExternalId}/event", produces = MediaType.APPLICATION_JSON_VALUE)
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
                                           @Parameter(example = "1") @QueryParam("gateway_account_id") @NotEmpty String gatewayAccountId,
                                           @Parameter(description = "Set to 'true' to return all events. By default events that do not map to an external state are removed" +
                                                   " and duplicate events mapping to same external state are reduced to one event.", schema = @Schema(defaultValue = "false"))
                                           @QueryParam("include_all_events") boolean includeAllEvents,
                                           @Parameter(description = "Set to '2' to return failed transaction states FAILED_REJECTED/FAILED_EXPIRED/FAILED_CANCELLED" +
                                                   " mapped to declined/timedout/cancelled status respectively." +
                                                   "Otherwise these transaction states will all be mapped to `failed` status", schema = @Schema(defaultValue = "2"))
                                           @QueryParam(value = "status_version", defaultValue = "2") int statusVersion) {
        return transactionService.findTransactionEvents(transactionExternalId, gatewayAccountId, includeAllEvents, statusVersion);
    }

    @GetMapping(path = "/{parentTransactionExternalId}/transaction", produces = MediaType.APPLICATION_JSON_VALUE)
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
            @QueryParam("gateway_account_id") @NotEmpty String gatewayAccountId,
            @Parameter(example = "REFUND", description = "The type of transactions to return")
            @QueryParam("transaction_type") TransactionType transactionType
    ) {
        return transactionService.getTransactions(parentTransactionExternalId, gatewayAccountId, transactionType);
    }

    @GetMapping(path = "/gateway-transaction", produces = MediaType.APPLICATION_JSON_VALUE)
    @Operation(
            summary = "Get transaction for a gateway transaction ID",
            responses = {
                    @ApiResponse(responseCode = "200", description = "OK", content = @Content(schema = @Schema(implementation = TransactionView.class))),
                    @ApiResponse(responseCode = "422", description = "If payment_provider and/or gateway_transaction_id query parameter is missing", content = @Content(schema = @Schema(implementation = ErrorResponse.class))),
                    @ApiResponse(responseCode = "404", description = "Not found")
            }
    )
    public TransactionView findByGatewayTransactionId(@Parameter(example = "a14f0926-b44d-4160-8184-1b1f66e576ab", description = "Transaction ID from payment provider", required = true)
                                                      @QueryParam("gateway_transaction_id") @NotEmpty String gatewayTransactionId,
                                                      @Parameter(example = "sandbox", required = true) @QueryParam("payment_provider") @NotEmpty String paymentProvider
    ) {
        return transactionService.findByGatewayTransactionId(gatewayTransactionId, paymentProvider)
                .orElseThrow(() -> new ResponseStatusException(HttpStatus.NOT_FOUND));
    }
}
