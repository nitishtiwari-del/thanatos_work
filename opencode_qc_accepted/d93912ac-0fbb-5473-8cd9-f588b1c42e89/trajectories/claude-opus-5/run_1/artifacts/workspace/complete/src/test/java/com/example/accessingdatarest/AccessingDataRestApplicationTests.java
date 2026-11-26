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

import jakarta.inject.Inject;
import jakarta.transaction.Transactional;

import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.Test;

import io.quarkus.test.junit.QuarkusTest;

import static io.restassured.RestAssured.given;
import static org.hamcrest.Matchers.containsString;
import static org.hamcrest.Matchers.equalTo;
import static org.hamcrest.Matchers.notNullValue;

@QuarkusTest
public class AccessingDataRestApplicationTests {

	private static final String JSON = "application/json";

	@Inject
	PersonRepository personRepository;

	@BeforeEach
	@Transactional
	public void deleteAllBeforeTests() throws Exception {
		personRepository.deleteAll();
	}

	@Test
	public void shouldReturnRepositoryIndex() throws Exception {

		given().when().get("/").then().statusCode(200).body("_links.people", notNullValue());
	}

	@Test
	public void shouldCreateEntity() throws Exception {

		given().contentType(JSON).body("{\"firstName\": \"Frodo\", \"lastName\":\"Baggins\"}").when().post(
				"/people").then().statusCode(201).header("Location", containsString("people/"));
	}

	@Test
	public void shouldRetrieveEntity() throws Exception {

		String location = created("{\"firstName\": \"Frodo\", \"lastName\":\"Baggins\"}");

		given().when().get(location).then().statusCode(200).body("firstName", equalTo("Frodo")).body(
				"lastName", equalTo("Baggins"));
	}

	@Test
	public void shouldQueryEntity() throws Exception {

		created("{ \"firstName\": \"Frodo\", \"lastName\":\"Baggins\"}");

		given().when().get("/people/search/findByLastName?name={name}", "Baggins").then().statusCode(
				200).body("_embedded.people[0].firstName", equalTo("Frodo"));
	}

	@Test
	public void shouldUpdateEntity() throws Exception {

		String location = created("{\"firstName\": \"Frodo\", \"lastName\":\"Baggins\"}");

		given().contentType(JSON).body("{\"firstName\": \"Bilbo\", \"lastName\":\"Baggins\"}").when().put(
				location).then().statusCode(200);

		given().when().get(location).then().statusCode(200).body("firstName", equalTo("Bilbo")).body(
				"lastName", equalTo("Baggins"));
	}

	@Test
	public void shouldPartiallyUpdateEntity() throws Exception {

		String location = created("{\"firstName\": \"Frodo\", \"lastName\":\"Baggins\"}");

		given().contentType(JSON).body("{\"firstName\": \"Bilbo Jr.\"}").when().patch(location).then().statusCode(
				200);

		given().when().get(location).then().statusCode(200).body("firstName", equalTo("Bilbo Jr.")).body(
				"lastName", equalTo("Baggins"));
	}

	@Test
	public void shouldDeleteEntity() throws Exception {

		String location = created("{ \"firstName\": \"Bilbo\", \"lastName\":\"Baggins\"}");

		given().when().delete(location).then().statusCode(200);

		given().when().get(location).then().statusCode(404);
	}

	private String created(String person) {

		return given().contentType(JSON).body(person).when().post("/people").then().statusCode(
				201).extract().header("Location");
	}
}
