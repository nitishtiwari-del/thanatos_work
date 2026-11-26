package uk.gov.pay.ledger.web;

import jakarta.servlet.http.HttpServletResponse;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.context.MessageSourceResolvable;
import org.springframework.http.MediaType;
import org.springframework.http.converter.HttpMessageNotReadableException;
import org.springframework.validation.method.ParameterValidationResult;
import org.springframework.web.bind.annotation.ExceptionHandler;
import org.springframework.web.bind.annotation.RestControllerAdvice;
import org.springframework.web.method.annotation.HandlerMethodValidationException;
import uk.gov.pay.ledger.exception.BadRequestException;
import uk.gov.pay.ledger.exception.ConstraintViolationException;
import uk.gov.pay.ledger.exception.ErrorResponse;
import uk.gov.pay.ledger.exception.ErrorMessage;
import uk.gov.pay.ledger.exception.HttpStatusException;
import uk.gov.service.payments.commons.model.ErrorIdentifier;

import java.util.ArrayList;
import java.util.List;

/**
 * Translates the exceptions of the service's components into the responses the original service
 * answers: a bad request and its subclasses keep their message, a constraint violation lists the
 * messages of the violations, a status exception keeps its status and message, and anything else
 * is an internal error with an identifier. All of them are written as JSON.
 */
@RestControllerAdvice
public class LedgerExceptionHandler {

    private static final Logger LOGGER = LoggerFactory.getLogger(LedgerExceptionHandler.class);

    @ExceptionHandler(BadRequestException.class)
    public ErrorResponse badRequest(BadRequestException exception, HttpServletResponse response) {
        LOGGER.warn("BadRequest: [{}]", exception.getMessage());
        return json(response, 400, new ErrorResponse(ErrorIdentifier.GENERIC, exception.getMessage()));
    }

    @ExceptionHandler(HttpMessageNotReadableException.class)
    public ErrorMessage unreadable(HttpMessageNotReadableException exception, HttpServletResponse response) {
        return json(response, 400, new ErrorMessage(400, "Unable to process JSON"));
    }

    @ExceptionHandler(ConstraintViolationException.class)
    public ErrorResponse constraintViolation(ConstraintViolationException exception, HttpServletResponse response) {
        LOGGER.error(exception.getMessages().get(0));
        return json(response, 422, new ErrorResponse(ErrorIdentifier.GENERIC, exception.getMessages()));
    }

    /**
     * The messages of a handler method's violated parameter constraints, as the original service's
     * validation exception mapper lists them.
     */
    @ExceptionHandler(HandlerMethodValidationException.class)
    public ErrorResponse methodValidation(HandlerMethodValidationException exception, HttpServletResponse response) {
        List<String> messages = new ArrayList<>();
        for (ParameterValidationResult result : exception.getAllValidationResults()) {
            for (MessageSourceResolvable error : result.getResolvableErrors()) {
                messages.add(error.getDefaultMessage());
            }
        }
        if (!messages.isEmpty()) {
            LOGGER.error(messages.get(0));
        }
        return json(response, 422, new ErrorResponse(ErrorIdentifier.GENERIC, messages));
    }

    @ExceptionHandler(HttpStatusException.class)
    public ErrorMessage status(HttpStatusException exception, HttpServletResponse response) {
        return json(response, exception.getStatus(), new ErrorMessage(exception.getStatus(), exception.getMessage()));
    }

    @ExceptionHandler(Exception.class)
    public ErrorMessage internal(Exception exception, HttpServletResponse response) {
        LOGGER.error("Error handling a request", exception);
        String errorId = String.format("%016x", (long) (Math.random() * 0xFFFFFFFFFFFFFFFL));
        return json(response, 500,
                new ErrorMessage(500, "There was an error processing your request. It has been logged (ID " + errorId + ")."));
    }

    private <T> T json(HttpServletResponse response, int status, T entity) {
        response.setStatus(status);
        response.setContentType(MediaType.APPLICATION_JSON_VALUE);
        return entity;
    }
}
