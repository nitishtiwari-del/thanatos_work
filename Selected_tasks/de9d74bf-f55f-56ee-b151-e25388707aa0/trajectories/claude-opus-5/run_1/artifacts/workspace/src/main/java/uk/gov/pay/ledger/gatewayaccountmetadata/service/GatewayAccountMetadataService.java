package uk.gov.pay.ledger.gatewayaccountmetadata.service;

import org.springframework.stereotype.Service;
import uk.gov.pay.ledger.gatewayaccountmetadata.dao.GatewayAccountMetadataDao;

import java.util.List;


@Service
public class GatewayAccountMetadataService {

    private final GatewayAccountMetadataDao gatewayAccountMetadataDao;

    public GatewayAccountMetadataService(GatewayAccountMetadataDao gatewayAccountMetadataDao) {
        this.gatewayAccountMetadataDao = gatewayAccountMetadataDao;
    }

    public void upsertMetadataKeyForGatewayAccount(String gatewayAcctId, String metadataKey) {
        gatewayAccountMetadataDao.upsert(gatewayAcctId, metadataKey);
    }

    public List<String> getKeysForGatewayAccounts(List<String> gatewayAcctIds) {
        return gatewayAccountMetadataDao.findMetadataKeysForGatewayAccounts(gatewayAcctIds);
    }

}
