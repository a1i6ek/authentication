package com.example.app;

import jakarta.servlet.FilterChain;
import jakarta.servlet.ServletException;
import jakarta.servlet.http.HttpServletRequest;
import jakarta.servlet.http.HttpServletResponse;
import java.io.IOException;
import java.time.Duration;
import org.springframework.security.core.context.SecurityContextHolder;
import org.springframework.web.filter.OncePerRequestFilter;

/** Ends a session past its absolute lifetime however recently it was used; the idle lifetime is
    spring.session.timeout. */
class SessionLifetime extends OncePerRequestFilter {

    private final Duration absolute;

    SessionLifetime(Duration absolute) {
        this.absolute = absolute;
    }

    @Override
    protected void doFilterInternal(HttpServletRequest request, HttpServletResponse response, FilterChain chain)
            throws ServletException, IOException {
        var session = request.getSession(false);
        if (session != null && System.currentTimeMillis() - session.getCreationTime() > absolute.toMillis()) {
            session.invalidate();
            SecurityContextHolder.clearContext();
        }
        response.setHeader("Cache-Control", "private, no-store");
        chain.doFilter(request, response);
    }
}
