package uk.gov.pay.ledger.metadatakey.dao;

import org.junit.jupiter.api.BeforeEach;
import org.springframework.beans.factory.annotation.Autowired;
import org.junit.jupiter.api.Test;
import uk.gov.pay.ledger.support.IntegrationTest;

import java.util.List;
import java.util.Map;

import static org.hamcrest.CoreMatchers.is;
import static org.hamcrest.MatcherAssert.assertThat;

public class MetadataKeyDaoIT extends IntegrationTest {


    @Autowired
    private MetadataKeyDao metadataKeyDao;

    @BeforeEach
    public void setUp(){
    }

    @Test
    public void shouldInsertMetadataKey() {
        String key = "key-1";

        metadataKeyDao.insertIfNotExist(key);

        List<Map<String, Object>> metadataKeyRecord = databaseTestHelper.getMetadataKey(key);

        assertThat(metadataKeyRecord.size(), is(1));
        assertThat(metadataKeyRecord.get(0).get("key"), is(key));
    }

    @Test
    public void shouldNotInsertMetadataKeyIfAlreadyExists() {
        String key = "key-2";
        String duplicateKey = "key-1";

        metadataKeyDao.insertIfNotExist(key);
        metadataKeyDao.insertIfNotExist(duplicateKey);

        List<Map<String, Object>> metadataKeyRecord = databaseTestHelper.getMetadataKey(key);

        assertThat(metadataKeyRecord.size(), is(1));
        assertThat(metadataKeyRecord.get(0).get("key"), is(key));
    }
}
