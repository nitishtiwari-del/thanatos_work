package de.jonashackt.springbootvuejs.web;

import de.jonashackt.springbootvuejs.controller.BackendController;
import io.quarkus.test.junit.QuarkusTest;
import io.restassured.response.Response;
import io.restassured.specification.RequestSpecification;
import org.apache.http.HttpStatus;
import org.junit.jupiter.api.Test;

import static io.restassured.RestAssured.given;
import static io.restassured.RestAssured.when;
import static org.hamcrest.MatcherAssert.assertThat;

import static org.hamcrest.Matchers.containsInAnyOrder;
import static org.hamcrest.Matchers.equalTo;
import static org.hamcrest.Matchers.is;
import static org.hamcrest.Matchers.nullValue;

/**
 * The HTTP behaviour the API has to keep beyond its endpoints: error documents, the Basic
 * challenge, the security response headers, cross-origin answers, the management endpoints and
 * the handling of unknown paths and methods.
 */
@QuarkusTest
public class ApiBehaviourTest {

    private static final String ACTUATOR_MEDIA_TYPE = "application/vnd.spring-boot.actuator.v3+json";

    @Test
    public void malformed_user_id_is_answered_with_bad_request_and_an_error_document() {
        when()
                .get("/api/user/abc")
        .then()
                .statusCode(HttpStatus.SC_BAD_REQUEST)
                .contentType("application/json")
                .body("status", is(400))
                .body("error", is("Bad Request"))
                .body("path", is("/api/user/abc"));
    }

    @Test
    public void unknown_path_is_answered_with_an_error_document() {
        when()
                .get("/nope")
        .then()
                .statusCode(HttpStatus.SC_NOT_FOUND)
                .contentType("application/json")
                .body("status", is(404))
                .body("error", is("Not Found"))
                .body("path", is("/nope"));
    }

    @Test
    public void unknown_path_is_answered_with_the_error_page_when_html_is_asked_for() {
        given()
                .header("Accept", "text/html")
        .when()
                .get("/nope")
        .then()
                .statusCode(HttpStatus.SC_NOT_FOUND)
                .contentType("text/html")
                .body(org.hamcrest.Matchers.containsString("Whitelabel Error Page"))
                .body(org.hamcrest.Matchers.containsString("status=404"));
    }

    @Test
    public void error_document_answers_a_request_that_accepts_anything_more_than_html() {
        given()
                .header("Accept", "*/*, text/html;q=0.1")
        .when()
                .get("/api/user/99999")
        .then()
                .statusCode(HttpStatus.SC_NOT_FOUND)
                .contentType("application/json")
                .body("error", is("Not Found"));
    }

    @Test
    public void request_announcing_a_body_that_cannot_be_read_is_an_error() {
        given()
                .header("Content-Type", "multipart/form-data")
        .when()
                .get("/api/hello")
        .then()
                .statusCode(HttpStatus.SC_INTERNAL_SERVER_ERROR)
                .contentType("application/json")
                .body("path", is("/api/hello"));
    }

    @Test
    public void request_with_more_headers_than_the_http_layer_reads_is_refused() {
        RequestSpecification request = given();
        for (int header = 0; header <= 100; header++) {
            request = request.header("X-Header-" + header, "value");
        }

        request
        .when()
                .get("/api/hello")
        .then()
                .statusCode(HttpStatus.SC_BAD_REQUEST)
                .contentType("text/html")
                .body(org.hamcrest.Matchers.containsString("HTTP Status 400"));
    }

    @Test
    public void basic_challenge_names_the_realm() {
        when()
                .get("/api/secured")
        .then()
                .statusCode(HttpStatus.SC_UNAUTHORIZED)
                .header("WWW-Authenticate", is("Basic realm=\"Realm\""));
    }

    @Test
    public void unreadable_credentials_are_challenged_on_every_path() {
        given()
                .header("Authorization", "Basic not-base64")
        .when()
                .get("/api/hello")
        .then()
                .statusCode(HttpStatus.SC_UNAUTHORIZED)
                .header("WWW-Authenticate", is("Basic realm=\"Realm\""));
    }

    @Test
    public void every_answer_carries_the_security_headers() {
        when()
                .get("/api/hello")
        .then()
                .statusCode(HttpStatus.SC_OK)
                .header("X-Content-Type-Options", is("nosniff"))
                .header("X-Frame-Options", is("DENY"))
                .header("X-XSS-Protection", is("0"))
                .header("Cache-Control", is("no-cache, no-store, max-age=0, must-revalidate"))
                .header("Pragma", is("no-cache"))
                .header("Expires", is("0"))
                .header("Strict-Transport-Security", is(nullValue()));
    }

    @Test
    public void hello_answers_the_text_as_the_media_type_the_request_accepts() {
        given()
                .header("Accept", "application/json")
        .when()
                .get("/api/hello")
        .then()
                .statusCode(HttpStatus.SC_OK)
                .contentType("application/json")
                .body(is(equalTo(BackendController.HELLO_TEXT)));
    }

    @Test
    public void unsupported_method_reports_the_methods_the_endpoint_serves() {
        when()
                .post("/api/user/1")
        .then()
                .statusCode(HttpStatus.SC_METHOD_NOT_ALLOWED)
                .header("Allow", is("GET"))
                .body("status", is(405))
                .body("error", is("Method Not Allowed"));
    }

    @Test
    public void options_reports_the_methods_the_endpoint_serves() {
        when()
                .options("/api/hello")
        .then()
                .statusCode(HttpStatus.SC_OK)
                .header("Allow", is("GET,HEAD,POST,PUT,PATCH,DELETE,OPTIONS"));
    }

    @Test
    public void preflight_is_answered_with_the_allowed_methods_and_a_max_age() {
        Response preflight = given()
                .header("Origin", "http://localhost:3000")
                .header("Access-Control-Request-Method", "GET")
                .header("Access-Control-Request-Headers", "x-requested-with")
        .when()
                .options("/api/hello")
        .then()
                .statusCode(HttpStatus.SC_OK)
                .header("Access-Control-Allow-Origin", is("*"))
                .header("Access-Control-Allow-Methods", is("GET,HEAD,POST"))
                .header("Access-Control-Allow-Headers", is("x-requested-with"))
                .header("Access-Control-Max-Age", is("1800"))
                .extract().response();

        assertThat(preflight.headers().getValues("Vary"), containsInAnyOrder("Origin",
                "Access-Control-Request-Method", "Access-Control-Request-Headers"));
    }

    @Test
    public void cross_origin_request_with_a_method_the_endpoint_does_not_allow_is_invalid() {
        given()
                .header("Origin", "http://localhost:3000")
        .when()
                .delete("/api/hello")
        .then()
                .statusCode(HttpStatus.SC_FORBIDDEN)
                .body(is(equalTo("Invalid CORS request")));
    }

    @Test
    public void simple_cross_origin_request_is_allowed_for_every_origin() {
        given()
                .header("Origin", "http://localhost:3000")
        .when()
                .get("/api/hello")
        .then()
                .statusCode(HttpStatus.SC_OK)
                .header("Access-Control-Allow-Origin", is("*"));
    }

    @Test
    public void health_endpoint_reports_the_application_as_up() {
        when()
                .get("/actuator/health")
        .then()
                .statusCode(HttpStatus.SC_OK)
                .contentType(ACTUATOR_MEDIA_TYPE)
                .body("status", is("UP"));
    }

    @Test
    public void management_endpoints_are_listed_below_actuator() {
        when()
                .get("/actuator")
        .then()
                .statusCode(HttpStatus.SC_OK)
                .contentType(ACTUATOR_MEDIA_TYPE)
                .body("_links.health.href", org.hamcrest.Matchers.endsWith("/actuator/health"));
    }

    @Test
    public void unknown_health_component_is_answered_without_a_body() {
        when()
                .get("/actuator/health/nope")
        .then()
                .statusCode(HttpStatus.SC_NOT_FOUND)
                .body(is(equalTo("")));
    }

    @Test
    public void management_endpoints_are_not_served_anywhere_else() {
        when()
                .get("/q/health")
        .then()
                .statusCode(HttpStatus.SC_NOT_FOUND);
        when()
                .get("/actuator/info")
        .then()
                .statusCode(HttpStatus.SC_NOT_FOUND);
    }

    @Test
    public void suspiciously_encoded_paths_are_rejected_before_routing() {
        when()
                .get("/api/hello/../hello")
        .then()
                .statusCode(HttpStatus.SC_BAD_REQUEST);
        when()
                .get("/api//hello")
        .then()
                .statusCode(HttpStatus.SC_BAD_REQUEST);
    }

    @Test
    public void trailing_slashes_and_other_spellings_do_not_reach_an_endpoint() {
        when().get("/api/hello/").then().statusCode(HttpStatus.SC_NOT_FOUND);
        when().get("/api/Hello").then().statusCode(HttpStatus.SC_NOT_FOUND);
        when().get("/api/hello.json").then().statusCode(HttpStatus.SC_NOT_FOUND);
    }

    @Test
    public void user_is_read_back_under_every_spelling_of_its_id() {
        long id = given()
                .when()
                        .post("/api/user/Siegmund/Norbert")
                .then()
                        .statusCode(HttpStatus.SC_CREATED)
                        .extract().body().as(Long.class);

        when().get("/api/user/" + id).then().statusCode(HttpStatus.SC_OK).body("id", is((int) id));
        when().get("/api/user/0" + id).then().statusCode(HttpStatus.SC_OK).body("id", is((int) id));
        when().get("/api/user/0x" + Long.toHexString(id)).then().statusCode(HttpStatus.SC_OK)
                .body("id", is((int) id));
        given().urlEncodingEnabled(false)
                .when().get("/api/user/%20" + id)
                .then().statusCode(HttpStatus.SC_OK).body("id", is((int) id));
    }

    @Test
    public void error_endpoint_reports_that_there_is_no_error_information() {
        when()
                .get("/error")
        .then()
                .statusCode(HttpStatus.SC_INTERNAL_SERVER_ERROR)
                .contentType("application/json")
                .body("status", is(999))
                .body("error", is("None"));
    }

    @Test
    public void trace_requests_are_refused() {
        given()
                .when()
                        .request("TRACE", "/api/hello")
                .then()
                        .statusCode(HttpStatus.SC_BAD_REQUEST)
                        .header("Allow", org.hamcrest.Matchers.containsString("GET"));
    }
}
