package uk.gov.pay.ledger.util.pagination;

import jakarta.servlet.http.HttpServletRequest;
import org.springframework.http.HttpHeaders;

/**
 * The URI a request was made to, as the client sees it, which the links of a search answer are built from.
 */
public class RequestUri {

    private final String baseUri;
    private final String path;

    public RequestUri(String baseUri, String path) {
        this.baseUri = baseUri;
        this.path = path;
    }

    public static RequestUri of(HttpServletRequest request) {
        String host = request.getHeader(HttpHeaders.HOST);
        if (host == null) {
            host = request.getServerName() + ":" + request.getServerPort();
        }
        return new RequestUri(request.getScheme() + "://" + host, request.getRequestURI());
    }

    public String withQuery(String query) {
        return baseUri + path + "?" + QueryStringEncoder.encode(query);
    }
}
