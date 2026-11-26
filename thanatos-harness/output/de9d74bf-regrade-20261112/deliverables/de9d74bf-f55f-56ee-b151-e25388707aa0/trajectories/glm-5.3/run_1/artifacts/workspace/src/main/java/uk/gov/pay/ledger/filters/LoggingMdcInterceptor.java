package uk.gov.pay.ledger.filters;

import jakarta.servlet.http.HttpServletRequest;
import jakarta.servlet.http.HttpServletResponse;
import org.slf4j.MDC;
import org.springframework.web.servlet.HandlerInterceptor;
import org.springframework.web.servlet.HandlerMapping;

import java.util.List;
import java.util.Map;
import java.util.Optional;

import static uk.gov.pay.ledger.logging.LoggingKeys.AGREEMENT_EXTERNAL_ID;
import static uk.gov.pay.ledger.logging.LoggingKeys.LEDGER_EVENT_ID;

/**
 * Puts the path parameters of the matched route in the diagnostic context of the logs while the
 * request is handled, and removes them again afterwards, as the original service's request and
 * response filters do.
 */
public class LoggingMdcInterceptor implements HandlerInterceptor {

    public static final String PARENT_TRANSACTION_EXTERNAL_ID = "parent_transaction_external_id";
    public static final String TRANSACTION_EXTERNAL_ID = "transaction_external_id";

    @Override
    public boolean preHandle(HttpServletRequest request, HttpServletResponse response, Object handler) {
        pathParameter(request, "eventId").ifPresent(eventId -> MDC.put(LEDGER_EVENT_ID, eventId));
        pathParameter(request, "transactionExternalId")
                .ifPresent(transactionExternalId -> MDC.put(TRANSACTION_EXTERNAL_ID, transactionExternalId));
        pathParameter(request, "parentTransactionExternalId")
                .ifPresent(parentTransactionExternalId -> MDC.put(PARENT_TRANSACTION_EXTERNAL_ID, parentTransactionExternalId));
        pathParameter(request, "agreementExternalId")
                .ifPresent(agreementExternalId -> MDC.put(AGREEMENT_EXTERNAL_ID, agreementExternalId));
        return true;
    }

    @Override
    public void afterCompletion(HttpServletRequest request, HttpServletResponse response, Object handler, Exception ex) {
        List.of(LEDGER_EVENT_ID, TRANSACTION_EXTERNAL_ID, PARENT_TRANSACTION_EXTERNAL_ID, AGREEMENT_EXTERNAL_ID)
                .forEach(MDC::remove);
    }

    private Optional<String> pathParameter(HttpServletRequest request, String name) {
        Map<?, ?> pathParameters = (Map<?, ?>) request.getAttribute(HandlerMapping.URI_TEMPLATE_VARIABLES_ATTRIBUTE);
        return Optional.ofNullable(pathParameters == null ? null : (String) pathParameters.get(name));
    }
}
