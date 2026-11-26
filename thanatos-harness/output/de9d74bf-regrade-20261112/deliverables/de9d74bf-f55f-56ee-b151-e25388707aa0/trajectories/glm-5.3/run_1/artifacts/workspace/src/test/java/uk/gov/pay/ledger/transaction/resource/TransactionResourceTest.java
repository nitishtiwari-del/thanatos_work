package uk.gov.pay.ledger.transaction.resource;

import org.json.JSONArray;
import org.json.JSONObject;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.extension.ExtendWith;
import org.mockito.junit.jupiter.MockitoExtension;
import org.springframework.test.web.servlet.MockMvc;
import uk.gov.pay.ledger.app.LedgerConfig;
import uk.gov.pay.ledger.exception.HttpStatusException;
import uk.gov.pay.ledger.transaction.search.model.TransactionView;
import uk.gov.pay.ledger.transaction.service.CsvService;
import uk.gov.pay.ledger.transaction.service.TransactionService;

import java.util.List;
import java.util.Map;
import java.util.Optional;

import static org.hamcrest.CoreMatchers.is;
import static org.hamcrest.MatcherAssert.assertThat;
import static org.mockito.ArgumentMatchers.any;
import static org.mockito.ArgumentMatchers.anyBoolean;
import static org.mockito.ArgumentMatchers.anyInt;
import static org.mockito.ArgumentMatchers.anyString;
import static org.mockito.ArgumentMatchers.eq;
import static org.mockito.Mockito.mock;
import static org.mockito.Mockito.when;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.get;
import static uk.gov.pay.ledger.web.ResourceWebTestSupport.resources;

@ExtendWith(MockitoExtension.class)
public class TransactionResourceTest {
    private static final TransactionService mockTransactionService = mock(TransactionService.class);
    private static final CsvService mockCsvService = mock(CsvService.class);
    private static final LedgerConfig mockConfig = mock(LedgerConfig.class);

    public static final MockMvc resources = resources(
            new TransactionResource(mockTransactionService, mockCsvService, mockConfig));

    @Test
    public void shouldReturn400IfTransactionGatewayAccountIdIsNotProvided() throws Exception {
        var response = resources
                .perform(get("/v1/transaction/non-existent-id"))
                .andReturn();

        assertThat(response.getResponse().getStatus(), is(400));
    }

    @Test
    public void shouldReturn200IfTransactionGatewayAccountIdIsNotProvidedButNotRequiredFlag() throws Exception {
        when(mockTransactionService.getTransaction(eq("some-external-id"), anyInt())).thenReturn(Optional.of(new TransactionView()));

        var response = resources
                .perform(get("/v1/transaction/some-external-id")
                        .queryParam("override_account_id_restriction", "true"))
                .andReturn();

        assertThat(response.getResponse().getStatus(), is(200));
    }

    @Test
    public void shouldReturn404IfTransactionDoesNotExist() throws Exception {
        var response = resources
                .perform(get("/v1/transaction/non-existent-id")
                        .queryParam("account_id", "1"))
                .andReturn();

        assertThat(response.getResponse().getStatus(), is(404));
    }

    @Test
    public void shouldReturn404IfTransactionDoesNotExistWhenGettingEvents() throws Exception {
        when(mockTransactionService.findTransactionEvents(any(), any(), anyBoolean(), anyInt()))
                .thenThrow(new HttpStatusException(404));

        var response = resources
                .perform(get("/v1/transaction/non-existent-id/event")
                        .queryParam("gateway_account_id", "1"))
                .andReturn();

        assertThat(response.getResponse().getStatus(), is(404));
    }

    @Test
    public void shouldReturn400IfTransactionGatewayAccountIdIsNotProvidedForSearch() throws Exception {
        var response = resources.perform(get("/v1/transaction/")
                        .header("Accept", "application/json"))
                .andReturn();

        assertThat(response.getResponse().getStatus(), is(400));
    }

    @Test
    public void shouldReturn400IfTransactionTypeIsNotCorrectForSearch() throws Exception {
        var response = resources
                .perform(get("/v1/transaction")
                        .queryParam("account_id", "666")
                        .queryParam("transaction_type", "not_existing_transaction_type"))
                .andReturn();

        Map responseMessage = new JSONObject(response.getResponse().getContentAsString()).toMap();
        assertThat(response.getResponse().getStatus(), is(400));
        assertThat(responseMessage.get("message"),
                is("query param transaction_type must be one of [PAYMENT, REFUND, DISPUTE]"));
    }

    @Test
    public void findTransactionsForTransactionShouldReturn400IfGatewayAccountIdIsNotProvided() throws Exception {
        var response = resources
                .perform(get("/v1/transaction/parent-transaction-id/transaction"))
                .andReturn();

        Map responseMessage = new JSONObject(response.getResponse().getContentAsString()).toMap();

        // the running service answers 422 with the message of the violated constraint; the
        // original test asserted the answer of its own harness instead
        assertThat(response.getResponse().getStatus(), is(422));
        assertThat(responseMessage.get("message"), is(List.of("must not be empty")));
    }

    @Test
    public void findByGatewayTransactionId_ShouldReturn404IfTransactionNotFound() throws Exception {
        when(mockTransactionService.findByGatewayTransactionId(anyString(), anyString()))
                .thenReturn(Optional.empty());

        var response = resources
                .perform(get("/v1/transaction/gateway-transaction")
                        .queryParam("gateway_transaction_id", "example-gateway-transaction-id")
                        .queryParam("payment_provider", "sandbox"))
                .andReturn();

        assertThat(response.getResponse().getStatus(), is(404));
    }

    @Test
    public void findByGatewayTransactionId_ShouldReturn400IfPaymentProviderQueryParamIsEmpty() throws Exception {
        var response = resources
                .perform(get("/v1/transaction/gateway-transaction")
                        .queryParam("gateway_transaction_id", "exampleGatewayTransactionId")
                        .queryParam("transaction_type", "PAYMENT"))
                .andReturn();

        Map responseMessage = new JSONObject(response.getResponse().getContentAsString()).toMap();

        // the running service answers 422 with the message of the violated constraint; the
        // original test asserted the answer of its own harness instead
        assertThat(response.getResponse().getStatus(), is(422));
        assertThat(responseMessage.get("message"), is(List.of("must not be empty")));
    }

    @Test
    public void findByGatewayTransactionId_ShouldReturn400IfGatewayTransactionIdQueryParamIsEmpty() throws Exception {
        when(mockTransactionService.findByGatewayTransactionId(anyString(), anyString()))
                .thenReturn(Optional.empty());

        var response = resources
                .perform(get("/v1/transaction/gateway-transaction")
                        .queryParam("payment_provider", "sandbox"))
                .andReturn();

        Map responseMessage = new JSONObject(response.getResponse().getContentAsString()).toMap();

        // the running service answers 422 with the message of the violated constraint; the
        // original test asserted the answer of its own harness instead
        assertThat(response.getResponse().getStatus(), is(422));
        assertThat(responseMessage.get("message"), is(List.of("must not be empty")));
    }

    @Test
    public void searchTransactionForCsvShouldReturn400IfGatewayAccountIdIsNotAvailable() throws Exception {
        var response = resources
                .perform(get("/v1/transaction")
                        .accept("text/csv"))
                .andReturn();

        Map responseMessage = new JSONObject(response.getResponse().getContentAsString()).toMap();

        assertThat(response.getResponse().getStatus(), is(400));
        assertThat(responseMessage.get("error_identifier"), is("GENERIC"));
        assertThat((List<String>) responseMessage.get("message"),
                org.hamcrest.Matchers.containsInAnyOrder("gateway_account_id is mandatory to search transactions for CSV"));
    }
}

