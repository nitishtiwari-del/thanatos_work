package com.example.accessingdatarest;

import java.util.List;

/**
 * The properties of a person that a client may read and write.
 */
public final class PersonProperties {

	public static final String FIRST_NAME = "firstName";

	public static final String LAST_NAME = "lastName";

	public static final List<String> ALL = List.of(FIRST_NAME, LAST_NAME);

	private PersonProperties() {
	}

	public static boolean isWritable(String property) {
		return ALL.contains(property);
	}

	public static String read(Person person, String property) {
		return FIRST_NAME.equals(property) ? person.getFirstName() : person.getLastName();
	}

	public static void write(Person person, String property, String value) {
		if (FIRST_NAME.equals(property)) {
			person.setFirstName(value);
		}
		else {
			person.setLastName(value);
		}
	}
}
