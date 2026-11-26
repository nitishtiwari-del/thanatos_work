package com.example.accessingdatarest;

import java.util.ArrayList;
import java.util.List;
import java.util.Map;

/**
 * The ALPS profile document of the repository, rendered with the same pretty printer as the
 * original service so the bytes match.
 */
final class Alps {

    private static final Documents DOCUMENTS = new Documents();

    private Alps() {
    }

    /** The profile document the original service publishes for the people repository. */
    static byte[] person(String base) {
        Map<String, Object> alps = Documents.ordered();
        alps.put("version", "1.0");
        List<Object> descriptors = new ArrayList<>();

        Map<String, Object> representation = Documents.ordered();
        representation.put("id", "person-representation");
        representation.put("href", base + "/profile/people");
        List<Object> properties = new ArrayList<>();
        properties.add(semantic("firstName"));
        properties.add(semantic("lastName"));
        representation.put("descriptor", properties);
        descriptors.add(representation);

        descriptors.add(operation("create-people", "people", "UNSAFE"));

        Map<String, Object> getPeople = Documents.ordered();
        getPeople.put("id", "get-people");
        getPeople.put("name", "people");
        getPeople.put("type", "SAFE");
        List<Object> paging = new ArrayList<>();
        paging.add(paged("page", "The page to return."));
        paging.add(paged("size", "The size of the page to return."));
        paging.add(paged("sort", "The sorting criteria to use to calculate the content of the page."));
        getPeople.put("descriptor", paging);
        getPeople.put("rt", "#person-representation");
        descriptors.add(getPeople);

        descriptors.add(operation("delete-person", "person", "IDEMPOTENT"));
        descriptors.add(operation("get-person", "person", "SAFE"));
        descriptors.add(operation("update-person", "person", "IDEMPOTENT"));
        descriptors.add(operation("patch-person", "person", "UNSAFE"));

        Map<String, Object> findByLastName = Documents.ordered();
        findByLastName.put("name", "findByLastName");
        findByLastName.put("type", "SAFE");
        List<Object> arguments = new ArrayList<>();
        arguments.add(semantic("name"));
        findByLastName.put("descriptor", arguments);
        descriptors.add(findByLastName);

        alps.put("descriptor", descriptors);

        Map<String, Object> document = Documents.ordered();
        document.put("alps", alps);
        return DOCUMENTS.toBytes(document);
    }

    private static Map<String, Object> semantic(String name) {
        Map<String, Object> property = Documents.ordered();
        property.put("name", name);
        property.put("type", "SEMANTIC");
        return property;
    }

    private static Map<String, Object> paged(String name, String documentation) {
        Map<String, Object> property = Documents.ordered();
        property.put("name", name);
        property.put("type", "SEMANTIC");
        Map<String, Object> doc = Documents.ordered();
        doc.put("format", "TEXT");
        doc.put("value", documentation);
        property.put("doc", doc);
        return property;
    }

    private static Map<String, Object> operation(String id, String name, String type) {
        Map<String, Object> operation = Documents.ordered();
        operation.put("id", id);
        operation.put("name", name);
        operation.put("type", type);
        operation.put("descriptor", new ArrayList<>());
        operation.put("rt", "#person-representation");
        return operation;
    }
}
