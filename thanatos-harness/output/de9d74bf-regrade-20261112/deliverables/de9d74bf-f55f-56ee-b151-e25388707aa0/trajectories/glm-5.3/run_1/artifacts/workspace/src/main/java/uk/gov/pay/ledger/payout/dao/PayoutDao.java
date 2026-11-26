package uk.gov.pay.ledger.payout.dao;

import org.apache.commons.lang3.StringUtils;
import uk.gov.pay.ledger.dao.EnumNameParameterSource;
import org.springframework.jdbc.core.namedparam.MapSqlParameterSource;
import org.springframework.jdbc.core.namedparam.NamedParameterJdbcTemplate;
import uk.gov.pay.ledger.payout.dao.mapper.PayoutMapper;
import uk.gov.pay.ledger.payout.entity.PayoutEntity;
import uk.gov.pay.ledger.payout.search.PayoutSearchParams;

import java.util.List;
import java.util.Optional;
import org.springframework.stereotype.Component;

@Component
public class PayoutDao {

    private final String SELECT_PAYOUT_BY_GATEWAY_PAYOUT_ID = "SELECT * FROM payout " +
            "WHERE gateway_payout_id = :gatewayPayoutId";

    private static final String SEARCH_PAYOUTS = "SELECT * FROM payout p " +
            ":searchExtraFields " +
            "ORDER BY p.created_date DESC OFFSET :offset LIMIT :limit";

    private static final String COUNT_PAYOUTS = "SELECT count(1) " +
            "FROM payout p " +
            ":searchExtraFields ";

    private final String UPSERT_PAYOUT = "INSERT INTO payout " +
            "(" +
            "gateway_payout_id," +
            "service_id," +
            "live," +
            "amount," +
            "paid_out_date," +
            "state," +
            "event_count," +
            "payout_details," +
            "created_date," +
            "gateway_account_id" +
            ") " +
            "VALUES (" +
            ":gatewayPayoutId, " +
            ":serviceId, " +
            ":live, " +
            ":amount, " +
            ":paidOutDate, " +
            ":state, " +
            ":eventCount, " +
            "CAST(:payoutDetails as jsonb), " +
            ":createdDate, " +
            ":gatewayAccountId " +
            ") " +
            "ON CONFLICT (gateway_payout_id) DO UPDATE SET " +
            "gateway_payout_id = EXCLUDED.gateway_payout_id, " +
            "service_id = EXCLUDED.service_id, " +
            "live = EXCLUDED.live, " +
            "amount = EXCLUDED.amount, " +
            "paid_out_date = EXCLUDED.paid_out_date, " +
            "state = EXCLUDED.state, " +
            "event_count = EXCLUDED.event_count, " +
            "payout_details = EXCLUDED.payout_details, " +
            "created_date = EXCLUDED.created_date, " +
            "gateway_account_id = EXCLUDED.gateway_account_id " +
            "WHERE EXCLUDED.event_count >= payout.event_count";

    private final NamedParameterJdbcTemplate jdbcTemplate;

    public PayoutDao(NamedParameterJdbcTemplate jdbcTemplate) {
        this.jdbcTemplate = jdbcTemplate;
    }

    public Optional<PayoutEntity> findByGatewayPayoutId(String gatewayPayoutId) {
        return jdbcTemplate.query(SELECT_PAYOUT_BY_GATEWAY_PAYOUT_ID,
                        new MapSqlParameterSource("gatewayPayoutId", gatewayPayoutId), new PayoutMapper())
                .stream().findFirst();
    }

    public void upsert(PayoutEntity payout) {
        jdbcTemplate.update(UPSERT_PAYOUT, new EnumNameParameterSource(payout));
    }

    public List<PayoutEntity> searchPayouts(PayoutSearchParams searchParams) {
        EnumNameParameterSource parameters = searchParameters(searchParams);
        parameters.addValue("offset", searchParams.getOffset());
        parameters.addValue("limit", searchParams.getDisplaySize());
        return jdbcTemplate.query(createSearchTemplate(searchParams.getFilterTemplates(), SEARCH_PAYOUTS),
                parameters, new PayoutMapper());
    }

    public Long getTotalForSearch(PayoutSearchParams searchParams) {
        return jdbcTemplate.queryForObject(createSearchTemplate(searchParams.getFilterTemplates(), COUNT_PAYOUTS),
                searchParameters(searchParams), Long.class);
    }

    private EnumNameParameterSource searchParameters(PayoutSearchParams searchParams) {
        return new EnumNameParameterSource(searchParams.getQueryMap());
    }

    private String createSearchTemplate(List<String> filterTemplates, String baseQueryString) {
        String searchClauseTemplate = String.join(" AND ", filterTemplates);
        searchClauseTemplate = StringUtils.isNotBlank(searchClauseTemplate) ?
                "WHERE " + searchClauseTemplate :
                "";

        return baseQueryString.replace(
                ":searchExtraFields",
                searchClauseTemplate);
    }

}
