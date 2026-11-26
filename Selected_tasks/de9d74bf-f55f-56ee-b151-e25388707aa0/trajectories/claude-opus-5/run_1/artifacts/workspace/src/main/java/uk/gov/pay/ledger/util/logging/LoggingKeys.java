package uk.gov.pay.ledger.util.logging;

/**
 * The names the service uses for the structured fields of its log output.
 */
public interface LoggingKeys {

    String AGREEMENT_EXTERNAL_ID = "agreement_external_id";
    String LEDGER_EVENT_ID = "ledger_event_id";
    String LEDGER_EVENT_TYPE = "ledger_event_type";
    String MDC_REQUEST_ID_KEY = "x_request_id";
    String RESOURCE_EXTERNAL_ID = "resource_external_id";
    String SQS_MESSAGE_ID = "sqs_message_id";
}
