package com.example.accessingdatarest;

import java.util.List;
import java.util.function.Predicate;

/**
 * Chooses the representation a resource answers with.
 * <p>
 * A client naming a representation the resource offers gets that representation, and the chosen
 * type is echoed back verbatim so that parameters such as a charset survive. A client naming a
 * family of representations, or none at all, gets the resource's own preferred one.
 */
public final class RepresentationNegotiator {

	private RepresentationNegotiator() {
	}

	/**
	 * @param accept the raw {@code Accept} header, possibly {@code null}
	 * @param preferred the representation a client without a preference of its own gets
	 * @param offers whether a named representation can be rendered
	 * @param advertised the representations named back to a client whose wishes cannot be met
	 * @return the media type to answer with
	 */
	public static String choose(String accept, String preferred, Predicate<RepresentationType> offers,
			List<String> advertised) {
		List<RepresentationType> requested = RepresentationType.parseAll(accept);
		if (requested.isEmpty()) {
			return preferred;
		}
		for (RepresentationType type : requested) {
			if (type.isWildcard()) {
				if (type.covers(preferred)) {
					return preferred;
				}
			}
			else if (offers.test(type)) {
				return type.writableValue();
			}
		}
		throw new NoAcceptableRepresentationException(
				advertised(requested, preferred, advertised));
	}

	/** Chooses the representation a repository resource renders entities and collections as. */
	public static String chooseRepositoryType(String accept, List<String> alsoOffered) {
		return choose(accept, RepresentationType.HAL_JSON,
				type -> RepresentationType.REPOSITORY_TYPES.stream().anyMatch(type::matches)
						|| alsoOffered.stream().anyMatch(type::matches),
				List.of(RepresentationType.HAL_JSON));
	}

	/**
	 * A client asking for HAL-FORMS is told about the plain and the hypertext flavours of JSON
	 * rather than about the representations the resource really offers.
	 */
	private static List<String> advertised(List<RepresentationType> requested, String preferred,
			List<String> advertised) {
		boolean halForms = requested.stream()
				.anyMatch(type -> type.matches(RepresentationType.HAL_FORMS_JSON));
		return halForms ? List.of(preferred, RepresentationType.JSON) : advertised;
	}
}
