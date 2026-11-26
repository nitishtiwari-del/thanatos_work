package uk.gov.pay.ledger.healthcheck;

import com.codahale.metrics.health.HealthCheck;
import com.codahale.metrics.health.HealthCheckRegistry;
import com.google.common.collect.ImmutableMap;
import io.swagger.v3.oas.annotations.Operation;
import io.swagger.v3.oas.annotations.media.Content;
import io.swagger.v3.oas.annotations.media.Schema;
import io.swagger.v3.oas.annotations.responses.ApiResponse;
import io.swagger.v3.oas.annotations.tags.Tag;
import org.springframework.http.HttpStatus;
import org.springframework.http.MediaType;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RestController;

import java.util.Collection;
import java.util.Map;
import java.util.SortedMap;
import java.util.stream.Collectors;

import static org.apache.commons.lang3.StringUtils.defaultString;

@RestController
@Tag(name = "Other")
public class HealthCheckResource {

    private final HealthCheckRegistry healthCheckRegistry;

    public HealthCheckResource(HealthCheckRegistry healthCheckRegistry) {
        this.healthCheckRegistry = healthCheckRegistry;
    }

    @GetMapping(path = "/healthcheck", produces = MediaType.APPLICATION_JSON_VALUE)
    @Operation(
            summary = "Healthcheck endpoint the ledger (checks postgresql, sqs queue)",
            responses = {@ApiResponse(responseCode = "200", description = "OK", content = @Content(schema = @Schema(example = "{" +
                    "    \"postgresql\": {" +
                    "        \"healthy\": true," +
                    "        \"message\": \"Healthy\"" +
                    "    }," +
                    "    \"sqsQueue\": {" +
                    "        \"healthy\": true," +
                    "        \"message\": \"Healthy\"" +
                    "    }," +
                    "    \"deadlocks\": {" +
                    "        \"healthy\": true," +
                    "        \"message\": \"Healthy\"" +
                    "    }" +
                    "}")
            )),
                    @ApiResponse(responseCode = "503", description = "Service Unavailable")
            }
    )
    public ResponseEntity<Map<String, Map<String, Object>>> healthCheck() {
        SortedMap<String, HealthCheck.Result> results = healthCheckRegistry.runHealthChecks();

        Map<String, Map<String, Object>> response = results.entrySet()
                .stream()
                .collect(Collectors.toMap(Map.Entry::getKey,
                        healthCheck -> ImmutableMap.of(
                                "healthy", healthCheck.getValue().isHealthy(),
                                "message", defaultString(healthCheck.getValue().getMessage(), "Healthy"))
                        )
                );

        return ResponseEntity
                .status(allHealthy(results.values()) ? HttpStatus.OK : HttpStatus.SERVICE_UNAVAILABLE)
                .body(response);
    }

    private boolean allHealthy(Collection<HealthCheck.Result> results) {
        return results.stream().allMatch(HealthCheck.Result::isHealthy);
    }
}
