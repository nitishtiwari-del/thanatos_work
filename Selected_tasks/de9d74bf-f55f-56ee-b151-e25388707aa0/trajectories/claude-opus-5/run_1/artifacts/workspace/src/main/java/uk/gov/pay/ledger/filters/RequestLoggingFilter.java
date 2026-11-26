package uk.gov.pay.ledger.filters;

import jakarta.servlet.FilterChain;
import jakarta.servlet.ServletException;
import jakarta.servlet.http.HttpServletRequest;
import jakarta.servlet.http.HttpServletResponse;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.slf4j.MDC;
import org.springframework.stereotype.Component;
import org.springframework.web.filter.OncePerRequestFilter;

import java.io.IOException;
import java.util.UUID;

import static uk.gov.pay.ledger.util.logging.LoggingKeys.MDC_REQUEST_ID_KEY;

/**
 * Logs the start and the end of every request to the service, under the request id the caller gave it.
 */
@Component
public class RequestLoggingFilter extends OncePerRequestFilter {

    private static final Logger LOGGER = LoggerFactory.getLogger(RequestLoggingFilter.class);
    private static final String HEADER_REQUEST_ID = "X-Request-Id";

    @Override
    protected void doFilterInternal(HttpServletRequest request, HttpServletResponse response,
                                    FilterChain filterChain) throws ServletException, IOException {
        String requestId = request.getHeader(HEADER_REQUEST_ID);
        MDC.put(MDC_REQUEST_ID_KEY, requestId == null ? UUID.randomUUID().toString() : requestId);

        String requestDescription = request.getMethod() + " to " + request.getRequestURI();
        long started = System.currentTimeMillis();
        try {
            LOGGER.info("{} began", requestDescription);
            filterChain.doFilter(request, response);
        } finally {
            LOGGER.info("{} ended - total time {}ms", requestDescription,
                    System.currentTimeMillis() - started);
            MDC.remove(MDC_REQUEST_ID_KEY);
        }
    }
}
