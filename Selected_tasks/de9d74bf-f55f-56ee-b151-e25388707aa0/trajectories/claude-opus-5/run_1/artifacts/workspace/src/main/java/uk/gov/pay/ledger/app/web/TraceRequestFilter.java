package uk.gov.pay.ledger.app.web;

import jakarta.servlet.FilterChain;
import jakarta.servlet.ServletException;
import jakarta.servlet.http.HttpServletRequest;
import jakarta.servlet.http.HttpServletResponse;
import org.springframework.http.HttpHeaders;
import org.springframework.http.HttpMethod;
import org.springframework.stereotype.Component;
import org.springframework.web.filter.OncePerRequestFilter;

import java.io.IOException;

/**
 * Refuses TRACE, which the service has never answered.
 */
@Component
public class TraceRequestFilter extends OncePerRequestFilter {

    private static final String CACHE_CONTROL = "must-revalidate,no-cache,no-store";

    @Override
    protected void doFilterInternal(HttpServletRequest request, HttpServletResponse response,
                                    FilterChain filterChain) throws ServletException, IOException {
        if (HttpMethod.TRACE.matches(request.getMethod())) {
            response.setStatus(HttpServletResponse.SC_METHOD_NOT_ALLOWED);
            response.setHeader(HttpHeaders.CACHE_CONTROL, CACHE_CONTROL);
            return;
        }
        filterChain.doFilter(request, response);
    }
}
