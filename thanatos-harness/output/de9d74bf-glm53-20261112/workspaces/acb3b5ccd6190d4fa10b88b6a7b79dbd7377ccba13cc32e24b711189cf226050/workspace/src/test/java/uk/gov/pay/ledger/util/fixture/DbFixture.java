package uk.gov.pay.ledger.util.fixture;

import org.springframework.jdbc.core.namedparam.NamedParameterJdbcTemplate;

public interface DbFixture<F, E> {
    F insert(NamedParameterJdbcTemplate jdbcTemplate);

    E toEntity();
}
