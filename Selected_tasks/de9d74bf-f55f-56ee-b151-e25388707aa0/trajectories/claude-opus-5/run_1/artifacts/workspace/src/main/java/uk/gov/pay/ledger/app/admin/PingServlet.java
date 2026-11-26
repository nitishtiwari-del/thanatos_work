package uk.gov.pay.ledger.app.admin;

import jakarta.servlet.http.HttpServlet;
import jakarta.servlet.http.HttpServletRequest;
import jakarta.servlet.http.HttpServletResponse;

import java.io.IOException;
import java.io.PrintWriter;

/**
 * Answers the liveness check of the admin port.
 */
public class PingServlet extends HttpServlet {

    private static final String CONTENT_TYPE = "text/plain;charset=ISO-8859-1";
    private static final String CACHE_CONTROL = "must-revalidate,no-cache,no-store";
    private static final String CONTENT = "pong";

    @Override
    protected void doGet(HttpServletRequest request, HttpServletResponse response) throws IOException {
        response.setStatus(HttpServletResponse.SC_OK);
        response.setHeader("Cache-Control", CACHE_CONTROL);
        response.setContentType(CONTENT_TYPE);
        try (PrintWriter writer = response.getWriter()) {
            writer.println(CONTENT);
        }
    }
}
