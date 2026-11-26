package uk.gov.pay.ledger.web;

import jakarta.servlet.Filter;
import jakarta.servlet.FilterChain;
import jakarta.servlet.ServletException;
import jakarta.servlet.ServletRequest;
import jakarta.servlet.ServletResponse;
import jakarta.servlet.http.HttpServletResponse;

import java.io.IOException;
import java.util.Set;

/**
 * Rejects the HTTP methods the original service does not allow, before the requests are
 * dispatched, with the servlet container's own error answer.
 */
public class AllowedMethodsFilter implements Filter {

    private static final Set<String> ALLOWED_METHODS =
            Set.of("GET", "POST", "PUT", "DELETE", "HEAD", "OPTIONS", "PATCH");

    @Override
    public void doFilter(ServletRequest request, ServletResponse response, FilterChain chain)
            throws IOException, ServletException {
        if (!ALLOWED_METHODS.contains(((jakarta.servlet.http.HttpServletRequest) request).getMethod())) {
            ((HttpServletResponse) response).sendError(405);
            return;
        }
        chain.doFilter(request, response);
    }
}
