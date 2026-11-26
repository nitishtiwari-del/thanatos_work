package uk.gov.pay.ledger.web;

import jakarta.servlet.http.HttpServletRequest;
import jakarta.servlet.http.HttpServletResponse;
import org.springframework.web.servlet.DispatcherServlet;

import java.io.IOException;

/**
 * The servlet the service dispatches requests through, replacing the framework's: OPTIONS
 * requests are routed by the service like any other method, without the servlet container
 * appending its own list of allowed methods to an answer the routing already wrote.
 */
public class LedgerDispatcherServlet extends DispatcherServlet {

    @Override
    protected void doOptions(HttpServletRequest request, HttpServletResponse response)
            throws jakarta.servlet.ServletException, IOException {
        processRequest(request, response);
    }
}
