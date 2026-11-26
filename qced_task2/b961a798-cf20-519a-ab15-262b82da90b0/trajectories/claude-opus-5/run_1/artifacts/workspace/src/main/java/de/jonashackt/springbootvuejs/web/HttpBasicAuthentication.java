package de.jonashackt.springbootvuejs.web;

import io.vertx.core.http.HttpHeaders;
import io.vertx.ext.web.RoutingContext;
import jakarta.enterprise.context.ApplicationScoped;
import jakarta.inject.Inject;
import org.eclipse.microprofile.config.inject.ConfigProperty;

import java.nio.charset.StandardCharsets;
import java.util.Base64;
import java.util.Locale;

/**
 * Authenticates requests with HTTP Basic credentials and protects the secured endpoint.
 *
 * <p>Credentials are looked at on every path: a {@code Basic} header that cannot be read, or
 * that names someone unknown, is answered with the Basic challenge even where no credentials
 * would have been needed. A request without any credentials is only challenged on the secured
 * endpoint.
 */
@ApplicationScoped
public class HttpBasicAuthentication {

    private static final String SCHEME = "Basic";
    private static final String SECURED_PATH = "/api/secured";
    private static final String AUTHENTICATED = HttpBasicAuthentication.class.getName() + ".authenticated";

    private final ErrorResponses errorResponses;
    private final String userName;
    private final String password;
    private final String realm;

    @Inject
    HttpBasicAuthentication(ErrorResponses errorResponses,
            @ConfigProperty(name = "api.security.user.name") String userName,
            @ConfigProperty(name = "api.security.user.password") String password,
            @ConfigProperty(name = "api.security.realm") String realm) {
        this.errorResponses = errorResponses;
        this.userName = userName;
        this.password = password;
        this.realm = realm;
    }

    public void handle(RoutingContext context) {
        String header = context.request().getHeader(HttpHeaders.AUTHORIZATION);
        boolean authenticated = false;
        if (header != null && header.trim().regionMatches(true, 0, SCHEME, 0, SCHEME.length())) {
            String credentials = readCredentials(header.trim());
            if (credentials == null || !isKnown(credentials)) {
                challenge(context);
                return;
            }
            authenticated = true;
            context.put(AUTHENTICATED, Boolean.TRUE);
        }
        if (!authenticated && SECURED_PATH.equals(RequestPaths.decodedPath(context))) {
            challenge(context);
            return;
        }
        context.next();
    }

    /** The decoded {@code user:password} credentials, or {@code null} if they cannot be read. */
    private String readCredentials(String header) {
        if (header.equalsIgnoreCase(SCHEME)) {
            return null;
        }
        try {
            byte[] decoded = Base64.getDecoder().decode(header.substring(SCHEME.length() + 1)
                    .getBytes(StandardCharsets.UTF_8));
            String credentials = new String(decoded, StandardCharsets.UTF_8);
            return credentials.indexOf(':') == -1 ? null : credentials;
        } catch (IllegalArgumentException notBase64) {
            return null;
        }
    }

    private boolean isKnown(String credentials) {
        int delimiter = credentials.indexOf(':');
        String name = credentials.substring(0, delimiter);
        return name.toLowerCase(Locale.ROOT).equals(userName.toLowerCase(Locale.ROOT))
                && credentials.substring(delimiter + 1).equals(password);
    }

    private void challenge(RoutingContext context) {
        context.response().putHeader("WWW-Authenticate", SCHEME + " realm=\"" + realm + "\"");
        errorResponses.sendBeforeRouting(context, 401);
    }
}
