package uk.gov.pay.ledger.filters;

import jakarta.servlet.http.HttpServletRequest;
import jakarta.servlet.http.HttpServletResponse;
import org.slf4j.MDC;
import org.springframework.stereotype.Component;
import org.springframework.web.servlet.HandlerInterceptor;
import org.springframework.web.servlet.HandlerMapping;

import java.util.List;
import java.util.Map;
import java.util.Optional;

import static uk.gov.pay.ledger.util.logging.LoggingKeys.AGREEMENT_EXTERNAL_ID;
import static uk.gov.pay.ledger.util.logging.LoggingKeys.LEDGER_EVENT_ID;

/**
 * Adds the identifiers in the path of a request to the logging context for as long as it is handled.
 */
@Component
public class LoggingMDCInterceptor implements HandlerInterceptor {

    public static final String PARENT_TRANSACTION_EXTERNAL_ID = "parent_transaction_external_id";
    public static final String TRANSACTION_EXTERNAL_ID = "transaction_external_id";

    private static final Map<String, String> MDC_KEY_BY_PATH_PARAMETER = Map.of(
            "eventId", LEDGER_EVENT_ID,
            "transactionExternalId", TRANSACTION_EXTERNAL_ID,
            "parentTransactionExternalId", PARENT_TRANSACTION_EXTERNAL_ID,
            "agreementExternalId", AGREEMENT_EXTERNAL_ID);

    @Override
    public boolean preHandle(HttpServletRequest request, HttpServletResponse response, Object handler) {
        MDC_KEY_BY_PATH_PARAMETER.forEach((pathParameter, mdcKey) ->
                getPathParameterFromRequest(pathParameter, request)
                        .ifPresent(value -> MDC.put(mdcKey, value)));
        return true;
    }

    @Override
    public void afterCompletion(HttpServletRequest request, HttpServletResponse response, Object handler,
                                Exception exception) {
        List.copyOf(MDC_KEY_BY_PATH_PARAMETER.values()).forEach(MDC::remove);
    }

    @SuppressWarnings("unchecked")
    private Optional<String> getPathParameterFromRequest(String parameterName, HttpServletRequest request) {
        Map<String, String> pathParameters = (Map<String, String>) request
                .getAttribute(HandlerMapping.URI_TEMPLATE_VARIABLES_ATTRIBUTE);
        return Optional.ofNullable(pathParameters).map(parameters -> parameters.get(parameterName));
    }
}
