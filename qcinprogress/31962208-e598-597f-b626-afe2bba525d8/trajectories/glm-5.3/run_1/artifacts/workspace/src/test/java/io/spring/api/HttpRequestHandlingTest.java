package io.spring.api;

import static io.restassured.RestAssured.given;
import static org.hamcrest.Matchers.emptyString;
import static org.hamcrest.core.IsEqual.equalTo;
import static org.hamcrest.core.StringContains.containsString;
import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertFalse;
import static org.junit.jupiter.api.Assertions.assertTrue;

import io.micronaut.runtime.server.EmbeddedServer;
import io.micronaut.test.extensions.junit5.annotation.MicronautTest;
import io.micronaut.test.support.TestPropertyProvider;
import io.restassured.RestAssured;
import io.restassured.config.EncoderConfig;
import io.restassured.http.ContentType;
import io.restassured.http.Header;
import jakarta.inject.Inject;
import java.net.Socket;
import java.util.ArrayList;
import java.util.Arrays;
import java.util.Collections;
import java.util.List;
import java.util.Map;
import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.TestInstance;

/**
 * The request handling the original's container, security chain and MVC did implicitly: routing,
 * negotiation, the security headers, the CORS answers and the error page.
 */
@MicronautTest
@TestInstance(TestInstance.Lifecycle.PER_CLASS)
public class HttpRequestHandlingTest implements TestPropertyProvider {

  @Inject EmbeddedServer server;

  public Map<String, String> getProperties() {
    return Map.of(
        "micronaut.server.port", "-1",
        "datasource.url", "jdbc:sqlite::memory:");
  }

  private String token;

  /** Registers the user the original's tests used and answers the token it returns. */
  private String tokenOf(String username, String email) {
    if (token == null) {
      token =
          given()
              .contentType(ContentType.JSON)
              .body(
                  "{\"user\": {\"email\": \""
                      + email
                      + "\", \"username\": \""
                      + username
                      + "\", \"password\": \"password\"}}")
              .when()
              .post("/users")
              .then()
              .statusCode(201)
              .extract()
              .jsonPath()
              .getString("user.token");
    }
    return token;
  }

  @BeforeEach
  public void setUp() {
    RestAssured.baseURI = "http://localhost";
    RestAssured.port = server.getPort();
  }

  @Test
  public void security_headers_on_every_answer() {
    given()
        .when()
        .get("/tags")
        .then()
        .statusCode(200)
        .header("X-Content-Type-Options", "nosniff")
        .header("X-XSS-Protection", "1; mode=block")
        .header("X-Frame-Options", "DENY")
        .header("Cache-Control", "no-cache, no-store, max-age=0, must-revalidate")
        .header("Pragma", "no-cache")
        .header("Expires", "0");
  }

  @Test
  public void vary_headers_without_a_cors_request() {
    List<String> vary = new ArrayList<String>();
    for (Header header : given().when().get("/tags").then().statusCode(200).extract().headers()) {
      if (header.getName().equals("Vary")) {
        vary.add(header.getValue());
      }
    }
    assertEquals(
        Arrays.asList("Origin", "Access-Control-Request-Method", "Access-Control-Request-Headers"),
        vary);
  }

  @Test
  public void anonymous_read_of_the_public_paths() {
    given().when().get("/articles").then().statusCode(200);
    given().when().get("/tags").then().statusCode(200);
  }

  @Test
  public void protected_path_without_a_token() {
    given().when().get("/user").then().statusCode(401);
  }

  @Test
  public void protected_path_with_a_token_the_service_cannot_read() {
    given().header("Authorization", "Token not-a-token").when().get("/user").then().statusCode(401);
  }

  @Test
  public void feed_needs_a_user() {
    given().when().get("/articles/feed").then().statusCode(401);
  }

  @Test
  public void unknown_path_needs_a_user_before_it_is_not_found() {
    given().when().get("/nope").then().statusCode(401);
  }

  @Test
  public void unknown_path_of_an_authorized_user_is_not_found() {
    String token = tokenOf("jane", "jane@example.com");
    given()
        .header("Authorization", "Token " + token)
        .when()
        .get("/nope")
        .then()
        .statusCode(404)
        .body("error", equalTo("Not Found"))
        .body("status", equalTo(404))
        .body("path", equalTo("/nope"));
  }

  @Test
  public void method_not_allowed_carries_the_allowed_methods() {
    String token = tokenOf("jane", "jane@example.com");
    given()
        .header("Authorization", "Token " + token)
        .when()
        .delete("/tags")
        .then()
        .statusCode(405)
        .header("Allow", equalTo("GET"));
  }

  @Test
  public void options_of_a_path_lists_its_methods() {
    given()
        .when()
        .options("/articles")
        .then()
        .statusCode(200)
        .header("Allow", containsString("GET"))
        .header("Allow", containsString("POST"));
  }

  @Test
  public void head_of_a_get_path_answers_like_the_get() {
    String token = tokenOf("jane", "jane@example.com");
    given()
        .header("Authorization", "Token " + token)
        .when()
        .head("/tags")
        .then()
        .statusCode(200)
        .body(equalTo(""));
  }

  @Test
  public void trailing_slash_of_a_path_is_not_permitted_to_anonymous() {
    given().when().get("/tags/").then().statusCode(401);
  }

  @Test
  public void percent_encoded_path_is_decoded() throws Exception {
    String answer =
        request("/profiles/john%6Aacob", "Token " + tokenOf("jane", "jane@example.com"));
    assertTrue(answer.startsWith("HTTP/1.1 404"));
  }

  @Test
  public void a_body_that_is_not_json_fails_like_the_original() {
    given()
        .contentType(ContentType.JSON)
        .body("{oops")
        .when()
        .post("/users")
        .then()
        .statusCode(400);
  }

  @Test
  public void a_form_body_is_not_a_json_body() {
    given()
        .contentType("application/x-www-form-urlencoded")
        .body("user=a")
        .when()
        .post("/users")
        .then()
        .statusCode(415);
  }

  @Test
  public void a_json_document_the_original_rejected() {
    given()
        .contentType(ContentType.JSON)
        .body("{\"user\": {\"username\": \"a\", \"password\": \"b\"}}")
        .when()
        .post("/users")
        .then()
        .statusCode(422)
        .body("errors.email[0]", equalTo("can't be empty"));
  }

  @Test
  public void a_json_body_the_original_could_not_read() {
    given()
        .contentType(ContentType.JSON)
        .body("[1, 2]")
        .when()
        .post("/users")
        .then()
        .statusCode(400);
  }

  @Test
  public void html_is_not_acceptable_for_a_json_answer() {
    String token = tokenOf("jane", "jane@example.com");
    given()
        .header("Authorization", "Token " + token)
        .accept(ContentType.HTML)
        .when()
        .get("/nope")
        .then()
        .statusCode(404)
        .contentType(ContentType.HTML);
  }

  @Test
  public void nothing_acceptable_is_answered_with_406() {
    given().accept("application/zip").when().get("/tags").then().statusCode(406);
  }

  @Test
  public void a_cors_pre_flight_is_answered_like_the_original() {
    given()
        .header("Origin", "http://example.com")
        .header("Access-Control-Request-Method", "GET")
        .when()
        .options("/tags")
        .then()
        .statusCode(200)
        .header("Access-Control-Allow-Origin", "*")
        .header("Access-Control-Allow-Methods", equalTo("HEAD,GET,POST,PUT,DELETE,PATCH"));
  }

  @Test
  public void a_cors_pre_flight_repeats_the_allowed_headers() {
    given()
        .header("Origin", "http://example.com")
        .header("Access-Control-Request-Method", "POST")
        .header("Access-Control-Request-Headers", "Authorization")
        .when()
        .options("/users")
        .then()
        .statusCode(200)
        .header("Access-Control-Allow-Headers", equalTo("Authorization"));
  }

  @Test
  public void a_cors_request_the_configuration_rejects() {
    given()
        .header("Origin", "http://example.com")
        .header("Access-Control-Request-Method", "TRACE")
        .when()
        .options("/tags")
        .then()
        .statusCode(403);
  }

  @Test
  public void a_cors_pre_flight_with_a_header_it_does_not_allow() {
    given()
        .header("Origin", "http://example.com")
        .header("Access-Control-Request-Method", "GET")
        .header("Access-Control-Request-Headers", "X-Not-Allowed")
        .when()
        .options("/tags")
        .then()
        .statusCode(403);
  }

  @Test
  public void the_empty_path_segment_the_firewall_refuses() {
    given().when().get("/tags//").then().statusCode(401);
  }

  @Test
  public void the_encoded_percent_the_firewall_refuses() {
    given().when().get("/articles/%25").then().statusCode(401);
  }

  @Test
  public void the_characters_the_container_refuses() throws Exception {
    String answer = request("/tags?q=a|b", null);
    assertTrue(answer.startsWith("HTTP/1.1 400"));
    assertTrue(answer.contains("HTTP Status 400 – Bad Request"));
  }

  /** Sends a request the original accepted with the characters a client sends untouched. */
  private String request(String target, String authorization) throws Exception {
    try (Socket socket = new Socket("localhost", server.getPort())) {
      StringBuilder request =
          new StringBuilder("GET " + target + " HTTP/1.1\r\nHost: x\r\nConnection: close\r\n");
      if (authorization != null) {
        request.append("Authorization: ").append(authorization).append("\r\n");
      }
      request.append("\r\n");
      socket.getOutputStream().write(request.toString().getBytes());
      return new String(socket.getInputStream().readAllBytes());
    }
  }

  /** Sends a body with exactly the content type the caller names, as the original received it. */
  private String post(String target, String contentType, String body) throws Exception {
    try (Socket socket = new Socket("localhost", server.getPort())) {
      StringBuilder request =
          new StringBuilder("POST " + target + " HTTP/1.1\r\nHost: x\r\nConnection: close\r\n");
      request.append("Content-Type: ").append(contentType).append("\r\n");
      request.append("Content-Length: ").append(body.length()).append("\r\n\r\n");
      request.append(body);
      socket.getOutputStream().write(request.toString().getBytes());
      return new String(socket.getInputStream().readAllBytes());
    }
  }

  @Test
  public void the_graphql_query_string_request() throws Exception {
    String answer = request("/graphql?query=%7Btags%7D", null);
    assertTrue(answer.startsWith("HTTP/1.1 400"));
    assertTrue(answer.contains("Invalid GraphQL request - no request body was provided"));
  }

  @Test
  public void the_graphql_post_without_a_body() {
    given()
        .contentType(ContentType.JSON)
        .when()
        .post("/graphql")
        .then()
        .statusCode(400)
        .body(equalTo("Invalid GraphQL request - no request body was provided"));
  }

  @Test
  public void the_graphql_post_with_a_body_that_is_not_json() {
    given()
        .contentType(ContentType.JSON)
        .body("{oops")
        .when()
        .post("/graphql")
        .then()
        .statusCode(400)
        .body(
            containsString(
                "Invalid query - Unexpected character ('o' (code 111)): was expecting"
                    + " double-quote to start field name"),
            containsString("[Source: (String)\"{oops\""),
            containsString("column: 3]."));
  }

  @Test
  public void the_graphql_post_of_a_form_body_arrives_re_encoded() {
    given()
        .contentType("application/x-www-form-urlencoded")
        .body("query={tags}")
        .when()
        .post("/graphql")
        .then()
        .statusCode(400)
        .body(containsString("[Source: (String)\"query=%7Btags%7D\""));
  }

  @Test
  public void the_graphql_post_of_a_document_the_original_could_not_read() {
    given()
        .contentType(ContentType.JSON)
        .body("[1,2]")
        .when()
        .post("/graphql")
        .then()
        .statusCode(400)
        .body(equalTo("Invalid query - No content to map to input."));
  }

  @Test
  public void the_graphql_application_graphql_body() {
    given()
        .contentType("application/graphql")
        .body("{tags}")
        .config(
            RestAssured.config()
                .encoderConfig(
                    EncoderConfig.encoderConfig()
                        .encodeContentTypeAs("application/graphql", ContentType.TEXT)))
        .when()
        .post("/graphql")
        .then()
        .statusCode(200)
        .body("data.tags", equalTo(Collections.emptyList()));
  }

  @Test
  public void the_charset_the_request_names_is_answered_in() {
    given()
        .accept("application/json;charset=UTF-16BE")
        .when()
        .get("/tags")
        .then()
        .statusCode(200)
        .contentType("application/json;charset=UTF-16BE")
        .header("Content-Type", "application/json;charset=UTF-16BE");
  }

  @Test
  public void the_charset_the_original_could_not_write_is_not_acceptable() {
    given()
        .accept("application/json;charset=ISO-8859-1")
        .when()
        .get("/tags")
        .then()
        .statusCode(406)
        .body(emptyString());
  }

  @Test
  public void an_unparsable_accept_is_answered_without_content() {
    given()
        .accept("application/json;q=abc, text/html")
        .when()
        .get("/tags")
        .then()
        .statusCode(406)
        .body(emptyString());
  }

  @Test
  public void a_quality_of_zero_is_still_accepted() {
    given()
        .accept("application/json;q=0")
        .when()
        .get("/tags")
        .then()
        .statusCode(200)
        .contentType("application/json");
  }

  @Test
  public void a_wildcard_quality_of_zero_is_still_accepted() {
    given()
        .accept("*/*;q=0")
        .when()
        .get("/tags")
        .then()
        .statusCode(200)
        .contentType("application/json");
  }

  @Test
  public void the_parameters_of_an_accepted_type_are_answered() {
    given()
        .accept("application/json;foo=bar")
        .when()
        .get("/tags")
        .then()
        .statusCode(200)
        .header("Content-Type", "application/json;foo=bar");
  }

  @Test
  public void a_suffixed_json_type_the_request_accepted() {
    given()
        .accept("application/vnd.api+json")
        .when()
        .get("/tags")
        .then()
        .statusCode(200)
        .header("Content-Type", "application/vnd.api+json");
  }

  @Test
  public void a_wildcard_json_family_is_answered_with_the_plain_type() {
    given()
        .accept("application/*+json")
        .when()
        .get("/tags")
        .then()
        .statusCode(200)
        .header("Content-Type", "application/json");
  }

  @Test
  public void an_acceptable_type_the_service_cannot_write_is_not_acceptable() {
    given()
        .accept("application/xml")
        .when()
        .get("/tags")
        .then()
        .statusCode(406)
        .body(emptyString());
  }

  @Test
  public void the_error_page_of_a_writable_charset_answers_in_it() {
    String token = tokenOf("jane", "jane@example.com");
    byte[] body =
        given()
            .header("Authorization", "Token " + token)
            .accept("application/json;charset=UTF-16BE")
            .when()
            .get("/nope")
            .then()
            .statusCode(404)
            .header("Content-Type", "application/json;charset=UTF-16BE")
            .extract()
            .asByteArray();
    assertTrue(
        new String(body, java.nio.charset.StandardCharsets.UTF_16BE).contains("\"status\":404"));
  }

  @Test
  public void the_error_page_of_an_unwritable_charset_has_no_content() {
    String token = tokenOf("jane", "jane@example.com");
    given()
        .header("Authorization", "Token " + token)
        .accept("application/json;charset=ISO-8859-1")
        .when()
        .get("/nope")
        .then()
        .statusCode(404)
        .body(emptyString());
  }

  @Test
  public void a_multipart_body_without_a_boundary_fails_before_the_controller() throws Exception {
    String answer = post("/users", "multipart/form-data", "user=x");
    assertTrue(answer.startsWith("HTTP/1.1 500"));
    assertTrue(answer.contains("\"error\":\"Internal Server Error\""));
    assertTrue(answer.contains("\"path\":\"/users\""));
  }

  @Test
  public void a_multipart_body_with_a_boundary_is_unsupported_for_a_json_body() throws Exception {
    String answer = post("/users", "multipart/form-data; boundary=X", "user=x");
    assertTrue(answer.startsWith("HTTP/1.1 415"));
    assertTrue(answer.contains("Accept: application/json, application/*+json"));
  }

  @Test
  public void a_wildcard_content_type_fails_before_the_controller() throws Exception {
    String answer = post("/users", "*/*", "user=x");
    assertTrue(answer.startsWith("HTTP/1.1 500"));
  }

  @Test
  public void a_wildcard_content_type_with_a_charset_is_unsupported_for_a_json_body()
      throws Exception {
    String answer = post("/users", "*/*;charset=UTF-8", "user=x");
    assertTrue(answer.startsWith("HTTP/1.1 415"));
    assertTrue(answer.contains("Accept: application/json, application/*+json"));
  }

  @Test
  public void a_content_type_the_parser_ignores_a_parameter_of() throws Exception {
    String body =
        "{\"user\": {\"email\": \"ignored@e.com\", \"username\": \"ignored\", \"password\": \"password\"}}";
    assertTrue(post("/users", "application/json;foo", body).startsWith("HTTP/1.1 201"));
  }

  @Test
  public void a_content_type_with_an_unusable_charset_is_unsupported() throws Exception {
    String answer = post("/users", "application/json;charset=BOGUS", "{}");
    assertTrue(answer.startsWith("HTTP/1.1 415"));
    assertFalse(answer.contains("Accept: application/json"));
  }

  @Test
  public void the_suffixed_json_family_of_a_content_type_with_a_charset_is_read() throws Exception {
    String body =
        "{\"user\": {\"email\": \"suffixed@e.com\", \"username\": \"suffixed\", \"password\": \"password\"}}";
    assertTrue(post("/users", "application/*+json;charset=UTF-8", body).startsWith("HTTP/1.1 201"));
  }

  @Test
  public void the_graphql_mutation_of_a_blank_article() {
    String token = tokenOf("jane", "jane@example.com");
    given()
        .header("Authorization", "Token " + token)
        .contentType(ContentType.JSON)
        .body(
            "{\"query\": \"mutation { createArticle(input: {title: \\\"\\\", body: \\\"y\\\", description: \\\"z\\\"}) { article { slug } } }\"}")
        .when()
        .post("/graphql")
        .then()
        .statusCode(200)
        .body("errors[0].extensions.errorType", equalTo("BAD_REQUEST"))
        .body("errors[0].extensions.title[0]", equalTo("can't be empty"))
        .body("data.createArticle", equalTo(null));
  }
}
