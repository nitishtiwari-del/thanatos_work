package uk.gov.pay.ledger.transaction.dao;

import org.apache.commons.lang3.StringUtils;
import org.springframework.jdbc.core.namedparam.MapSqlParameterSource;
import uk.gov.pay.ledger.dao.EnumNameParameterSource;

import java.sql.Types;
import org.springframework.jdbc.core.JdbcTemplate;
import org.springframework.jdbc.core.namedparam.NamedParameterJdbcTemplate;
import uk.gov.pay.ledger.transaction.dao.mapper.TransactionMapper;
import uk.gov.pay.ledger.app.LedgerConfig;
import uk.gov.pay.ledger.transaction.entity.TransactionEntity;
import uk.gov.pay.ledger.transaction.model.TransactionType;
import uk.gov.pay.ledger.transaction.search.common.TransactionSearchParams;

import java.time.ZonedDateTime;
import java.util.List;
import java.util.Optional;
import java.util.function.BiConsumer;

import static org.apache.commons.lang3.StringUtils.isNotBlank;
import org.springframework.stereotype.Component;

@Component
public class TransactionDao {
    private static final String SEARCH_CLAUSE_TRANSACTION_WITH_PAYOUT = "AND po.gateway_account_id = :gatewayAccountId ";
    private static final String SEARCH_CLAUSE_TRANSACTIONS_WITH_PAYOUT = "AND po.gateway_account_id IN (:account_id) ";
    private static final String SEARCH_CLAUSE_JOIN_TRANSACTION_METADATA = " INNER JOIN transaction_metadata tm " +
            "  on t.id = tm.transaction_id ";

    private static final String FIND_TRANSACTION_BY_EXTERNAL_ID =
            "SELECT t.*, po.paid_out_date AS paid_out_date FROM transaction t " +
                    "LEFT OUTER JOIN payout po on " +
                    "t.gateway_payout_id = po.gateway_payout_id " +
                    ":payoutJoinOnGatewayIdField " +
                    "WHERE t.external_id = :externalId " +
                    "AND (:gatewayAccountId is NULL OR t.gateway_account_id = :gatewayAccountId)";

    private static final String FIND_TRANSACTION_BY_EXTERNAL_ID_AND_GATEWAY_ACCOUNT_ID =
            "SELECT t.*, po.paid_out_date AS paid_out_date FROM transaction t " +
                    "LEFT OUTER JOIN payout po on " +
                    "t.gateway_payout_id = po.gateway_payout_id " +
                    "AND po.gateway_account_id = :gatewayAccountId " +
                    "WHERE t.external_id = :externalId " +
                    "AND t.gateway_account_id = :gatewayAccountId " +
                    "AND (:transactionType::transaction_type is NULL OR type = :transactionType::transaction_type) " +
                    "AND (:parentExternalId is NULL OR t.parent_external_id = :parentExternalId)";

    private static final String FIND_TRANSACTIONS_BY_EXTERNAL_OR_PARENT_ID_AND_GATEWAY_ACCOUNT_ID =
            "SELECT t.*, po.paid_out_date AS paid_out_date FROM transaction t " +
                    "LEFT OUTER JOIN payout po on " +
                    "t.gateway_payout_id = po.gateway_payout_id " +
                    "AND po.gateway_account_id = :gatewayAccountId " +
                    "WHERE (t.external_id = :externalId or t.parent_external_id = :externalId) " +
                    "AND t.gateway_account_id = :gatewayAccountId";

    private static final String FIND_TRANSACTIONS_BY_PARENT_EXT_ID_AND_GATEWAY_ACCOUNT_ID =
            "SELECT t.*, po.paid_out_date AS paid_out_date FROM transaction t " +
                    "LEFT OUTER JOIN payout po on " +
                    "t.gateway_payout_id = po.gateway_payout_id " +
                    ":payoutJoinOnGatewayIdField " +
                    "WHERE t.parent_external_id = :parentExternalId " +
                    "AND t.gateway_account_id = :gatewayAccountId " +
                    "AND (:transactionType::transaction_type is NULL OR type = :transactionType::transaction_type)";

    private static final String FIND_TRANSACTIONS_BY_PARENT_EXT_ID =
            "SELECT t.*, po.paid_out_date AS paid_out_date FROM transaction t " +
                    "LEFT OUTER JOIN payout po on " +
                    "t.gateway_payout_id = po.gateway_payout_id " +
                    "WHERE t.parent_external_id = :parentExternalId";

    private static final String SEARCH_TRANSACTIONS =
            "SELECT :distinctClauseWhenSearchingByMetadataValue t.*, po.paid_out_date AS paid_out_date FROM transaction t " +
                    " :transactionMetadataJoin " +
                    " LEFT OUTER JOIN payout po on " +
                    "t.gateway_payout_id = po.gateway_payout_id " +
                    ":payoutJoinOnGatewayIdField " +
                    ":searchExtraFields " +
                    "ORDER BY t.created_date DESC OFFSET :offset LIMIT :limit";

    private static final String SEARCH_TRANSACTIONS_CURSOR =
            "SELECT :distinctClauseWhenSearchingByMetadataValue t.*, po.paid_out_date AS paid_out_date FROM transaction t " +
                    " :transactionMetadataJoin " +
                    "LEFT OUTER JOIN payout po on " +
                    "t.gateway_payout_id = po.gateway_payout_id " +
                    ":payoutJoinOnGatewayIdField " +
                    ":searchExtraFields " +
                    ":cursorFields " +
                    "ORDER BY t.created_date DESC, t.id DESC LIMIT :limit";

    private static final String SEARCH_TRANSACTIONS_FOR_REDACTION =
            "SELECT t.* FROM transaction t " +
                    " WHERE t.created_date > :dateOfLastProcessedTransaction AND t.created_date <= :redactTransactionsUpToDate  " +
                    "ORDER BY t.created_date ASC LIMIT :limit";

    private static final String COUNT_TRANSACTIONS = "SELECT count(:distinctClauseWhenSearchingByMetadataValue t.id) " +
            "FROM transaction t " +
            " :transactionMetadataJoin " +
            ":searchExtraFields ";

    private static final String COUNT_TRANSACTIONS_WITH_PAIDOUT_DATE = "SELECT count(:distinctClauseWhenSearchingByMetadataValue t.id) " +
            "FROM transaction t " +
            " :transactionMetadataJoin " +
            "LEFT OUTER JOIN payout po on " +
            "t.gateway_payout_id = po.gateway_payout_id " +
            ":payoutJoinOnGatewayIdField " +
            ":searchExtraFields ";

    private static final String COUNT_TRANSACTIONS_WITH_LIMIT = "SELECT count(*) FROM (SELECT :distinctClauseWhenSearchingByMetadataValue t.id " +
            "FROM transaction t " +
            " :transactionMetadataJoin " +
            " :searchExtraFields " +
            " OFFSET 0 LIMIT :limit" +
            ") txs";

    private static final String COUNT_TRANSACTIONS_WITH_LIMIT_AND_PAIDOUT_DATE = "SELECT count(*) FROM (SELECT :distinctClauseWhenSearchingByMetadataValue t.id " +
            "FROM transaction t " +
            " :transactionMetadataJoin " +
            "LEFT OUTER JOIN payout po on " +
            "t.gateway_payout_id = po.gateway_payout_id " +
            ":payoutJoinOnGatewayIdField " +
            " :searchExtraFields " +
            " OFFSET 0 LIMIT :limit" +
            ") txs";

    private static final String UPSERT_STRING =
            "INSERT INTO transaction(" +
                    "external_id," +
                    "parent_external_id," +
                    "service_id," +
                    "live," +
                    "gateway_account_id," +
                    "amount," +
                    "description," +
                    "reference,state," +
                    "email," +
                    "cardholder_name," +
                    "created_date," +
                    "transaction_details," +
                    "event_count," +
                    "card_brand, " +
                    "last_digits_card_number," +
                    "first_digits_card_number," +
                    "net_amount," +
                    "total_amount," +
                    "fee,type," +
                    "refund_amount_available," +
                    "refund_amount_refunded, " +
                    "refund_status, " +
                    "moto, " +
                    "gateway_transaction_id, " +
                    "source, " +
                    "gateway_payout_id, " +
                    "agreement_id" +
                    ") " +
                    "VALUES (" +
                    ":externalId," +
                    ":parentExternalId," +
                    ":serviceId," +
                    ":live," +
                    ":gatewayAccountId," +
                    ":amount," +
                    ":description," +
                    ":reference," +
                    ":state," +
                    ":email," +
                    ":cardholderName," +
                    ":createdDate," +
                    "CAST(:transactionDetails as jsonb)," +
                    ":eventCount," +
                    ":cardBrand," +
                    ":lastDigitsCardNumber," +
                    ":firstDigitsCardNumber," +
                    ":netAmount," +
                    ":totalAmount," +
                    ":fee," +
                    ":transactionType::transaction_type," +
                    ":refundAmountAvailable," +
                    ":refundAmountRefunded," +
                    ":refundStatus," +
                    ":moto, " +
                    ":gatewayTransactionId, " +
                    ":source::source, " +
                    ":gatewayPayoutId, " +
                    ":agreementId" +
                    ") " +
                    "ON CONFLICT (external_id) " +
                    "DO UPDATE SET " +
                    "external_id = EXCLUDED.external_id," +
                    "parent_external_id = EXCLUDED.parent_external_id," +
                    "service_id = EXCLUDED.service_id," +
                    "live = EXCLUDED.live," +
                    "gateway_account_id = EXCLUDED.gateway_account_id," +
                    "amount = EXCLUDED.amount," +
                    "description = EXCLUDED.description," +
                    "reference = EXCLUDED.reference," +
                    "state = EXCLUDED.state," +
                    "email = EXCLUDED.email," +
                    "cardholder_name = EXCLUDED.cardholder_name," +
                    "created_date = EXCLUDED.created_date," +
                    "transaction_details = EXCLUDED.transaction_details," +
                    "event_count = EXCLUDED.event_count," +
                    "card_brand = EXCLUDED.card_brand," +
                    "last_digits_card_number = EXCLUDED.last_digits_card_number," +
                    "first_digits_card_number = EXCLUDED.first_digits_card_number," +
                    "net_amount = EXCLUDED.net_amount," +
                    "total_amount = EXCLUDED.total_amount," +
                    "fee = EXCLUDED.fee," +
                    "type = EXCLUDED.type, " +
                    "refund_amount_available = EXCLUDED.refund_amount_available, " +
                    "refund_amount_refunded = EXCLUDED.refund_amount_refunded, " +
                    "refund_status = EXCLUDED.refund_status, " +
                    "moto = EXCLUDED.moto, " +
                    "gateway_transaction_id = EXCLUDED.gateway_transaction_id, " +
                    "source = EXCLUDED.source, " +
                    "gateway_payout_id = EXCLUDED.gateway_payout_id, " +
                    "agreement_id = EXCLUDED.agreement_id " +
                    "WHERE EXCLUDED.event_count >= transaction.event_count;";

    private static final String REDACT_PII_FROM_TRANSACTIONS =
            "UPDATE transaction t " +
                    "set reference = '<DELETED>'," +
                    "  description = '<DELETED>', " +
                    "  cardholder_name = (case when cardholder_name IS NOT NULL then '<DELETED>' end), " +
                    "  email = (case when email IS NOT NULL then '<DELETED>' end), " +
                    "  transaction_details = JSONB_SET(" +
                    "                              JSONB_SET(transaction_details, '{address_line1}','\"<DELETED>\"', false), " +
                    "                              '{address_line2}','\"<DELETED>\"', false" +
                    "                        )" +
                    "                         -'{reference,cardholder_name,email,description}'::text[]" +
                    " WHERE t.external_id = :externalId";

    private static final String GET_SOURCE_TYPE_ENUM_VALUES =
            "SELECT " +
                    "pg_enum.enumlabel " +
                    "FROM " +
                    "pg_type " +
                    "JOIN " +
                    "pg_enum ON pg_enum.enumtypid = pg_type.oid " +
                    "WHERE pg_type.typname = 'source';";


    private final NamedParameterJdbcTemplate jdbcTemplate;
    private final LedgerConfig configuration;
    private NamedParameterJdbcTemplate searchJdbcTemplate;

    /**
     * The search queries of the service are run with the query timeout of its reporting
     * configuration, as the original service's search statements were.
     */
    public TransactionDao(NamedParameterJdbcTemplate jdbcTemplate, LedgerConfig configuration) {
        this.jdbcTemplate = jdbcTemplate;
        this.configuration = configuration;
    }

    private NamedParameterJdbcTemplate searchJdbcTemplate() {
        if (searchJdbcTemplate == null) {
            if (!(jdbcTemplate.getJdbcOperations() instanceof JdbcTemplate template)) {
                throw new IllegalStateException("the JDBC operations of the data access layer are not a JdbcTemplate");
            }
            var searchTemplate = new JdbcTemplate(template.getDataSource());
            searchTemplate.setQueryTimeout(configuration.getReportingConfig().getSearchQueryTimeoutInSeconds());
            searchJdbcTemplate = new NamedParameterJdbcTemplate(searchTemplate);
        }
        return searchJdbcTemplate;
    }

    public Optional<TransactionEntity> findTransaction(String externalId, String gatewayAccountId, TransactionType transactionType, String parentTransactionExternalId) {
        MapSqlParameterSource parameters = new MapSqlParameterSource()
                .addValue("externalId", externalId)
                .addValue("gatewayAccountId", gatewayAccountId)
                .addValue("transactionType", transactionType == null ? null : transactionType.name(), Types.VARCHAR)
                .addValue("parentExternalId", parentTransactionExternalId, Types.VARCHAR);
        return jdbcTemplate.query(FIND_TRANSACTION_BY_EXTERNAL_ID_AND_GATEWAY_ACCOUNT_ID,
                        parameters, new TransactionMapper())
                .stream().findFirst();
    }

    public Optional<TransactionEntity> findTransactionByExternalId(String externalId) {
        return findTransactionByExternalIdAndGatewayAccountId(externalId, null);
    }

    public Optional<TransactionEntity> findTransactionByExternalIdAndGatewayAccountId(String externalId, String gatewayAccountId) {
        String query = FIND_TRANSACTION_BY_EXTERNAL_ID
                .replace(":payoutJoinOnGatewayIdField",
                        isNotBlank(gatewayAccountId)
                                ? SEARCH_CLAUSE_TRANSACTION_WITH_PAYOUT : "");
        MapSqlParameterSource parameters = new MapSqlParameterSource()
                .addValue("externalId", externalId)
                .addValue("gatewayAccountId", gatewayAccountId, Types.VARCHAR);
        return jdbcTemplate.query(query, parameters, new TransactionMapper())
                .stream().findFirst();
    }

    public List<TransactionEntity> findTransactionByExternalOrParentIdAndGatewayAccountId(String externalId, String gatewayAccountId) {
        MapSqlParameterSource parameters = new MapSqlParameterSource()
                .addValue("externalId", externalId)
                .addValue("gatewayAccountId", gatewayAccountId);
        return jdbcTemplate.query(FIND_TRANSACTIONS_BY_EXTERNAL_OR_PARENT_ID_AND_GATEWAY_ACCOUNT_ID,
                parameters, new TransactionMapper());
    }

    public List<TransactionEntity> findTransactionsByParentIdAndGatewayAccountId(String parentExternalId, String gatewayAccountId, TransactionType transactionType) {
        String query = FIND_TRANSACTIONS_BY_PARENT_EXT_ID_AND_GATEWAY_ACCOUNT_ID
                .replace(":payoutJoinOnGatewayIdField",
                        isNotBlank(gatewayAccountId)
                                ? SEARCH_CLAUSE_TRANSACTION_WITH_PAYOUT : "");
        MapSqlParameterSource parameters = new MapSqlParameterSource()
                .addValue("parentExternalId", parentExternalId)
                .addValue("gatewayAccountId", gatewayAccountId)
                .addValue("transactionType", transactionType == null ? null : transactionType.name(), Types.VARCHAR);
        return jdbcTemplate.query(query, parameters, new TransactionMapper());
    }

    public List<TransactionEntity> findTransactionByParentId(String parentExternalId) {
        return jdbcTemplate.query(FIND_TRANSACTIONS_BY_PARENT_EXT_ID,
                new MapSqlParameterSource("parentExternalId", parentExternalId), new TransactionMapper());
    }

    public List<TransactionEntity> searchTransactions(TransactionSearchParams searchParams) {
        EnumNameParameterSource parameters = searchParameters(searchParams);
        parameters.addValue("offset", searchParams.getOffset());
        parameters.addValue("limit", searchParams.getDisplaySize());
        return searchJdbcTemplate().query(createSearchTemplate(searchParams, SEARCH_TRANSACTIONS),
                parameters, new TransactionMapper());
    }

    public Long getTotalForSearch(TransactionSearchParams searchParams) {
        String query = createSearchTemplate(searchParams,
                (isNotBlank(searchParams.getFromSettledDate()) || isNotBlank(searchParams.getToSettledDate())) ?
                        COUNT_TRANSACTIONS_WITH_PAIDOUT_DATE : COUNT_TRANSACTIONS);
        return searchJdbcTemplate().queryForObject(query, searchParameters(searchParams), Long.class);
    }

    public Long getTotalWithLimitForSearch(TransactionSearchParams searchParams) {
        String query = createSearchTemplate(searchParams,
                (isNotBlank(searchParams.getFromSettledDate()) || isNotBlank(searchParams.getToSettledDate())) ?
                        COUNT_TRANSACTIONS_WITH_LIMIT_AND_PAIDOUT_DATE : COUNT_TRANSACTIONS_WITH_LIMIT);
        EnumNameParameterSource parameters = searchParameters(searchParams);
        parameters.addValue("limit", searchParams.getLimitTotalSize());
        return searchJdbcTemplate().queryForObject(query, parameters, Long.class);
    }

    public List<TransactionEntity> cursorTransactionSearch(TransactionSearchParams searchParams, ZonedDateTime startingAfterCreatedDate, Long startingAfterId) {
        Long cursorPageSize = searchParams.getDisplaySize();
        String cursorTemplate = "";
        String searchTemplate = createSearchTemplate(searchParams, SEARCH_TRANSACTIONS_CURSOR);

        if (startingAfterCreatedDate != null && startingAfterId != null) {
            cursorTemplate = searchParams.getQueryMap().isEmpty() ? "WHERE " : "AND ";
            cursorTemplate += "t.created_date <= :startingAfterCreatedDate AND NOT (t.created_date = :startingAfterCreatedDate AND t.id >= :startingAfterId) ";
        }

        searchTemplate = searchTemplate.replace(":cursorFields", cursorTemplate);

        EnumNameParameterSource parameters = searchParameters(searchParams);
        parameters.addValue("startingAfterCreatedDate",
                startingAfterCreatedDate == null ? null : startingAfterCreatedDate.toOffsetDateTime());
        parameters.addValue("startingAfterId", startingAfterId);
        parameters.addValue("limit", cursorPageSize);

        return searchJdbcTemplate().query(searchTemplate, parameters, new TransactionMapper());
    }

    public List<TransactionEntity> findTransactionsForRedaction(ZonedDateTime dateOfLastProcessedTransaction,
                                                                ZonedDateTime redactTransactionsUpToDate,
                                                                int noOfTransactionsToReturn) {
        MapSqlParameterSource parameters = new MapSqlParameterSource()
                .addValue("dateOfLastProcessedTransaction", dateOfLastProcessedTransaction.toOffsetDateTime())
                .addValue("redactTransactionsUpToDate", redactTransactionsUpToDate.toOffsetDateTime())
                .addValue("limit", noOfTransactionsToReturn);
        return jdbcTemplate.query(SEARCH_TRANSACTIONS_FOR_REDACTION, parameters, new TransactionMapper());
    }

    public void redactPIIFromTransaction(String transactionExternalId) {
        jdbcTemplate.update(REDACT_PII_FROM_TRANSACTIONS,
                new MapSqlParameterSource("externalId", transactionExternalId));
    }

    private String createSearchTemplate(TransactionSearchParams searchParams, String baseQueryString) {
        String searchClauseTemplate = String.join(" AND ", searchParams.getFilterTemplates());
        searchClauseTemplate = StringUtils.isNotBlank(searchClauseTemplate) ?
                "WHERE " + searchClauseTemplate :
                "";
        baseQueryString = baseQueryString
                .replace(":payoutJoinOnGatewayIdField",
                        (searchParams.getAccountIds() != null && !searchParams.getAccountIds().isEmpty())
                                ? SEARCH_CLAUSE_TRANSACTIONS_WITH_PAYOUT : "");

        baseQueryString = baseQueryString
                .replace(":transactionMetadataJoin",
                        (isNotBlank(searchParams.getMetadataValue())) ? SEARCH_CLAUSE_JOIN_TRANSACTION_METADATA : "");

        baseQueryString = baseQueryString.replace(
                ":distinctClauseWhenSearchingByMetadataValue", isNotBlank(searchParams.getMetadataValue()) ? " distinct " : "");

        return baseQueryString.replace(
                ":searchExtraFields",
                searchClauseTemplate);
    }

    private EnumNameParameterSource searchParameters(TransactionSearchParams searchParams) {
        return new EnumNameParameterSource(searchParams.getQueryMap());
    }

    public void upsert(TransactionEntity transaction) {
        jdbcTemplate.update(UPSERT_STRING, new EnumNameParameterSource(transaction));
    }

    public List<String> getSourceTypeValues() {
        return jdbcTemplate.queryForList(GET_SOURCE_TYPE_ENUM_VALUES, new MapSqlParameterSource(), String.class);
    }

    public Optional<ZonedDateTime> getCreatedDateOfFirstTransaction() {
        return jdbcTemplate.query("select min(created_date) from transaction",
                        new MapSqlParameterSource(), (rs, rowNum) ->
                                rs.getTimestamp("min") == null ? null : rs.getTimestamp("min").toInstant()
                                        .atZone(java.time.ZoneOffset.UTC))
                .stream().filter(java.util.Objects::nonNull).findFirst();
    }
}
