package com.example.accessingdatarest;

import com.fasterxml.jackson.core.JsonProcessingException;
import com.fasterxml.jackson.databind.JsonNode;
import com.fasterxml.jackson.databind.node.ObjectNode;
import jakarta.enterprise.context.ApplicationScoped;

import java.io.IOException;
import java.util.List;
import java.util.Locale;

/**
 * Reads the representations a client writes a person with: the whole of one, the properties of one
 * that are to change, and the patch describing how they are to change.
 */
@ApplicationScoped
public class PersonPayloads {

	static final String TARGET = "class " + Person.class.getName();

	static final String UNREADABLE = "Could not read an object of type " + TARGET
			+ " from the request";

	private static final String UNREADABLE_PATCH = "Could not read payload";

	/** A person written anew, bound straight from the payload. */
	public Person create(byte[] body, String contentType) {
		requireReadable(contentType, false);
		try {
			Person person = Json.mapper().readValue(body, Person.class);
			if (person == null) {
				throw new RepositoryFailureException(400, UNREADABLE, List.of());
			}
			return person;
		}
		catch (JsonProcessingException ex) {
			throw new RepositoryFailureException(400, "JSON parse error: " + ex.getOriginalMessage(),
					List.of(ex.getMessage()));
		}
		catch (IOException ex) {
			throw new IllegalStateException(ex);
		}
	}

	/** A person written over: the properties the payload leaves out are cleared. */
	public Person replace(byte[] body, String contentType) {
		requireReadable(contentType, true);
		return applyProperties(body, new Person(), UNREADABLE);
	}

	/**
	 * The person with the payload applied to it: either the properties the payload names, or the
	 * sequence of operations it describes.
	 */
	public Person patch(byte[] body, String contentType, Person person) {
		requireReadable(contentType, true);
		if (isPatchDocument(contentType)) {
			return JsonPatch.applyTo(person, tree(body, UNREADABLE));
		}
		return applyProperties(body, person, UNREADABLE_PATCH);
	}

	private Person applyProperties(byte[] body, Person target, String wording) {
		JsonNode payload = tree(body, wording);
		try {
			ObjectNode properties = (ObjectNode) payload;
			return Json.mapper().readerForUpdating(target).readValue(properties);
		}
		catch (ClassCastException | IOException ex) {
			throw new RepositoryFailureException(400, wording, List.of(ex.getMessage()));
		}
	}

	private JsonNode tree(byte[] body, String wording) {
		try {
			return Json.mapper().readTree(body);
		}
		catch (IOException ex) {
			throw new RepositoryFailureException(400, wording, List.of(ex.getMessage()));
		}
	}

	/**
	 * Only the flavours of JSON can be read. A list of URIs describes a collection, which a person
	 * is not, and nothing else can be read at all.
	 */
	private static void requireReadable(String contentType, boolean addressesAPerson) {
		if (contentType == null) {
			return;
		}
		String declared = withCharset(contentType);
		if (declared.startsWith(RepresentationType.URI_LIST)) {
			throw addressesAPerson ? collectionWrittenOverAPerson() : new ErrorReportException(500);
		}
		String baseType = baseTypeOf(declared);
		if (baseType.startsWith("application/")
				&& (baseType.endsWith("/json") || baseType.endsWith("+json"))) {
			return;
		}
		throw new RepositoryFailureException(400, "No suitable HttpMessageConverter found to read "
				+ "request body into object of type " + TARGET + " from request with content type of "
				+ declared, List.of());
	}

	/**
	 * The report the service has always written when a list of URIs is sent to a person: the
	 * collection it reads as is not the entity the request addresses.
	 */
	private static RepositoryFailureException collectionWrittenOverAPerson() {
		String collection = "org.springframework.hateoas.CollectionModel";
		return new RepositoryFailureException(500, "Target bean of type " + collection
				+ " is not of type of the persistent entity (" + Person.class.getName() + "): "
				+ collection, List.of());
	}

	private static boolean isPatchDocument(String contentType) {
		return contentType != null && baseTypeOf(contentType).equals(RepresentationType.JSON_PATCH);
	}

	private static String baseTypeOf(String contentType) {
		return contentType.split(";")[0].trim().toLowerCase(Locale.ENGLISH);
	}

	/** A payload whose charset the client left unsaid is read as the HTTP default. */
	private static String withCharset(String contentType) {
		return contentType.toLowerCase(Locale.ENGLISH).contains("charset=") ? contentType
				: contentType + ";charset=UTF-8";
	}
}
