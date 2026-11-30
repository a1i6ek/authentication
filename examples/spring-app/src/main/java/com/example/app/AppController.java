package com.example.app;

import java.util.List;
import java.util.Map;
import org.springframework.beans.factory.annotation.Value;
import org.springframework.http.MediaType;
import org.springframework.security.core.annotation.AuthenticationPrincipal;
import org.springframework.security.oauth2.client.OAuth2AuthorizedClient;
import org.springframework.security.oauth2.client.annotation.RegisteredOAuth2AuthorizedClient;
import org.springframework.security.oauth2.core.oidc.user.OidcUser;
import org.springframework.security.oauth2.jwt.Jwt;
import org.springframework.security.web.csrf.CsrfToken;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RestController;
import org.springframework.web.client.RestClient;
import org.springframework.web.client.RestClientResponseException;
import org.springframework.web.util.HtmlUtils;

@RestController
public class AppController {

    private final RestClient http = RestClient.create();
    private final String baseUrl;

    AppController(@Value("${app.base-url}") String baseUrl) {
        this.baseUrl = baseUrl.replaceAll("/+$", "");
    }

    /** The API, behind the resource server chain: only a valid access token reaches it. */
    @GetMapping("/api/orders")
    Map<String, Object> orders(@AuthenticationPrincipal Jwt token) {
        return Map.of(
            "served_by", "spring-app",
            "for_user", token.getSubject(),
            "by_client", String.valueOf(token.getClaims().get("client_id")),
            "orders", List.of(Map.of("id", 1, "item", "Coffee beans"), Map.of("id", 2, "item", "Grinder")));
    }

    /** The home page: who is signed in, and the API called with their access token. */
    @GetMapping(value = "/", produces = MediaType.TEXT_HTML_VALUE)
    String home(@AuthenticationPrincipal OidcUser user,
                @RegisteredOAuth2AuthorizedClient("vard") OAuth2AuthorizedClient client,
                CsrfToken csrf) {
        String status;
        String body;
        try {
            body = http.get().uri(baseUrl + "/api/orders")
                .header("Authorization", "Bearer " + client.getAccessToken().getTokenValue())
                .retrieve().body(String.class);
            status = "200";
        } catch (RestClientResponseException failure) {
            status = String.valueOf(failure.getStatusCode().value());
            body = failure.getResponseBodyAsString();
        }
        return """
            <!doctype html>
            <html lang="en"><head><meta charset="utf-8"><title>Spring app</title>
            <style>body{font-family:system-ui,sans-serif;max-width:40rem;margin:3rem auto;padding:0 1rem}pre{background:#f4f4f5;padding:1rem;overflow:auto}</style>
            </head><body>
            <h1>Spring app</h1>
            <p>Signed in as <strong>%s</strong>.</p>
            <form method="post" action="/logout"><input type="hidden" name="%s" value="%s"><button>Sign out</button></form>
            <h2>GET /api/orders with your access token</h2>
            <p>Status %s</p>
            <pre>%s</pre>
            </body></html>
            """.formatted(HtmlUtils.htmlEscape(String.valueOf(user.getEmail())),
                csrf.getParameterName(), csrf.getToken(), status, HtmlUtils.htmlEscape(body));
    }
}
