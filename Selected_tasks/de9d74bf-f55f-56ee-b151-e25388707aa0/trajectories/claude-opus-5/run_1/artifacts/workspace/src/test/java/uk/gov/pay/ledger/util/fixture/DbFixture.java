package uk.gov.pay.ledger.util.fixture;

import org.springframework.jdbc.core.namedparam.NamedParameterJdbcTemplate;
import uk.gov.pay.ledger.util.dao.SqlParameters;

import java.util.Arrays;

public interface DbFixture<F, E> {

    F insert(NamedParameterJdbcTemplate jdbcTemplate);

    E toEntity();

    /**
     * Runs a statement with the values given in the order the statement expects them.
     */
    static int execute(NamedParameterJdbcTemplate jdbcTemplate, String sql, Object... values) {
        return jdbcTemplate.getJdbcOperations().update(sql,
                Arrays.stream(values).map(SqlParameters::databaseValue).toArray());
    }
}
