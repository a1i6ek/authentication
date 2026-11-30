package com.example.app;

import jakarta.servlet.FilterChain;
import jakarta.servlet.ServletException;
import jakarta.servlet.http.HttpServletRequest;
import jakarta.servlet.http.HttpServletResponse;
import java.io.IOException;
import com.nimbusds.jwt.JWTParser;
import java.text.ParseException;
import org.springframework.web.filter.OncePerRequestFilter;

/** Refuses a token bound to a key (one with a cnf claim) when it is sent as Bearer: without its
    proof the binding would mean nothing, and this API asks for no proofs (the provider issues
    bearer tokens only, ADR 0014). The token is only peeked at, never trusted: this filter can
    refuse a request, never let one through. */
class BoundTokens extends OncePerRequestFilter {

    @Override
    protected void doFilterInternal(HttpServletRequest request, HttpServletResponse response, FilterChain chain)
            throws ServletException, IOException {
        String authorization = request.getHeader("Authorization");
        if (authorization != null && authorization.regionMatches(true, 0, "Bearer ", 0, 7)) {
            try {
                if (JWTParser.parse(authorization.substring(7).trim()).getJWTClaimsSet().getClaim("cnf") != null) {
                    response.setHeader("WWW-Authenticate",
                        "Bearer error=\"invalid_token\", error_description=\"this access token is bound to a key and cannot be used as a bearer token\"");
                    response.sendError(HttpServletResponse.SC_UNAUTHORIZED);
                    return;
                }
            } catch (ParseException ignored) {
                // Not a JWT: the resource server refuses it next.
            }
        }
        chain.doFilter(request, response);
    }
}
