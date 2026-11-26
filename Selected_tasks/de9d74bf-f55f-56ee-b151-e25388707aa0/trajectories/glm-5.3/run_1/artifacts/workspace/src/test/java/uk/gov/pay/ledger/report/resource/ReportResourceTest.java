package uk.gov.pay.ledger.report.resource;

import org.json.JSONObject;
import org.junit.jupiter.api.Test;
import org.springframework.test.web.servlet.MockMvc;
import uk.gov.pay.ledger.report.entity.TransactionSummaryResult;
import uk.gov.pay.ledger.report.entity.TransactionsStatisticsResult;
import uk.gov.pay.ledger.report.params.TransactionSummaryParams;
import uk.gov.pay.ledger.report.service.ReportService;

import java.util.List;
import java.util.Map;

import static org.hamcrest.MatcherAssert.assertThat;
import static org.hamcrest.Matchers.is;
import static org.mockito.Mockito.mock;
import static org.mockito.Mockito.when;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.get;
import static uk.gov.pay.ledger.web.ResourceWebTestSupport.resources;

public class ReportResourceTest {

    private static final ReportService mockReportService = mock(ReportService.class);

    public static MockMvc resources = resources(new ReportResource(mockReportService));

    @Test
    public void getPaymentsByState_shouldReturn400IfGatewayAccountIsNotProvided() throws Exception {
        var response = resources.perform(get("/v1/report/payments_by_state")).andReturn();

        assertThat(response.getResponse().getStatus(), is(400));

        Map responseMap = new JSONObject(response.getResponse().getContentAsString()).toMap();
        assertThat(responseMap.get("message"), is(List.of("Field [account_id] cannot be empty")));
    }

    @Test
    public void getPaymentsByState_shouldReturn200IfGatewayAccountIdIsNotProvidedButNotRequiredFlag() throws Exception {
        when(mockReportService.getPaymentCountsByState(new TransactionSummaryParams()))
                .thenReturn(Map.of("blah", 1L));

        var response = resources.perform(get("/v1/report/payments_by_state")
                        .queryParam("override_account_id_restriction", "true"))
                .andReturn();

        assertThat(response.getResponse().getStatus(), is(200));
    }

    @Test
    public void getPaymentsByState_shouldReturn422IfFromDateInvalid() throws Exception {
        var response = resources.perform(get("/v1/report/payments_by_state")
                        .queryParam("account_id", "abc123")
                        .queryParam("from_date", "invalid"))
                .andReturn();

        assertThat(response.getResponse().getStatus(), is(422));

        Map responseMap = new JSONObject(response.getResponse().getContentAsString()).toMap();
        assertThat(responseMap.get("message"),
                is(List.of("Invalid attribute value: from_date. Must be a valid date")));
    }

    @Test
    public void getPaymentsByState_shouldReturn422IfToDateInvalid() throws Exception {
        var response = resources.perform(get("/v1/report/payments_by_state")
                        .queryParam("account_id", "abc123")
                        .queryParam("to_date", "invalid"))
                .andReturn();

        assertThat(response.getResponse().getStatus(), is(422));

        Map responseMap = new JSONObject(response.getResponse().getContentAsString()).toMap();
        assertThat(responseMap.get("message"),
                is(List.of("Invalid attribute value: to_date. Must be a valid date")));
    }

    @Test
    public void getPaymentsStatistics_shouldReturn400IfGatewayAccountIsNotProvided() throws Exception {
        var response = resources.perform(get("/v1/report/transactions-summary")
                        .queryParam("override_from_date_validation", "true"))
                .andReturn();

        assertThat(response.getResponse().getStatus(), is(400));

        Map responseMap = new JSONObject(response.getResponse().getContentAsString()).toMap();
        assertThat(responseMap.get("message"), is(List.of("Field [account_id] cannot be empty")));
    }

    @Test
    public void getTransactionSummary_shouldReturn200IfGatewayAccountIdIsNotProvidedButNotRequiredFlag() throws Exception {
        when(mockReportService.getTransactionsSummary(new TransactionSummaryParams()))
                .thenReturn(new TransactionSummaryResult(new TransactionsStatisticsResult(200L, 20000L), new TransactionsStatisticsResult(0L, 0L), new TransactionsStatisticsResult(0L, 0L), 20000L));

        var response = resources.perform(get("/v1/report/transactions-summary")
                        .queryParam("override_account_id_restriction", "true")
                        .queryParam("override_from_date_validation", "true"))
                .andReturn();

        assertThat(response.getResponse().getStatus(), is(200));
    }

    @Test
    public void getTransactionSummary_shouldReturn422IfFromDateInvalid() throws Exception {
        var response = resources.perform(get("/v1/report/transactions-summary")
                        .queryParam("account_id", "abc123")
                        .queryParam("from_date", "invalid"))
                .andReturn();

        assertThat(response.getResponse().getStatus(), is(422));

        Map responseMap = new JSONObject(response.getResponse().getContentAsString()).toMap();
        assertThat(responseMap.get("message"),
                is(List.of("Invalid attribute value: from_date. Must be a valid date")));
    }

    @Test
    public void getTransactionSummary_shouldReturn422IfToDateInvalid() throws Exception {
        var response = resources.perform(get("/v1/report/transactions-summary")
                        .queryParam("account_id", "abc123")
                        .queryParam("to_date", "invalid")
                        .queryParam("override_from_date_validation", "true"))
                .andReturn();

        assertThat(response.getResponse().getStatus(), is(422));

        Map responseMap = new JSONObject(response.getResponse().getContentAsString()).toMap();
        assertThat(responseMap.get("message"),
                is(List.of("Invalid attribute value: to_date. Must be a valid date")));
    }

    @Test
    public void getTransactionSummary_shouldReturn400IfGatewayAccountIsNotProvided() throws Exception {
        var response = resources.perform(get("/v1/report/transactions-summary")
                        .queryParam("from_date", "2019-10-01T09:00:00.000Z"))
                .andReturn();

        assertThat(response.getResponse().getStatus(), is(400));

        Map responseMap = new JSONObject(response.getResponse().getContentAsString()).toMap();
        assertThat(responseMap.get("message"), is(List.of("Field [account_id] cannot be empty")));
    }

    @Test
    public void getTransactionSummary_shouldReturn400IfNoFromDateAndValidationIsNotOverriden() throws Exception {
        var response = resources.perform(get("/v1/report/transactions-summary")
                        .queryParam("account_id", "abc123"))
                .andReturn();

        assertThat(response.getResponse().getStatus(), is(400));

        Map responseMap = new JSONObject(response.getResponse().getContentAsString()).toMap();
        assertThat(responseMap.get("message"), is(List.of("Field [from_date] can not be null")));
    }
}
