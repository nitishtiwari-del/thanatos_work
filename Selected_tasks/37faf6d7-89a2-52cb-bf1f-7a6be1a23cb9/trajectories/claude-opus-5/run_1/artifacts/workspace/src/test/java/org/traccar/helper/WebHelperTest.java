package org.traccar.helper;

import io.helidon.common.uri.UriQuery;
import io.helidon.http.HeaderNames;
import io.helidon.http.WritableHeaders;
import org.junit.jupiter.api.Test;
import org.traccar.web.WebRequest;

import java.io.InputStream;
import java.util.Map;

import static org.junit.jupiter.api.Assertions.assertEquals;

public class WebHelperTest {

    private WebRequest request(String remoteAddress, Map<String, String> headers) {
        WritableHeaders<?> writableHeaders = WritableHeaders.create();
        headers.forEach((name, value) -> writableHeaders.set(HeaderNames.create(name), value));
        return new WebRequest(
                "GET", "/", UriQuery.empty(), writableHeaders,
                InputStream.nullInputStream(), remoteAddress, null);
    }

    @Test
    public void testRetrieveRemoteAddressProxyMultiple() {
        WebRequest request = request(
                "147.120.1.5", Map.of("X-Forwarded-For", "231.23.45.65, 10.20.10.33, 10.20.20.34"));

        assertEquals("231.23.45.65", WebHelper.retrieveRemoteAddress(request));
    }

    @Test
    public void testRetrieveRemoteAddressProxySingle() {
        WebRequest request = request("147.120.1.5", Map.of("X-Forwarded-For", "231.23.45.65"));

        assertEquals("231.23.45.65", WebHelper.retrieveRemoteAddress(request));
    }

    @Test
    public void testRetrieveRemoteAddressNoProxy() {
        WebRequest request = request("231.23.45.65", Map.of());

        assertEquals("231.23.45.65", WebHelper.retrieveRemoteAddress(request));
    }

}
