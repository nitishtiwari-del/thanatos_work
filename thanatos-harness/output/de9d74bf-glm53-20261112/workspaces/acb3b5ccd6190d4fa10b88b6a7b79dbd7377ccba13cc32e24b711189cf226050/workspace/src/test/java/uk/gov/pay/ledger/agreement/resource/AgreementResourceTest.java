package uk.gov.pay.ledger.agreement.resource;

import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.extension.ExtendWith;
import org.mockito.Mockito;
import org.mockito.junit.jupiter.MockitoExtension;
import org.springframework.test.web.servlet.MockMvc;
import uk.gov.pay.ledger.agreement.entity.AgreementEntity;
import uk.gov.pay.ledger.agreement.model.AgreementSearchResponse;
import uk.gov.pay.ledger.agreement.service.AgreementService;

import java.util.List;
import java.util.Optional;

import static org.hamcrest.CoreMatchers.is;
import static org.hamcrest.MatcherAssert.assertThat;
import static org.mockito.ArgumentMatchers.any;
import static org.mockito.Mockito.mock;
import static org.mockito.Mockito.when;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.get;
import static uk.gov.pay.ledger.web.ResourceWebTestSupport.resources;

@ExtendWith(MockitoExtension.class)
class AgreementResourceTest {

    private static final AgreementService agreementService = mock(AgreementService.class);

    public static final MockMvc resources = resources(new AgreementResource(agreementService));

    @BeforeEach
    public void setUp() {
        Mockito.reset(agreementService);
    }

    @Test
    public void searchShouldReturn200_WithValidParams() throws Exception {
        when(agreementService.searchAgreements(any(), any())).thenReturn(new AgreementSearchResponse(0L, 0L, 0L, List.of()));
        var response = resources
                .perform(get("/v1/agreement")
                        .queryParam("service_id", "a-valid-service-id"))
                .andReturn();

        assertThat(response.getResponse().getStatus(), is(200));
    }

    @Test
    public void searchShouldReturn200_WithUpperAndLowercaseStatus() throws Exception {
        when(agreementService.searchAgreements(any(), any())).thenReturn(new AgreementSearchResponse(0L, 0L, 0L, List.of()));
        var lowerResponse = resources
                .perform(get("/v1/agreement")
                        .queryParam("service_id", "a-valid-service-id")
                        .queryParam("status", "created"))
                .andReturn();
        var upperResponse = resources
                .perform(get("/v1/agreement")
                        .queryParam("service_id", "a-valid-service-id")
                        .queryParam("status", "CREATED"))
                .andReturn();

        assertThat(lowerResponse.getResponse().getStatus(), is(200));
        assertThat(upperResponse.getResponse().getStatus(), is(200));
    }

    @Test
    public void searchShouldReturn400_WithInvalidStatusParam() throws Exception {
        var response = resources
                .perform(get("/v1/agreement")
                        .queryParam("service_id", "a-valid-service-id")
                        .queryParam("status", "NOT_A_STATUS"))
                .andReturn();

        assertThat(response.getResponse().getStatus(), is(400));
    }

    @Test
    public void searchShouldReturn422_WithMissingBothServiceIdAndGatewayAccountId_WhenOverrideNotSpecified() throws Exception {
        var response = resources
                .perform(get("/v1/agreement"))
                .andReturn();

        assertThat(response.getResponse().getStatus(), is(422));
    }

    @Test
    public void searchShouldReturn422_WithMissingBothServiceIdAndGatewayAccountId_WhenOverrideIsFalse() throws Exception {
        var response = resources
                .perform(get("/v1/agreement")
                        .queryParam("override_account_or_service_id_restriction", "false"))
                .andReturn();

        assertThat(response.getResponse().getStatus(), is(422));
    }

    @Test
    public void searchShouldReturn200_WithMissingBothServiceIdAndGatewayAccountId_WhenOverrideIsTrue() throws Exception {
        when(agreementService.searchAgreements(any(), any())).thenReturn(new AgreementSearchResponse(0L, 0L, 0L, List.of()));
        var response = resources
                .perform(get("/v1/agreement")
                        .queryParam("override_account_or_service_id_restriction", "true"))
                .andReturn();

        assertThat(response.getResponse().getStatus(), is(200));
    }

    @Test
    public void findShouldReturn422_IfFiltersNotProvidedAndOverrideNotSpecified() throws Exception {
        when(agreementService.findAgreementEntity("agreement-id", false, null, null))
                .thenReturn(Optional.of(stubAgreement("agreement-id", 1)));

        var response = resources
                .perform(get("/v1/agreement/agreement-id"))
                .andReturn();

        assertThat(response.getResponse().getStatus(), is(422));
    }

    @Test
    public void findShouldReturn422_IfFiltersNotProvidedAndOverrideIsFalse() throws Exception {
        when(agreementService.findAgreementEntity("agreement-id", false, null, null))
                .thenReturn(Optional.of(stubAgreement("agreement-id", 1)));

        var response = resources
                .perform(get("/v1/agreement/agreement-id")
                        .queryParam("override_account_or_service_id_restriction", "false"))
                .andReturn();

        assertThat(response.getResponse().getStatus(), is(422));
    }

    @Test
    public void findShouldSucceedIfFiltersNotProvidedButOverrideIsTrue() throws Exception {
        when(agreementService.findAgreementEntity("agreement-id", false, null, null))
                .thenReturn(Optional.of(stubAgreement("agreement-id", 1)));

        var response = resources
                .perform(get("/v1/agreement/agreement-id")
                        .queryParam("override_account_or_service_id_restriction", "true"))
                .andReturn();

        assertThat(response.getResponse().getStatus(), is(200));
    }

    @Test
    public void findShouldReturn404_IfMissing() throws Exception {
        var response = resources
                .perform(get("/v1/agreement/missing-agreement-id")
                        .queryParam("override_account_or_service_id_restriction", "true"))
                .andReturn();

        assertThat(response.getResponse().getStatus(), is(404));
    }

    @Test
    public void findConsistentShouldReturn404_IfMissing() throws Exception {
        var resourceId = "agreement-id";
        when(agreementService.findAgreementEntity(resourceId, true))
                .thenReturn(Optional.empty());
        var response = resources
                .perform(get("/v1/agreement/" + resourceId)
                        .queryParam("override_account_or_service_id_restriction", "true")
                        .header("X-Consistent", true))
                .andReturn();
        assertThat(response.getResponse().getStatus(), is(404));
    }

    private AgreementEntity stubAgreement(String agreementId, Integer eventCount) {
        var agreementEntity = new AgreementEntity();
        agreementEntity.setExternalId(agreementId);
        agreementEntity.setEventCount(eventCount);
        return agreementEntity;
    }
}
