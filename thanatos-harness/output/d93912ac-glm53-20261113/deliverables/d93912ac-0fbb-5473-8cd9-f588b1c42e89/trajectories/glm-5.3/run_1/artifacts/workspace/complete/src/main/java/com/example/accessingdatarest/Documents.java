package com.example.accessingdatarest;

import java.util.ArrayList;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;

import com.fasterxml.jackson.databind.ObjectMapper;

/**
 * Renders the JSON documents the original service produces: HAL resources for the entry
 * point, collections, items and searches, plus the ALPS profile document. The documents are
 * built from ordered maps and printed with the same pretty printer, so the bytes match.
 */
final class Documents {

    private final ObjectMapper mapper = new ObjectMapper()
            .configure(com.fasterxml.jackson.databind.SerializationFeature.FAIL_ON_EMPTY_BEANS, false)
            .configure(com.fasterxml.jackson.databind.SerializationFeature.INDENT_OUTPUT, true)
            .setDefaultPrettyPrinter(printer());

    Documents() {
    }

    private static com.fasterxml.jackson.core.util.DefaultPrettyPrinter printer() {
        com.fasterxml.jackson.core.util.DefaultPrettyPrinter printer =
                new com.fasterxml.jackson.core.util.DefaultPrettyPrinter();
        printer.indentObjectsWith(new com.fasterxml.jackson.core.util.DefaultIndenter("  ", "\n"));
        return printer;
    }

    byte[] toBytes(Object document) {
        try {
            return mapper.writeValueAsBytes(document);
        } catch (Exception ex) {
            throw new IllegalStateException(ex);
        }
    }

    static Map<String, Object> ordered() {
        return new LinkedHashMap<>();
    }

    /** The entry point document: a "_links" object with the people and profile relations. */
    static Map<String, Object> index(String base) {
        Map<String, Object> links = ordered();
        Map<String, Object> people = ordered();
        people.put("href", base + "/people{?page,size,sort*}");
        people.put("templated", true);
        links.put("people", people);
        Map<String, Object> profile = ordered();
        profile.put("href", base + "/profile");
        links.put("profile", profile);
        Map<String, Object> document = ordered();
        document.put("_links", links);
        return document;
    }

    /** The profile index document. */
    static Map<String, Object> profileIndex(String base) {
        Map<String, Object> links = ordered();
        Map<String, Object> self = ordered();
        self.put("href", base + "/profile");
        links.put("self", self);
        Map<String, Object> people = ordered();
        people.put("href", base + "/profile/people");
        links.put("people", people);
        Map<String, Object> document = ordered();
        document.put("_links", links);
        return document;
    }

    /**
     * The profile index in the shape the original service's compact renderers write: a
     * list of relations rather than a map of them.
     */
    static Map<String, Object> profileIndexList(String base) {
        List<Object> links = new ArrayList<>();
        Map<String, Object> self = ordered();
        self.put("rel", "self");
        self.put("href", base + "/profile");
        links.add(self);
        Map<String, Object> people = ordered();
        people.put("rel", "people");
        people.put("href", base + "/profile/people");
        links.add(people);
        Map<String, Object> document = ordered();
        document.put("links", links);
        return document;
    }

    /** The search listing document of a repository. */
    static Map<String, Object> searchList(String base, String query) {
        Map<String, Object> links = ordered();
        Map<String, Object> findByLastName = ordered();
        findByLastName.put("href", base + "/people/search/findByLastName{?name}");
        findByLastName.put("templated", true);
        links.put("findByLastName", findByLastName);
        Map<String, Object> self = ordered();
        // the search list reports the request's own query, as the request wrote it
        self.put("href", base + "/people/search" + (query == null ? "" : "?" + query));
        links.put("self", self);
        Map<String, Object> document = ordered();
        document.put("_links", links);
        return document;
    }

    /** The document of one person, as an item resource or a write's response body. */
    static Map<String, Object> item(String base, Person person, boolean collectionStyle) {
        Map<String, Object> document = ordered();
        document.put("firstName", person.getFirstName());
        document.put("lastName", person.getLastName());
        Map<String, Object> links = ordered();
        Map<String, Object> self = ordered();
        self.put("href", base + "/people/" + person.getId());
        links.put("self", self);
        Map<String, Object> personRel = ordered();
        personRel.put("href", base + "/people/" + person.getId());
        links.put("person", personRel);
        document.put("_links", links);
        return document;
    }

    /** An embedded item inside a collection. */
    static Map<String, Object> embeddedItem(String base, Person person) {
        Map<String, Object> links = ordered();
        Map<String, Object> self = ordered();
        self.put("href", base + "/people/" + person.getId());
        links.put("self", self);
        Map<String, Object> personRel = ordered();
        personRel.put("href", base + "/people/" + person.getId());
        links.put("person", personRel);
        Map<String, Object> document = ordered();
        document.put("firstName", person.getFirstName());
        document.put("lastName", person.getLastName());
        document.put("_links", links);
        return document;
    }

    /** A collection document with the page metadata of the original service. */
    static Map<String, Object> collection(String base, List<Person> people, Page page,
            java.util.function.IntFunction<String> pageLink, String selfLink, boolean includeSearchRel) {
        Map<String, Object> document = ordered();
        Map<String, Object> embedded = ordered();
        List<Object> items = new ArrayList<>();
        for (Person person : people) {
            items.add(embeddedItem(base, person));
        }
        embedded.put("people", items);
        document.put("_embedded", embedded);

        Map<String, Object> links = ordered();
        if (page.hasPrevious() || page.totalPages > 1) {
            links.put("first", link(pageLink.apply(0)));
            if (page.hasPrevious()) {
                links.put("prev", link(pageLink.apply(page.number - 1)));
            }
        }
        links.put("self", link(selfLink));
        if (page.hasNext()) {
            links.put("next", link(pageLink.apply(page.number + 1)));
        }
        if (page.hasPrevious() || page.totalPages > 1) {
            links.put("last", link(pageLink.apply(Math.max(0, page.totalPages - 1))));
        }
        if (includeSearchRel) {
            links.put("profile", link(base + "/profile/people"));
            links.put("search", link(base + "/people/search"));
        }
        document.put("_links", links);

        Map<String, Object> pageBlock = ordered();
        pageBlock.put("size", page.size);
        pageBlock.put("totalElements", page.totalElements);
        pageBlock.put("totalPages", page.totalPages);
        pageBlock.put("number", page.number);
        document.put("page", pageBlock);
        return document;
    }

    /** A search result document: embedded people plus only a self link, without page metadata. */
    static Map<String, Object> searchResult(String base, List<Person> people, String self) {
        Map<String, Object> document = ordered();
        Map<String, Object> embedded = ordered();
        List<Object> items = new ArrayList<>();
        for (Person person : people) {
            items.add(embeddedItem(base, person));
        }
        embedded.put("people", items);
        document.put("_embedded", embedded);
        Map<String, Object> links = ordered();
        links.put("self", link(self));
        document.put("_links", links);
        return document;
    }

    static Map<String, Object> link(String href) {
        Map<String, Object> entry = ordered();
        entry.put("href", href);
        return entry;
    }

    /** The page metadata of a collection. */
    record Page(int number, int size, long totalElements, int totalPages) {
        boolean hasNext() {
            return number < totalPages - 1;
        }

        boolean hasPrevious() {
            return number > 0;
        }

    }
}
