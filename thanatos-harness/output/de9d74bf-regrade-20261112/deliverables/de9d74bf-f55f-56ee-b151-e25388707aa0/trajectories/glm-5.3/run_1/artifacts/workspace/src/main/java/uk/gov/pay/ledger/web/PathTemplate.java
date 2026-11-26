package uk.gov.pay.ledger.web;

import java.util.ArrayList;
import java.util.List;
import java.util.Map;
import java.util.regex.Matcher;
import java.util.regex.Pattern;

/**
 * A URI path template matching the way the original service's JAX-RS runtime does: template
 * variables match one non-empty segment of raw (still encoded) path, a trailing slash in the
 * request path is optional, and matrix parameters are ignored when matching.
 */
public class PathTemplate {

    private static final Pattern VARIABLE_PATTERN = Pattern.compile("\\{([^}:]+)(?::([^}]+))?}");

    private final String template;
    private final Pattern pattern;
    private final List<String> variableNames = new ArrayList<>();

    public PathTemplate(String template) {
        this.template = template;
        String regex = buildRegex(template);
        this.pattern = Pattern.compile(regex);
    }

    private String buildRegex(String template) {
        Matcher matcher = VARIABLE_PATTERN.matcher(template);
        StringBuilder regex = new StringBuilder("^");
        int last = 0;
        while (matcher.find()) {
            String variableName = matcher.group(1).trim();
            String variableRegex = matcher.group(2);
            if (variableRegex == null) {
                variableRegex = "[^/]+";
            }
            variableNames.add(variableName);
            regex.append(Pattern.quote(template.substring(last, matcher.start())));
            regex.append('(').append(variableRegex).append(')');
            last = matcher.end();
        }
        regex.append(Pattern.quote(template.substring(last)));
        if (template.endsWith("/")) {
            // The trailing slash of a template ending in one is optional in the request path.
            regex.append("?");
        } else {
            regex.append("/?");
        }
        regex.append('$');
        return regex.toString();
    }

    /**
     * Matches a request path (with matrix parameters removed from each segment) against this template.
     */
    public MatchResult match(String requestPath) {
        Matcher matcher = pattern.matcher(requestPath);
        if (!matcher.matches()) {
            return null;
        }
        Map<String, String> pathParameters = new java.util.LinkedHashMap<>();
        for (int i = 0; i < variableNames.size(); i++) {
            pathParameters.put(variableNames.get(i), matcher.group(i + 1));
        }
        return new MatchResult(pathParameters);
    }

    public String getTemplate() {
        return template;
    }

    /**
     * The number of literal characters in the template, used to pick the most specific matching template.
     */
    public int literalCharacterCount() {
        return VARIABLE_PATTERN.matcher(template).replaceAll("").length();
    }

    record MatchResult(Map<String, String> pathParameters) {
    }

    @Override
    public String toString() {
        return template;
    }
}
