package uk.gov.pay.ledger.healthcheck;

import org.junit.jupiter.api.Test;
import uk.gov.pay.ledger.support.IntegrationTest;

import static io.restassured.RestAssured.given;
import static io.restassured.http.ContentType.JSON;
import static org.hamcrest.Matchers.equalTo;

public class HealthCheckResourceIT extends IntegrationTest {

    @Test
    public void healthcheckIdentifiesHealthyDependencies() {
        given().port(port)
                .contentType(JSON)
                .when()
                .accept(JSON)
                .get("healthcheck")
                .then()
                .statusCode(200)
                .body("deadlocks.healthy", equalTo(true))
                .body("deadlocks.message", equalTo("Healthy"))
                .body("postgresql.healthy", equalTo(true))
                .body("postgresql.message", equalTo("Healthy"))
                .body("sqsQueue.healthy", equalTo(true))
                .body("sqsQueue.message", equalTo("Healthy"));
    }
}
