package uk.gov.pay.ledger.agreement;

import org.springframework.beans.factory.annotation.Autowired;
import org.junit.jupiter.api.Test;
import uk.gov.pay.ledger.agreement.dao.AgreementDao;
import uk.gov.pay.ledger.agreement.dao.PaymentInstrumentDao;
import uk.gov.pay.ledger.agreement.entity.PaymentInstrumentEntity;
import uk.gov.pay.ledger.support.IntegrationTest;
import uk.gov.pay.ledger.util.fixture.AgreementFixture;
import uk.gov.pay.ledger.util.fixture.PaymentInstrumentFixture;

import java.time.ZoneOffset;
import java.time.ZonedDateTime;

import static org.hamcrest.CoreMatchers.is;
import static org.hamcrest.MatcherAssert.assertThat;

class PaymentInstrumentDaoIT extends IntegrationTest {


    @Autowired
    private AgreementDao agreementDao;
    @Autowired
    private PaymentInstrumentDao paymentInstrumentDao;

    @Test
    void shouldInsertPaymentInstrument() {
        var paymentInstrumentExternalId = "pi-external-id";
        AgreementFixture agreementFixture = AgreementFixture.anAgreementFixture();
        var paymentInstrumentFixture = PaymentInstrumentFixture.aPaymentInstrumentFixture(
                paymentInstrumentExternalId,
                agreementFixture.getExternalId(),
                ZonedDateTime.now(ZoneOffset.UTC)
        );
        agreementDao.upsert(agreementFixture.toEntity());
        paymentInstrumentDao.upsert(paymentInstrumentFixture.toEntity());

        PaymentInstrumentEntity fetchedEntity = agreementDao.findByExternalId(agreementFixture.getExternalId()).get().getPaymentInstrument();

        assertThat(fetchedEntity.getExternalId(), is(paymentInstrumentExternalId));
    }
}