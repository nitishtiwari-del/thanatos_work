package de.jonashackt.springbootvuejs;

import io.quarkus.runtime.Quarkus;
import io.quarkus.runtime.annotations.QuarkusMain;

/**
 * Starts the API.
 *
 * <p>Quarkus answers every request whose target {@link java.net.URI} cannot parse with an empty
 * {@code 400} before any route sees it. The API decides about such requests itself - a query
 * string with a stray percent sign is no error at all, and a path with a broken escape is
 * answered with the error page of
 * {@link de.jonashackt.springbootvuejs.web.RequestFirewall} - so the check is switched off
 * here, which has to happen before Quarkus boots.
 */
@QuarkusMain
public class MicroserviceApiApplication {

    public static void main(String... args) {
        System.setProperty("vertx.disableURIValidation", "true");
        Quarkus.run(args);
    }

}
