package org.traccar.helper;

import org.junit.jupiter.api.Test;

import java.util.HashMap;
import java.util.Map;

import static org.junit.jupiter.api.Assertions.assertEquals;

public class WebHelperTest {

    @Test
    public void testRetrieveRemoteAddressProxyMultiple() {
        Map<String, String> headers = new HashMap<>();
        headers.put("X-Forwarded-For", "231.23.45.65, 10.20.10.33, 10.20.20.34");

        assertEquals("231.23.45.65", WebHelper.retrieveRemoteAddress(
                headers::get, "147.120.1.5"));
    }

    @Test
    public void testRetrieveRemoteAddressProxySingle() {
        Map<String, String> headers = new HashMap<>();
        headers.put("X-Forwarded-For", "231.23.45.65");

        assertEquals("231.23.45.65", WebHelper.retrieveRemoteAddress(
                headers::get, "147.120.1.5"));
    }

    @Test
    public void testRetrieveRemoteAddressNoProxy() {
        Map<String, String> headers = new HashMap<>();

        assertEquals("231.23.45.65", WebHelper.retrieveRemoteAddress(
                headers::get, "231.23.45.65"));
    }

}

