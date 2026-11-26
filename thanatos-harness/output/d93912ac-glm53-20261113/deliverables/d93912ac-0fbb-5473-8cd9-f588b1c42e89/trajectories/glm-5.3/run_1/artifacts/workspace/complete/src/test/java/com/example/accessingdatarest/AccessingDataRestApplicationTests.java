/*
 * Copyright 2016 the original author or authors.
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *      https://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package com.example.accessingdatarest;

import org.junit.jupiter.api.Test;

import io.quarkus.test.junit.QuarkusTest;

import static io.restassured.RestAssured.given;
import static org.hamcrest.Matchers.is;
import static org.hamcrest.Matchers.notNullValue;

@QuarkusTest
public class AccessingDataRestApplicationTests {

    @Test
    public void shouldReturnRepositoryIndex() {
        given().when().get("/").then().statusCode(200)
                .body("_links.people", notNullValue());
    }

    @Test
    public void shouldCreateEntity() {
        given().contentType("application/json")
                .body("{\"firstName\": \"Frodo\", \"lastName\":\"Baggins\"}")
                .when().post("/people")
                .then().statusCode(201)
                .header("Location", org.hamcrest.Matchers.containsString("people/"));
    }

    @Test
    public void shouldRetrieveEntity() {
        String location = given().contentType("application/json")
                .body("{\"firstName\": \"Frodo\", \"lastName\":\"Baggins\"}")
                .when().post("/people")
                .then().statusCode(201)
                .extract().header("Location");

        given().when().get(location).then().statusCode(200)
                .body("firstName", is("Frodo"))
                .body("lastName", is("Baggins"));
    }

    @Test
    public void shouldQueryEntity() {
        given().contentType("application/json")
                .body("{ \"firstName\": \"Frodo\", \"lastName\":\"Baggins\"}")
                .when().post("/people")
                .then().statusCode(201);

        given().when().get("/people/search/findByLastName?name=Baggins").then().statusCode(200)
                .body("_embedded.people[0].firstName", is("Frodo"));
    }

    @Test
    public void shouldUpdateEntity() {
        String location = given().contentType("application/json")
                .body("{\"firstName\": \"Frodo\", \"lastName\":\"Baggins\"}")
                .when().post("/people")
                .then().statusCode(201)
                .extract().header("Location");

        given().contentType("application/json")
                .body("{\"firstName\": \"Bilbo\", \"lastName\":\"Baggins\"}")
                .when().put(location)
                .then().statusCode(200)
                .body("firstName", is("Bilbo"))
                .body("lastName", is("Baggins"));

        given().when().get(location).then().statusCode(200)
                .body("firstName", is("Bilbo"))
                .body("lastName", is("Baggins"));
    }

    @Test
    public void shouldPartiallyUpdateEntity() {
        String location = given().contentType("application/json")
                .body("{\"firstName\": \"Frodo\", \"lastName\":\"Baggins\"}")
                .when().post("/people")
                .then().statusCode(201)
                .extract().header("Location");

        given().contentType("application/json")
                .body("{\"firstName\": \"Bilbo Jr.\"}")
                .when().patch(location)
                .then().statusCode(200)
                .body("firstName", is("Bilbo Jr."))
                .body("lastName", is("Baggins"));

        given().when().get(location).then().statusCode(200)
                .body("firstName", is("Bilbo Jr."))
                .body("lastName", is("Baggins"));
    }

    @Test
    public void shouldDeleteEntity() {
        String location = given().contentType("application/json")
                .body("{ \"firstName\": \"Bilbo\", \"lastName\":\"Baggins\"}")
                .when().post("/people")
                .then().statusCode(201)
                .extract().header("Location");

        given().when().delete(location).then().statusCode(200)
                .body("firstName", is("Bilbo"))
                .body("lastName", is("Baggins"));
        given().when().get(location).then().statusCode(404);
    }
}
