// tag::adocHeader[]
package io.containerapps.javaruntime.workshop.quarkus;

import io.micronaut.core.annotation.Nullable;
import io.micronaut.http.MediaType;
import io.micronaut.http.annotation.Controller;
import io.micronaut.http.annotation.Get;

import java.lang.System.Logger;
import java.time.Duration;
import java.time.Instant;
import java.util.HashMap;
import java.util.List;

import static java.lang.System.Logger.Level.INFO;
import static java.lang.invoke.MethodHandles.lookup;

@Controller("/quarkus")
public class QuarkusResource {

    private static final Logger LOGGER = System.getLogger(lookup().lookupClass().getName());

    private final StatisticsRepository repository;

    public QuarkusResource(StatisticsRepository statisticsRepository) {
        this.repository = statisticsRepository;
    }
// end::adocHeader[]

    /**
     * Says hello.
     * {@code curl 'localhost:8701/quarkus'}
     *
     * @return hello
     */
// tag::adocMethodHello[]
    @Get(produces = MediaType.TEXT_PLAIN + ";charset=UTF-8")
    public String hello() {
        LOGGER.log(INFO, "Quarkus: hello");
        return "Quarkus: hello";
    }
// end::adocMethodHello[]

    /**
     * Simulates requests that use a lot of CPU.
     * {@code curl 'localhost:8701/quarkus/cpu'}
     * {@code curl 'localhost:8701/quarkus/cpu?iterations=10'}
     * {@code curl 'localhost:8701/quarkus/cpu?iterations=10&db=true'}
     * {@code curl 'localhost:8701/quarkus/cpu?iterations=10&db=true&desc=java17'}
     *
     * @param iterations the number of iterations to run (times 20,000).
     * @return the result
     */
// tag::adocMethodCPU[]
    @Get(uri = "/cpu", produces = MediaType.TEXT_PLAIN + ";charset=UTF-8")
    public String cpu(@QueryParameter(value = "iterations", defaultValue = "10") @Nullable Long iterations,
                      @QueryParameter(value = "db", defaultValue = "false") Boolean db,
                      @QueryParameter(value = "desc") @Nullable String desc) {
        LOGGER.log(INFO, "Quarkus: cpu: {0} {1} with desc {2}", iterations, db, desc);
        Long iterationsDone = iterations;

        Instant start = Instant.now();
        if (iterations == null) {
            iterations = 20000L;
        } else {
            iterations *= 20000;
        }
        // tag::adocAlgoCPU[]
        while (iterations > 0) {
            if (iterations % 20000 == 0) {
                try {
                    Thread.sleep(20);
                } catch (InterruptedException ie) {
                }
            }
            iterations--;
        }
        // end::adocAlgoCPU[]

        if (db) {
            Statistics statistics = new Statistics();
            statistics.type = Type.CPU;
            statistics.parameter = iterations.toString();
            statistics.duration = Duration.between(start, Instant.now());
            statistics.description = desc;
            repository.save(statistics);
        }

        String msg = "Quarkus: CPU consumption is done with " + iterationsDone + " iterations in " + Duration.between(start, Instant.now()).getNano() + " nano-seconds.";
        if (db) {
            msg += " The result is persisted in the database.";
        }
        return msg;
    }
// end::adocMethodCPU[]

    /**
     * Simulates requests that use a lot of memory.
     * {@code curl 'localhost:8701/quarkus/memory'}
     * {@code curl 'localhost:8701/quarkus/memory?bites=10'}
     * {@code curl 'localhost:8701/quarkus/memory?bites=10&db=true'}
     * {@code curl 'localhost:8701/quarkus/memory?bites=10&db=true&desc=java17'}
     *
     * @param bites the number of megabytes to eat
     * @return the result.
     */
// tag::adocMethodMemory[]
    @Get(uri = "/memory", produces = MediaType.TEXT_PLAIN + ";charset=UTF-8")
    public String memory(@QueryParameter(value = "bites", defaultValue = "10") @Nullable Integer bites,
                         @QueryParameter(value = "db", defaultValue = "false") Boolean db,
                         @QueryParameter(value = "desc") @Nullable String desc) {
        LOGGER.log(INFO, "Quarkus: memory: {0} {1} with desc {2}", bites, db, desc);

        Instant start = Instant.now();
        if (bites == null) {
            bites = 1;
        }
        // tag::adocAlgoMemory[]
        HashMap hunger = new HashMap<>();
        for (int i = 0; i < bites * 1024 * 1024; i += 8192) {
            byte[] bytes = new byte[8192];
            hunger.put(i, bytes);
            for (int j = 0; j < 8192; j++) {
                bytes[j] = '0';
            }
        }
        // end::adocAlgoMemory[]

        if (db) {
            Statistics statistics = new Statistics();
            statistics.type = Type.MEMORY;
            statistics.parameter = bites.toString();
            statistics.duration = Duration.between(start, Instant.now());
            statistics.description = desc;
            repository.save(statistics);
        }

        String msg = "Quarkus: Memory consumption is done with " + bites + " bites in " + Duration.between(start, Instant.now()).getNano() + " nano-seconds.";
        if (db) {
            msg += " The result is persisted in the database.";
        }
        return msg;
    }
// end::adocMethodMemory[]

    /**
     * Returns what's in the database.
     * {@code curl 'localhost:8701/quarkus/stats'}
     *
     * @return the list of Statistics.
     */
// tag::adocMethodStats[]
    @Get(uri = "/stats", produces = MediaType.APPLICATION_JSON)
    public List<Statistics> stats() {
        LOGGER.log(INFO, "Quarkus: retrieving statistics");
        return repository.findAll();
    }
// end::adocMethodStats[]
}
