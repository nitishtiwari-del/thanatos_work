package uk.gov.pay.ledger.expungeorredact.dao;

import org.junit.jupiter.api.BeforeEach;
import org.springframework.beans.factory.annotation.Autowired;
import org.junit.jupiter.api.Test;
import uk.gov.pay.ledger.support.IntegrationTest;

import java.time.Instant;
import java.time.ZonedDateTime;

import static java.time.ZoneOffset.UTC;
import static java.time.temporal.ChronoUnit.DAYS;
import static java.time.temporal.ChronoUnit.MICROS;
import static org.hamcrest.CoreMatchers.is;
import static org.hamcrest.MatcherAssert.assertThat;

class TransactionRedactionInfoDaoIT extends IntegrationTest {


    @Autowired
    private TransactionRedactionInfoDao transactionRedactionInfoDao;


    @BeforeEach
    public void setUp() {
        databaseTestHelper.truncateAllData();
    }

    @Test
    void shouldCreateAndReturnLastProcessedTransactionCreatedDate() {
        ZonedDateTime transactionDate = Instant.now().atZone(UTC).truncatedTo(MICROS);
        transactionRedactionInfoDao.insert(transactionDate);

        ZonedDateTime createdDateOfLastProcessedTransaction =
                transactionRedactionInfoDao.getCreatedDateOfLastProcessedTransaction().withZoneSameInstant(UTC);

        assertThat(createdDateOfLastProcessedTransaction, is(transactionDate));
    }

    @Test
    void shouldUpdateTransactionRedactionInfoCorrectly() {
        ZonedDateTime transactionDate = Instant.now().atZone(UTC).truncatedTo(MICROS);
        transactionRedactionInfoDao.insert(transactionDate);

        ZonedDateTime transactionDateToUpdate = Instant.now().plus(10, DAYS).atZone(UTC).truncatedTo(MICROS);
        transactionRedactionInfoDao.update(transactionDateToUpdate);

        ZonedDateTime createdDateOfLastProcessedTransaction =
                transactionRedactionInfoDao.getCreatedDateOfLastProcessedTransaction().withZoneSameInstant(UTC);
        assertThat(createdDateOfLastProcessedTransaction, is(transactionDateToUpdate));
    }

}
