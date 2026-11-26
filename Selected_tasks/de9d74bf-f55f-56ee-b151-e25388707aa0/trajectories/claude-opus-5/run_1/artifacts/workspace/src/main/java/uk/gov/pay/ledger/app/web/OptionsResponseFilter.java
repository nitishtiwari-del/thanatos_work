package uk.gov.pay.ledger.app.web;

import jakarta.servlet.FilterChain;
import jakarta.servlet.ServletException;
import jakarta.servlet.http.HttpServletRequest;
import jakarta.servlet.http.HttpServletResponse;
import org.springframework.http.HttpHeaders;
import org.springframework.http.HttpMethod;
import org.springframework.http.MediaType;
import org.springframework.stereotype.Component;
import org.springframework.web.filter.OncePerRequestFilter;

import java.io.IOException;
import java.nio.charset.StandardCharsets;
import java.util.Arrays;
import java.util.Comparator;
import java.util.List;
import java.util.stream.Collectors;

/**
 * Answers OPTIONS with the methods a path allows, in the order and the form the service has always used:
 * the methods comma separated in the Allow header and as a plain text entity.
 */
@Component
public class OptionsResponseFilter extends OncePerRequestFilter {

    private static final List<String> METHOD_ORDER = List.of(HttpMethod.HEAD.name(), HttpMethod.GET.name(),
            HttpMethod.POST.name(), HttpMethod.PUT.name(), HttpMethod.PATCH.name(),
            HttpMethod.DELETE.name(), HttpMethod.OPTIONS.name());

    @Override
    protected void doFilterInternal(HttpServletRequest request, HttpServletResponse response,
                                    FilterChain filterChain) throws ServletException, IOException {
        filterChain.doFilter(request, response);

        String allow = response.getHeader(HttpHeaders.ALLOW);
        if (!HttpMethod.OPTIONS.matches(request.getMethod())
                || response.getStatus() != HttpServletResponse.SC_OK
                || allow == null
                || response.isCommitted()) {
            return;
        }

        List<String> methods = Arrays.stream(allow.split(","))
                .map(String::trim)
                .sorted(Comparator.comparingInt(METHOD_ORDER::indexOf))
                .collect(Collectors.toList());
        response.setHeader(HttpHeaders.ALLOW, String.join(",", methods));
        response.setContentType(MediaType.TEXT_PLAIN_VALUE);
        response.getOutputStream().write(String.join(", ", methods).getBytes(StandardCharsets.ISO_8859_1));
    }
}
