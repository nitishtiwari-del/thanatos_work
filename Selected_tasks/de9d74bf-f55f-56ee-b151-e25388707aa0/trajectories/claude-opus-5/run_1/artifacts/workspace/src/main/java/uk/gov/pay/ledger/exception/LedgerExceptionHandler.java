package uk.gov.pay.ledger.exception;

import jakarta.validation.ConstraintViolation;
import jakarta.validation.ConstraintViolationException;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.context.MessageSourceResolvable;
import org.springframework.http.HttpHeaders;
import org.springframework.http.HttpMethod;
import org.springframework.http.HttpStatus;
import org.springframework.http.HttpStatusCode;
import org.springframework.http.MediaType;
import org.springframework.http.ResponseEntity;
import org.springframework.http.converter.HttpMessageNotReadableException;
import org.springframework.web.HttpMediaTypeNotAcceptableException;
import org.springframework.web.HttpMediaTypeNotSupportedException;
import org.springframework.web.HttpRequestMethodNotSupportedException;
import org.springframework.web.bind.annotation.ExceptionHandler;
import org.springframework.web.bind.annotation.RestControllerAdvice;
import org.springframework.web.method.annotation.HandlerMethodValidationException;
import org.springframework.web.method.annotation.MethodArgumentTypeMismatchException;
import org.springframework.web.server.ResponseStatusException;
import org.springframework.web.servlet.NoHandlerFoundException;
import org.springframework.web.servlet.resource.NoResourceFoundException;
import uk.gov.service.payments.commons.model.ErrorIdentifier;

import java.util.Arrays;
import java.util.Comparator;
import java.util.List;
import java.util.Set;
import java.util.concurrent.ThreadLocalRandom;
import java.util.stream.Collectors;
import java.util.stream.Stream;

import static java.lang.String.format;

/**
 * Turns the exceptions raised anywhere in the service into the HTTP answers clients expect.
 */
@RestControllerAdvice
public class LedgerExceptionHandler {

    private static final Logger LOGGER = LoggerFactory.getLogger(LedgerExceptionHandler.class);

    private static final List<HttpMethod> METHOD_ORDER = List.of(HttpMethod.HEAD, HttpMethod.GET,
            HttpMethod.POST, HttpMethod.PUT, HttpMethod.PATCH, HttpMethod.DELETE, HttpMethod.OPTIONS);

    @ExceptionHandler(BadRequestException.class)
    public ResponseEntity<Object> handleBadRequest(BadRequestException exception) {
        LOGGER.warn("BadRequest: [{}]", exception.getMessage());
        return errorResponse(HttpStatus.BAD_REQUEST, exception.getMessage());
    }

    @ExceptionHandler(ConstraintViolationException.class)
    public ResponseEntity<Object> handleConstraintViolation(ConstraintViolationException exception) {
        Set<ConstraintViolation<?>> violations = exception.getConstraintViolations();
        return validationErrorResponse(violations.stream().map(ConstraintViolation::getMessage));
    }

    @ExceptionHandler(HandlerMethodValidationException.class)
    public ResponseEntity<Object> handleMethodValidation(HandlerMethodValidationException exception) {
        return validationErrorResponse(exception.getAllValidationResults().stream()
                .flatMap(result -> result.getResolvableErrors().stream())
                .map(MessageSourceResolvable::getDefaultMessage));
    }

    @ExceptionHandler({NoHandlerFoundException.class, NoResourceFoundException.class})
    public ResponseEntity<Object> handleNotFound() {
        return errorMessage(HttpStatus.NOT_FOUND, null);
    }

    @ExceptionHandler(HttpRequestMethodNotSupportedException.class)
    public ResponseEntity<Object> handleMethodNotSupported(HttpRequestMethodNotSupportedException exception) {
        return ResponseEntity.status(HttpStatus.METHOD_NOT_ALLOWED)
                .contentType(MediaType.APPLICATION_JSON)
                .header(HttpHeaders.ALLOW, allowedMethods(exception))
                .body(new ErrorMessage(HttpStatus.METHOD_NOT_ALLOWED.value(),
                        defaultMessage(HttpStatus.METHOD_NOT_ALLOWED)));
    }

    @ExceptionHandler(HttpMediaTypeNotAcceptableException.class)
    public ResponseEntity<Object> handleMediaTypeNotAcceptable() {
        return errorMessage(HttpStatus.NOT_ACCEPTABLE, null);
    }

    @ExceptionHandler(HttpMediaTypeNotSupportedException.class)
    public ResponseEntity<Object> handleMediaTypeNotSupported() {
        return errorMessage(HttpStatus.UNSUPPORTED_MEDIA_TYPE, null);
    }

    @ExceptionHandler(HttpMessageNotReadableException.class)
    public ResponseEntity<Object> handleUnreadableMessage(HttpMessageNotReadableException exception) {
        LOGGER.warn("Unable to process JSON: [{}]", exception.getMessage());
        return errorMessage(HttpStatus.BAD_REQUEST, "Unable to process JSON");
    }

    @ExceptionHandler(MethodArgumentTypeMismatchException.class)
    public ResponseEntity<Object> handleParameterTypeMismatch(MethodArgumentTypeMismatchException exception) {
        Class<?> requiredType = exception.getRequiredType();
        if (requiredType != null && requiredType.isEnum()) {
            String permittedValues = Arrays.stream(requiredType.getEnumConstants())
                    .map(String::valueOf)
                    .collect(Collectors.joining(", "));
            return errorMessage(HttpStatus.BAD_REQUEST,
                    format("query param %s must be one of [%s]", exception.getName(), permittedValues));
        }
        return errorMessage(HttpStatus.NOT_FOUND, null);
    }

    @ExceptionHandler(ResponseStatusException.class)
    public ResponseEntity<Object> handleResponseStatus(ResponseStatusException exception) {
        return errorMessage(exception.getStatusCode(), exception.getReason());
    }

    @ExceptionHandler(Throwable.class)
    public ResponseEntity<Object> handleUnexpectedException(Throwable throwable) {
        long errorId = ThreadLocalRandom.current().nextLong();
        LOGGER.error(format("Error handling a request: %016x", errorId), throwable);
        return errorMessage(HttpStatus.INTERNAL_SERVER_ERROR, format(
                "There was an error processing your request. It has been logged (ID %016x).", errorId));
    }

    private ResponseEntity<Object> validationErrorResponse(Stream<String> messages) {
        List<String> violationMessages = messages.collect(Collectors.toList());
        violationMessages.forEach(LOGGER::error);
        return json(HttpStatus.UNPROCESSABLE_ENTITY,
                new ErrorResponse(ErrorIdentifier.GENERIC, violationMessages));
    }

    private ResponseEntity<Object> errorResponse(HttpStatus status, String message) {
        return json(status, new ErrorResponse(ErrorIdentifier.GENERIC, message));
    }

    private ResponseEntity<Object> errorMessage(HttpStatusCode status, String message) {
        return json(status, new ErrorMessage(status.value(),
                message != null ? message : defaultMessage(status)));
    }

    private String defaultMessage(HttpStatusCode status) {
        return format("HTTP %d %s", status.value(), HttpStatus.valueOf(status.value()).getReasonPhrase());
    }

    private ResponseEntity<Object> json(HttpStatusCode status, Object entity) {
        return ResponseEntity.status(status).contentType(MediaType.APPLICATION_JSON).body(entity);
    }

    private String allowedMethods(HttpRequestMethodNotSupportedException exception) {
        Set<HttpMethod> supported = exception.getSupportedHttpMethods();
        return Stream.concat(
                        supported == null ? Stream.empty()
                                : supported.stream().filter(method -> method != HttpMethod.HEAD),
                        Stream.of(HttpMethod.OPTIONS))
                .distinct()
                .sorted(Comparator.comparingInt(METHOD_ORDER::indexOf))
                .map(HttpMethod::name)
                .collect(Collectors.joining(","));
    }
}
