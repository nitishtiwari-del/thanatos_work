package uk.gov.pay.ledger.agreement.resource;

import org.junit.jupiter.api.Test;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.boot.test.autoconfigure.web.servlet.WebMvcTest;
import org.springframework.test.context.ContextConfiguration;
import org.springframework.test.context.bean.override.mockito.MockitoBean;
import org.springframework.test.web.servlet.MockMvc;
import uk.gov.pay.ledger.app.LedgerApp;
import uk.gov.pay.ledger.agreement.entity.AgreementEntity;
import uk.gov.pay.ledger.agreement.model.AgreementSearchResponse;
import uk.gov.pay.ledger.agreement.service.AgreementService;

import java.util.List;
import java.util.Optional;

import static org.mockito.ArgumentMatchers.any;
import static org.mockito.Mockito.when;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.get;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.status;

@WebMvcTest(AgreementResource.class)
@ContextConfiguration(classes = LedgerApp.class)
class AgreementResourceTest {

    @Autowired
    private MockMvc mockMvc;

    @MockitoBean
    private AgreementService agreementService;

    @Test
    public void searchShouldReturn200_WithValidParams() throws Exception {
        when(agreementService.searchAgreements(any(), any()))
                .thenReturn(new AgreementSearchResponse(0L, 0L, 0L, List.of()));

        mockMvc.perform(get("/v1/agreement").param("service_id", "a-valid-service-id"))
                .andExpect(status().isOk());
    }

    @Test
    public void searchShouldReturn200_WithUpperAndLowercaseStatus() throws Exception {
        when(agreementService.searchAgreements(any(), any()))
                .thenReturn(new AgreementSearchResponse(0L, 0L, 0L, List.of()));

        mockMvc.perform(get("/v1/agreement")
                        .param("service_id", "a-valid-service-id")
                        .param("status", "created"))
                .andExpect(status().isOk());
        mockMvc.perform(get("/v1/agreement")
                        .param("service_id", "a-valid-service-id")
                        .param("status", "CREATED"))
                .andExpect(status().isOk());
    }

    @Test
    public void searchShouldReturn400_WithInvalidStatusParam() throws Exception {
        mockMvc.perform(get("/v1/agreement")
                        .param("service_id", "a-valid-service-id")
                        .param("status", "NOT_A_STATUS"))
                .andExpect(status().isBadRequest());
    }

    @Test
    public void searchShouldReturn422_WithMissingBothServiceIdAndGatewayAccountId_WhenOverrideNotSpecified()
            throws Exception {
        mockMvc.perform(get("/v1/agreement"))
                .andExpect(status().isUnprocessableEntity());
    }

    @Test
    public void searchShouldReturn422_WithMissingBothServiceIdAndGatewayAccountId_WhenOverrideIsFalse()
            throws Exception {
        mockMvc.perform(get("/v1/agreement")
                        .param("override_account_or_service_id_restriction", "false"))
                .andExpect(status().isUnprocessableEntity());
    }

    @Test
    public void searchShouldReturn200_WithMissingBothServiceIdAndGatewayAccountId_WhenOverrideIsTrue()
            throws Exception {
        when(agreementService.searchAgreements(any(), any()))
                .thenReturn(new AgreementSearchResponse(0L, 0L, 0L, List.of()));

        mockMvc.perform(get("/v1/agreement")
                        .param("override_account_or_service_id_restriction", "true"))
                .andExpect(status().isOk());
    }

    @Test
    public void findShouldReturn422_IfFiltersNotProvidedAndOverrideNotSpecified() throws Exception {
        when(agreementService.findAgreementEntity("agreement-id", false, null, null))
                .thenReturn(Optional.of(stubAgreement("agreement-id", 1)));

        mockMvc.perform(get("/v1/agreement/agreement-id"))
                .andExpect(status().isUnprocessableEntity());
    }

    @Test
    public void findShouldReturn422_IfFiltersNotProvidedAndOverrideIsFalse() throws Exception {
        when(agreementService.findAgreementEntity("agreement-id", false, null, null))
                .thenReturn(Optional.of(stubAgreement("agreement-id", 1)));

        mockMvc.perform(get("/v1/agreement/agreement-id")
                        .param("override_account_or_service_id_restriction", "false"))
                .andExpect(status().isUnprocessableEntity());
    }

    @Test
    public void findShouldSucceedIfFiltersNotProvidedButOverrideIsTrue() throws Exception {
        when(agreementService.findAgreementEntity("agreement-id", false, null, null))
                .thenReturn(Optional.of(stubAgreement("agreement-id", 1)));

        mockMvc.perform(get("/v1/agreement/agreement-id")
                        .param("override_account_or_service_id_restriction", "true"))
                .andExpect(status().isOk());
    }

    @Test
    public void findShouldReturn404_IfMissing() throws Exception {
        when(agreementService.findAgreementEntity("missing-agreement-id", false, null, null))
                .thenReturn(Optional.empty());

        mockMvc.perform(get("/v1/agreement/missing-agreement-id")
                        .param("override_account_or_service_id_restriction", "true"))
                .andExpect(status().isNotFound());
    }

    @Test
    public void findConsistentShouldReturn404_IfMissing() throws Exception {
        when(agreementService.findAgreementEntity("agreement-id", true, null, null))
                .thenReturn(Optional.empty());

        mockMvc.perform(get("/v1/agreement/agreement-id")
                        .param("override_account_or_service_id_restriction", "true")
                        .header("X-Consistent", "true"))
                .andExpect(status().isNotFound());
    }

    private AgreementEntity stubAgreement(String agreementId, Integer eventCount) {
        var agreementEntity = new AgreementEntity();
        agreementEntity.setExternalId(agreementId);
        agreementEntity.setEventCount(eventCount);
        return agreementEntity;
    }
}
