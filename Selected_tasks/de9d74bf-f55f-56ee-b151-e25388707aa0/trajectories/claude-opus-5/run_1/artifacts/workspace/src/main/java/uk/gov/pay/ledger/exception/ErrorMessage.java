package uk.gov.pay.ledger.exception;

import com.fasterxml.jackson.annotation.JsonInclude;
import com.fasterxml.jackson.annotation.JsonProperty;

import static com.fasterxml.jackson.annotation.JsonInclude.Include;

/**
 * The entity returned for errors that are not raised by the service itself, such as an unknown path,
 * an unsupported method or an unexpected exception.
 */
@JsonInclude(Include.NON_NULL)
public class ErrorMessage {

    @JsonProperty("code")
    private final Integer code;

    @JsonProperty("message")
    private final String message;

    public ErrorMessage(Integer code, String message) {
        this.code = code;
        this.message = message;
    }

    public Integer getCode() {
        return code;
    }

    public String getMessage() {
        return message;
    }
}
