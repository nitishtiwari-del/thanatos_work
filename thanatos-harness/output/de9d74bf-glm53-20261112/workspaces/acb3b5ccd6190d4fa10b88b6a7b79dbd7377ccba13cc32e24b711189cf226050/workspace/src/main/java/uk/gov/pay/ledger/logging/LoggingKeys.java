package uk.gov.pay.ledger.logging;

/**
 * The keys of the structured log entries and the diagnostic context of the original service's
 * logging module, reimplemented for the services that log with them.
 */
public interface LoggingKeys {

    String PAYMENT_TYPE = "payment_type";
    String RESOURCE_TYPE = "resource_type";
    String PROVIDER = "provider";
    String WALLET = "wallet";
    String GATEWAY_ACCOUNT_TYPE = "gateway_account_type";
    String GATEWAY_CARD_OPERATION = "gateway_card_operation";
    String AMOUNT = "amount";
    String MANDATE_EXTERNAL_ID = "mandate_external_id";
    String PROVIDER_PAYMENT_ID = "provider_payment_id";
    String PROVIDER_EVENT_ID = "provider_event_id";
    String SERVICE_PAYMENT_REFERENCE = "service_reference";
    String GATEWAY_ACCOUNT_ID = "gateway_account_id";
    String LEDGER_EVENT_ID = "ledger_event_id";
    String LEDGER_EVENT_TYPE = "ledger_event_type";
    String DIRECT_DEBIT_INTERNAL_EVENT_TYPE = "direct_debit_internal_event_type";
    String CURRENT_INTERNAL_STATE = "current_internal_state";
    String PREVIOUS_INTERNAL_STATUS = "previous_internal_status";
    String WORLDPAY_LAST_EVENT = "worldpay_last_event";
    String SMARTPAY_RESULT_CODE = "smartpay_result_code";
    String EPDQ_STATUS = "epdq_status";
    String STRIPE_STATUS = "stripe_status";
    String GOCARDLESS_PAYMENT_ACTION = "gocardless_action";
    String HTTP_STATUS = "status_code";
    String METHOD = "method";
    String URL = "url";
    String RESPONSE_TIME = "response_time";
    String REMOTE_HTTP_STATUS = "remote_http_status";
    String REMOTE_ADDRESS = "remote_address";
    String AWS_ERROR_CODE = "aws_error_code";
    String PAYMENT_EXTERNAL_ID = "payment_external_id";
    String REFUND_EXTERNAL_ID = "refund_external_id";
    String RESOURCE_EXTERNAL_ID = "resource_external_id";
    String SECURE_TOKEN = "secure_token";
    String MDC_REQUEST_ID_KEY = "x_request_id";
    String USER_EXTERNAL_ID = "user_external_id";
    String SERVICE_EXTERNAL_ID = "service_external_id";
    String GATEWAY_ERROR = "gateway_error";
    String GATEWAY_PAYOUT_ID = "gateway_payout_id";
    String CONNECT_ACCOUNT_ID = "stripe_connect_account_id";
    String PSP_ACCOUNT_ID = "psp_account_id";
    String STRIPE_EVENT_ID = "stripe_event_id";
    String GATEWAY_DISPUTE_ID = "gateway_dispute_id";
    String DISPUTE_EXTERNAL_ID = "dispute_external_id";
    String AGREEMENT_EXTERNAL_ID = "agreement_external_id";
    String AUTHORISATION_MODE = "authorisation_mode";
    String PAYMENT_INSTRUMENT_EXTERNAL_ID = "payment_instrument_external_id";
    String SQS_MESSAGE_ID = "sqs_message_id";
    String GATEWAY_TRANSACTION_ID = "gateway_transaction_id";
}
