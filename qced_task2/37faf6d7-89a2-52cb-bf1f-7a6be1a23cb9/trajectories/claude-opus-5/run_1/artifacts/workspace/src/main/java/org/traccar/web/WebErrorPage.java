/*
 * Copyright 2026 Anton Tananaev (anton@traccar.org)
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */
package org.traccar.web;

import io.helidon.http.HeaderNames;
import io.helidon.http.HtmlEncoder;
import io.helidon.http.Method;
import io.helidon.http.Status;
import io.helidon.webserver.http.ServerRequest;
import io.helidon.webserver.http.ServerResponse;

import java.nio.charset.StandardCharsets;

/**
 * Default error page of the web server. It is used whenever an answer has a failure status and no entity of its own.
 */
public final class WebErrorPage {

    private static final String CONTENT_TYPE = "text/html;charset=iso-8859-1";

    private WebErrorPage() {
    }

    private static boolean hasBody(String method) {
        return method.equals(Method.GET.text())
                || method.equals(Method.POST.text())
                || method.equals(Method.HEAD.text());
    }

    public static void send(ServerRequest request, ServerResponse response, int status) {
        String reason = Status.create(status).reasonPhrase();
        response.status(status);
        response.header(HeaderNames.CACHE_CONTROL, "must-revalidate,no-cache,no-store");
        if (hasBody(request.prologue().method().text())) {
            response.header(HeaderNames.CONTENT_TYPE, CONTENT_TYPE);
            String body = "<html>\n<head>\n"
                    + "<meta http-equiv=\"Content-Type\" content=\"text/html;charset=ISO-8859-1\"/>\n"
                    + "<title>Error " + status + " " + reason + "</title>\n"
                    + "</head>\n<body>\n"
                    + "<h2>HTTP ERROR " + status + " " + reason + "</h2>\n<table>\n"
                    + "<tr><th>URI:</th><td>"
                    + HtmlEncoder.encode(request.requestedUri().toUri().toString()) + "</td></tr>\n"
                    + "<tr><th>STATUS:</th><td>" + status + "</td></tr>\n"
                    + "<tr><th>MESSAGE:</th><td>" + reason + "</td></tr>\n"
                    + "</table>\n<hr/>\n\n</body>\n</html>\n";
            response.send(body.getBytes(StandardCharsets.ISO_8859_1));
        } else {
            response.send();
        }
    }

}
