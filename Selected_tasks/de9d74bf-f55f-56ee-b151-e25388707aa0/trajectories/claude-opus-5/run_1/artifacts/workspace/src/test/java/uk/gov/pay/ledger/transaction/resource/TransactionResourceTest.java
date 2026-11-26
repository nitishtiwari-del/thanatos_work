package uk.gov.pay.ledger.transaction.resource;

import org.junit.jupiter.api.Test;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.boot.test.autoconfigure.web.servlet.WebMvcTest;
import org.springframework.test.context.ContextConfiguration;
import org.springframework.context.annotation.Import;
import org.springframework.http.HttpStatus;
import org.springframework.test.context.bean.override.mockito.MockitoBean;
import org.springframework.test.web.servlet.MockMvc;
import org.springframework.web.server.ResponseStatusException;
import uk.gov.pay.ledger.app.LedgerApp;
import uk.gov.pay.ledger.app.LedgerConfig;
import uk.gov.pay.ledger.app.config.ReportingConfig;
import uk.gov.pay.ledger.app.web.MediaTypeSelector;
import uk.gov.pay.ledger.transaction.search.model.TransactionView;
import uk.gov.pay.ledger.transaction.service.CsvService;
import uk.gov.pay.ledger.transaction.service.TransactionService;

import java.util.Optional;

import static org.hamcrest.Matchers.containsString;
import static org.mockito.ArgumentMatchers.any;
import static org.mockito.ArgumentMatchers.anyBoolean;
import static org.mockito.ArgumentMatchers.anyInt;
import static org.mockito.ArgumentMatchers.anyString;
import static org.mockito.ArgumentMatchers.eq;
import static org.mockito.Mockito.when;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.get;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.content;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.status;

@WebMvcTest(TransactionResource.class)
@ContextConfiguration(classes = LedgerApp.class)
@Import(MediaTypeSelector.class)
public class TransactionResourceTest {

    @Autowired
    private MockMvc mockMvc;

    @MockitoBean
    private TransactionService transactionService;

    @MockitoBean
    private CsvService csvService;

    @MockitoBean
    private LedgerConfig ledgerConfig;

    @Test
    public void shouldReturn400IfTransactionGatewayAccountIdIsNotProvided() throws Exception {
        mockMvc.perform(get("/v1/transaction/non-existent-id"))
                .andExpect(status().isBadRequest())
                .andExpect(content().string(containsString("Field [account_id] cannot be empty")));
    }

    @Test
    public void shouldReturn200IfTransactionGatewayAccountIdIsNotProvidedButNotRequiredFlag() throws Exception {
        when(transactionService.getTransaction(eq("some-external-id"), anyInt()))
                .thenReturn(Optional.of(new TransactionView()));

        mockMvc.perform(get("/v1/transaction/some-external-id")
                        .param("override_account_id_restriction", "true"))
                .andExpect(status().isOk());
    }

    @Test
    public void shouldReturn404IfTransactionDoesNotExist() throws Exception {
        when(transactionService.getTransactionForGatewayAccount(any(), any(), any(), any(), anyInt()))
                .thenReturn(Optional.empty());

        mockMvc.perform(get("/v1/transaction/non-existent-id").param("account_id", "1"))
                .andExpect(status().isNotFound());
    }

    @Test
    public void shouldReturn404IfTransactionDoesNotExistWhenGettingEvents() throws Exception {
        when(transactionService.findTransactionEvents(any(), any(), anyBoolean(), anyInt()))
                .thenThrow(new ResponseStatusException(HttpStatus.NOT_FOUND, "Not found"));

        mockMvc.perform(get("/v1/transaction/non-existent-id/event").param("gateway_account_id", "1"))
                .andExpect(status().isNotFound());
    }

    @Test
    public void shouldReturn400IfTransactionGatewayAccountIdIsNotProvidedForSearch() throws Exception {
        mockMvc.perform(get("/v1/transaction/").accept("application/json"))
                .andExpect(status().isBadRequest())
                .andExpect(content().string(containsString("Field [account_id] cannot be empty")));
    }

    @Test
    public void shouldReturn400IfTransactionTypeIsNotCorrectForSearch() throws Exception {
        mockMvc.perform(get("/v1/transaction")
                        .param("account_id", "666")
                        .param("transaction_type", "not_existing_transaction_type"))
                .andExpect(status().isBadRequest())
                .andExpect(content().string(containsString(
                        "query param transaction_type must be one of [PAYMENT, REFUND, DISPUTE]")));
    }

    @Test
    public void findTransactionsForTransactionShouldReturn422IfGatewayAccountIdIsNotProvided() throws Exception {
        mockMvc.perform(get("/v1/transaction/parent-transaction-id/transaction"))
                .andExpect(status().isUnprocessableEntity())
                .andExpect(content().string(containsString("must not be empty")));
    }

    @Test
    public void findByGatewayTransactionId_ShouldReturn404IfTransactionNotFound() throws Exception {
        when(transactionService.findByGatewayTransactionId(anyString(), anyString()))
                .thenReturn(Optional.empty());

        mockMvc.perform(get("/v1/transaction/gateway-transaction")
                        .param("gateway_transaction_id", "example-gateway-transaction-id")
                        .param("payment_provider", "sandbox"))
                .andExpect(status().isNotFound());
    }

    @Test
    public void findByGatewayTransactionId_ShouldReturn422IfPaymentProviderQueryParamIsEmpty() throws Exception {
        mockMvc.perform(get("/v1/transaction/gateway-transaction")
                        .param("gateway_transaction_id", "exampleGatewayTransactionId"))
                .andExpect(status().isUnprocessableEntity())
                .andExpect(content().string(containsString("must not be empty")));
    }

    @Test
    public void findByGatewayTransactionId_ShouldReturn422IfGatewayTransactionIdQueryParamIsEmpty()
            throws Exception {
        mockMvc.perform(get("/v1/transaction/gateway-transaction")
                        .param("payment_provider", "sandbox"))
                .andExpect(status().isUnprocessableEntity())
                .andExpect(content().string(containsString("must not be empty")));
    }

    @Test
    public void searchTransactionForCsvShouldReturn400IfGatewayAccountIdIsNotAvailable() throws Exception {
        when(ledgerConfig.getReportingConfig()).thenReturn(new ReportingConfig());

        mockMvc.perform(get("/v1/transaction").accept("text/csv"))
                .andExpect(status().isBadRequest())
                .andExpect(content().string(containsString("\"error_identifier\":\"GENERIC\"")))
                .andExpect(content().string(containsString(
                        "gateway_account_id is mandatory to search transactions for CSV")));
    }
}
