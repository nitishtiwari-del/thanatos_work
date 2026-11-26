package uk.gov.pay.ledger.event.resource;

import io.swagger.v3.oas.annotations.Operation;
import io.swagger.v3.oas.annotations.Parameter;
import io.swagger.v3.oas.annotations.media.ArraySchema;
import io.swagger.v3.oas.annotations.media.Content;
import io.swagger.v3.oas.annotations.media.Schema;
import io.swagger.v3.oas.annotations.responses.ApiResponse;
import io.swagger.v3.oas.annotations.tags.Tag;
import jakarta.validation.Valid;
import jakarta.validation.constraints.NotEmpty;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.http.MediaType;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.RequestBody;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RestController;
import uk.gov.pay.ledger.app.web.QueryParam;
import uk.gov.pay.ledger.event.dao.EventDao;
import uk.gov.pay.ledger.event.model.EventTicker;
import uk.gov.pay.ledger.exception.ErrorResponse;
import uk.gov.pay.ledger.queue.EventMessage;
import uk.gov.pay.ledger.queue.EventMessageDto;
import uk.gov.pay.ledger.queue.EventMessageHandler;
import uk.gov.pay.ledger.queue.QueueException;

import java.time.ZonedDateTime;
import java.util.List;
import java.util.stream.Collectors;

import static net.logstash.logback.argument.StructuredArguments.kv;

@RestController
@RequestMapping(path = "/v1/event", produces = MediaType.APPLICATION_JSON_VALUE)
@Tag(name = "Events")
public class EventResource {

    private static final Logger LOGGER = LoggerFactory.getLogger(EventResource.class);
    private final EventDao eventDao;
    private final EventMessageHandler eventMessageHandler;

    public EventResource(EventDao eventDao, EventMessageHandler eventMessageHandler) {
        this.eventDao = eventDao;
        this.eventMessageHandler = eventMessageHandler;
    }

    @PostMapping(consumes = MediaType.APPLICATION_JSON_VALUE)
    @Operation(
            operationId = "writeEvent",
            summary = "Write a list of events to the ledger database",
            responses = {
                    @ApiResponse(responseCode = "200", description = "OK", content = @Content(array = @ArraySchema(schema = @Schema(implementation = EventTicker.class)))),
                    @ApiResponse(responseCode = "422", description = "Missing query parameters", content = @Content(schema = @Schema(implementation = ErrorResponse.class))),
                    @ApiResponse(responseCode = "500", description = "Invalid parameters or Downstream system error")
            }
    )
    public ResponseEntity<Void> writeEvent(@Valid @RequestBody(required = false) List<EventMessageDto> events)
            throws QueueException {
        try {
            eventMessageHandler.processEventBatch(events
                    .stream()
                    .map(eventMessageDto -> EventMessage.of(eventMessageDto, null))
                    .collect(Collectors.toUnmodifiableList())
            );
        } catch (Exception exception) {
            var ids = events.stream()
                    .map(EventMessageDto::getExternalId)
                    .collect(Collectors.toUnmodifiableList());
            LOGGER.warn(String.format("Failed to process batch of events"),
                    kv("resource_external_ids", ids),
                    kv("message", exception.getMessage())
            );
            throw exception;
        }
        return ResponseEntity.accepted().build();
    }

    @GetMapping("/ticker")
    @Operation(
            operationId = "listEvents",
            summary = "Get list of events between a date/time range and event type",
            responses = {
                    @ApiResponse(responseCode = "200", description = "OK", content = @Content(array = @ArraySchema(schema = @Schema(implementation = EventTicker.class)))),
                    @ApiResponse(responseCode = "422", description = "Missing query parameters", content = @Content(schema = @Schema(implementation = ErrorResponse.class))),
                    @ApiResponse(responseCode = "500", description = "Invalid parameters or Downstream system error")
            }
    )
    public List<EventTicker> eventTickerList(@NotEmpty @Parameter(description = "from date of events to be searched (this date is inclusive).", required = true, example = "\"2015-08-14T12:35:00Z\"")
                                             @QueryParam("from_date") String fromDate,
                                             @NotEmpty @Parameter(description = "to date of events to be searched (this date is exclusive)", required = true, example = "\"2015-08-14T12:35:00Z\"")
                                             @QueryParam("to_date") String toDate,
                                             @Parameter(description = "event types to find", example = "PAYMENT_CREATED")
                                             @QueryParam("event_types") List<String> eventTypes) {
        boolean filterByType = !eventTypes.isEmpty();
        return eventDao.findEventsTickerFromDateAndType(
                ZonedDateTime.parse(fromDate),
                ZonedDateTime.parse(toDate),
                filterByType,
                eventTypes
        );
    }
}
