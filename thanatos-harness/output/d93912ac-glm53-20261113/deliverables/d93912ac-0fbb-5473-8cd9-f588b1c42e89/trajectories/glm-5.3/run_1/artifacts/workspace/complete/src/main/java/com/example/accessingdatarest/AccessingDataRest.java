package com.example.accessingdatarest;

import io.quarkus.runtime.Quarkus;
import io.quarkus.runtime.annotations.QuarkusMain;

/**
 * The entry point of the packaged application. The original server reads every request
 * line the platform would refuse outright, so the platform's own address check is turned
 * off before the server starts and the addresses are read in the service itself.
 */
@QuarkusMain
public class AccessingDataRest {

    public static void main(String[] args) {
        System.setProperty("vertx.disableURIValidation", "true");
        Quarkus.run(args);
    }
}
