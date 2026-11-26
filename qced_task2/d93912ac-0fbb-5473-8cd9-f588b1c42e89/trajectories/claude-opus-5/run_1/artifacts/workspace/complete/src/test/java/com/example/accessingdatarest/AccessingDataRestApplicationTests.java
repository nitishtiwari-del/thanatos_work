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

import io.quarkus.test.junit.QuarkusTest;
import io.restassured.specification.RequestSpecification;
import jakarta.inject.Inject;
import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.Test;

import static io.restassured.RestAssured.given;
import static org.hamcrest.Matchers.*;

@QuarkusTest
public class AccessingDataRestApplicationTests {

	@Inject
	PersonRepository personRepository;

	@BeforeEach
	public void deleteAllBeforeTests() throws Exception {
		personRepository.deleteAll();
	}

	/**
	 * A request stating no preference of its own about what it is answered with, so that a write
	 * is answered with the bare status the guide describes rather than with the written state.
	 */
	private RequestSpecification request() {
		return given().header("Accept", "");
	}

	private RequestSpecification json(String payload) {
		return request().contentType("application/json").body(payload);
	}

	@Test
	public void shouldReturnRepositoryIndex() throws Exception {

		given().when().get("/").then().statusCode(200).body("_links.people", notNullValue());
	}

	@Test
	public void shouldCreateEntity() throws Exception {

		json("{\"firstName\": \"Frodo\", \"lastName\":\"Baggins\"}").when().post(
				"/people").then().statusCode(201).header("Location", containsString("people/"));
	}

	@Test
	public void shouldRetrieveEntity() throws Exception {

		String location = json("{\"firstName\": \"Frodo\", \"lastName\":\"Baggins\"}").when().post(
				"/people").then().statusCode(201).extract().header("Location");

		given().when().get(location).then().statusCode(200).body("firstName",
				equalTo("Frodo")).body("lastName", equalTo("Baggins"));
	}

	@Test
	public void shouldQueryEntity() throws Exception {

		json("{ \"firstName\": \"Frodo\", \"lastName\":\"Baggins\"}").when().post(
				"/people").then().statusCode(201);

		given().queryParam("name", "Baggins").when().get(
				"/people/search/findByLastName").then().statusCode(200).body(
						"_embedded.people[0].firstName", equalTo("Frodo"));
	}

	@Test
	public void shouldUpdateEntity() throws Exception {

		String location = json("{\"firstName\": \"Frodo\", \"lastName\":\"Baggins\"}").when().post(
				"/people").then().statusCode(201).extract().header("Location");

		json("{\"firstName\": \"Bilbo\", \"lastName\":\"Baggins\"}").when().put(
				location).then().statusCode(204);

		given().when().get(location).then().statusCode(200).body("firstName",
				equalTo("Bilbo")).body("lastName", equalTo("Baggins"));
	}

	@Test
	public void shouldPartiallyUpdateEntity() throws Exception {

		String location = json("{\"firstName\": \"Frodo\", \"lastName\":\"Baggins\"}").when().post(
				"/people").then().statusCode(201).extract().header("Location");

		json("{\"firstName\": \"Bilbo Jr.\"}").when().patch(location).then().statusCode(204);

		given().when().get(location).then().statusCode(200).body("firstName",
				equalTo("Bilbo Jr.")).body("lastName", equalTo("Baggins"));
	}

	@Test
	public void shouldDeleteEntity() throws Exception {

		String location = json("{ \"firstName\": \"Bilbo\", \"lastName\":\"Baggins\"}").when().post(
				"/people").then().statusCode(201).extract().header("Location");

		request().when().delete(location).then().statusCode(204);

		given().when().get(location).then().statusCode(404);
	}
}
