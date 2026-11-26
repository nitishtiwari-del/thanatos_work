package uk.gov.pay.ledger.report.resource;

import org.junit.jupiter.api.Test;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.boot.test.autoconfigure.web.servlet.WebMvcTest;
import org.springframework.test.context.ContextConfiguration;
import org.springframework.test.context.bean.override.mockito.MockitoBean;
import org.springframework.test.web.servlet.MockMvc;
import uk.gov.pay.ledger.app.LedgerApp;
import uk.gov.pay.ledger.report.entity.TransactionSummaryResult;
import uk.gov.pay.ledger.report.entity.TransactionsStatisticsResult;
import uk.gov.pay.ledger.report.params.TransactionSummaryParams;
import uk.gov.pay.ledger.report.service.ReportService;

import java.util.Map;

import static org.hamcrest.Matchers.containsString;
import static org.mockito.Mockito.when;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.get;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.content;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.status;

@WebMvcTest(ReportResource.class)
@ContextConfiguration(classes = LedgerApp.class)
public class ReportResourceTest {

    @Autowired
    private MockMvc mockMvc;

    @MockitoBean
    private ReportService reportService;

    @Test
    public void getPaymentsByState_shouldReturn400IfGatewayAccountIsNotProvided() throws Exception {
        mockMvc.perform(get("/v1/report/payments_by_state"))
                .andExpect(status().isBadRequest())
                .andExpect(content().string(containsString("Field [account_id] cannot be empty")));
    }

    @Test
    public void getPaymentsByState_shouldReturn200IfGatewayAccountIdIsNotProvidedButNotRequiredFlag()
            throws Exception {
        when(reportService.getPaymentCountsByState(new TransactionSummaryParams()))
                .thenReturn(Map.of("blah", 1L));

        mockMvc.perform(get("/v1/report/payments_by_state")
                        .param("override_account_id_restriction", "true"))
                .andExpect(status().isOk());
    }

    @Test
    public void getPaymentsByState_shouldReturn422IfFromDateInvalid() throws Exception {
        mockMvc.perform(get("/v1/report/payments_by_state")
                        .param("account_id", "abc123")
                        .param("from_date", "invalid"))
                .andExpect(status().isUnprocessableEntity())
                .andExpect(content().string(
                        containsString("Invalid attribute value: from_date. Must be a valid date")));
    }

    @Test
    public void getPaymentsByState_shouldReturn422IfToDateInvalid() throws Exception {
        mockMvc.perform(get("/v1/report/payments_by_state")
                        .param("account_id", "abc123")
                        .param("to_date", "invalid"))
                .andExpect(status().isUnprocessableEntity())
                .andExpect(content().string(
                        containsString("Invalid attribute value: to_date. Must be a valid date")));
    }

    @Test
    public void getPaymentsStatistics_shouldReturn400IfGatewayAccountIsNotProvided() throws Exception {
        mockMvc.perform(get("/v1/report/transactions-summary")
                        .param("override_from_date_validation", "true"))
                .andExpect(status().isBadRequest())
                .andExpect(content().string(containsString("Field [account_id] cannot be empty")));
    }

    @Test
    public void getTransactionSummary_shouldReturn200IfGatewayAccountIdIsNotProvidedButNotRequiredFlag()
            throws Exception {
        when(reportService.getTransactionsSummary(new TransactionSummaryParams()))
                .thenReturn(new TransactionSummaryResult(new TransactionsStatisticsResult(200L, 20000L),
                        new TransactionsStatisticsResult(0L, 0L), new TransactionsStatisticsResult(0L, 0L),
                        20000L));

        mockMvc.perform(get("/v1/report/transactions-summary")
                        .param("override_account_id_restriction", "true")
                        .param("override_from_date_validation", "true"))
                .andExpect(status().isOk());
    }

    @Test
    public void getTransactionSummary_shouldReturn422IfFromDateInvalid() throws Exception {
        mockMvc.perform(get("/v1/report/transactions-summary")
                        .param("account_id", "abc123")
                        .param("from_date", "invalid"))
                .andExpect(status().isUnprocessableEntity())
                .andExpect(content().string(
                        containsString("Invalid attribute value: from_date. Must be a valid date")));
    }

    @Test
    public void getTransactionSummary_shouldReturn422IfToDateInvalid() throws Exception {
        mockMvc.perform(get("/v1/report/transactions-summary")
                        .param("account_id", "abc123")
                        .param("from_date", "2022-03-29T00:00:00Z")
                        .param("to_date", "invalid"))
                .andExpect(status().isUnprocessableEntity())
                .andExpect(content().string(
                        containsString("Invalid attribute value: to_date. Must be a valid date")));
    }

    @Test
    public void getTransactionsByHour_shouldReturn400IfDatesAreNotProvided() throws Exception {
        mockMvc.perform(get("/v1/report/transactions-by-hour"))
                .andExpect(status().isBadRequest())
                .andExpect(content().string(containsString("from_date and to_date must be specified")));
    }
}
