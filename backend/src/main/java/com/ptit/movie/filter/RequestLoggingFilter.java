package com.ptit.movie.filter;

import jakarta.servlet.Filter;
import jakarta.servlet.FilterChain;
import jakarta.servlet.FilterConfig;
import jakarta.servlet.ServletException;
import jakarta.servlet.ServletRequest;
import jakarta.servlet.ServletResponse;
import jakarta.servlet.http.HttpServletRequest;
import jakarta.servlet.http.HttpServletResponse;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.slf4j.MDC;
import org.springframework.stereotype.Component;
import org.springframework.web.util.ContentCachingRequestWrapper;

import java.io.IOException;
import java.nio.charset.StandardCharsets;
import java.util.UUID;

@Component
public class RequestLoggingFilter implements Filter {

    private static final Logger logger = LoggerFactory.getLogger(RequestLoggingFilter.class);
    private static final int MAX_BODY_LOG_LENGTH = 4_000;

    @Override
    public void init(FilterConfig filterConfig) throws ServletException {
        // Init
    }

    @Override
    public void doFilter(ServletRequest request, ServletResponse response, FilterChain chain)
            throws IOException, ServletException {
        HttpServletRequest req = (HttpServletRequest) request;
        HttpServletResponse res = (HttpServletResponse) response;

        String requestId = req.getHeader("X-Request-Id");
        if (requestId == null || requestId.isEmpty()) {
            requestId = UUID.randomUUID().toString();
        }

        MDC.put("requestId", requestId);
        
        // In a real scenario, extract userId from SecurityContext
        MDC.put("userId", "anonymous");

        long startTime = System.currentTimeMillis();
        
        logger.info("Request: {} {}", req.getMethod(), req.getRequestURI());

        ServletRequest requestToUse = shouldLogMovieBody(req) && !(request instanceof ContentCachingRequestWrapper)
                ? new ContentCachingRequestWrapper(req)
                : request;

        try {
            chain.doFilter(requestToUse, response);
        } finally {
            if (requestToUse instanceof ContentCachingRequestWrapper wrappedRequest) {
                logRequestBody(wrappedRequest);
            }
            long duration = System.currentTimeMillis() - startTime;
            logger.info("Response: {} {} - Status: {} - Duration: {}ms",
                    req.getMethod(), req.getRequestURI(), res.getStatus(), duration);
            MDC.clear();
        }
    }

    @Override
    public void destroy() {
        // Destroy
    }

    private boolean shouldLogMovieBody(HttpServletRequest request) {
        String method = request.getMethod();
        String uri = request.getRequestURI();
        return ("POST".equalsIgnoreCase(method) || "PUT".equalsIgnoreCase(method))
                && uri.matches(".*/admin/movies(/\\d+)?$");
    }

    private void logRequestBody(ContentCachingRequestWrapper request) {
        byte[] content = request.getContentAsByteArray();
        if (content.length == 0) {
            logger.debug("Movie request body: <empty>");
            return;
        }

        int length = Math.min(content.length, MAX_BODY_LOG_LENGTH);
        String body = new String(content, 0, length, StandardCharsets.UTF_8);
        if (content.length > MAX_BODY_LOG_LENGTH) {
            body = body + "...<truncated>";
        }
        logger.debug("Movie request body: {}", body);
    }
}
