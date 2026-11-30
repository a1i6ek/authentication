package com.example.app;

import jakarta.servlet.http.HttpServletRequest;
import jakarta.servlet.http.HttpServletResponse;
import java.net.URI;
import java.net.http.HttpClient;
import java.net.http.HttpRequest;
import java.net.http.HttpResponse;
import java.nio.charset.StandardCharsets;
import java.time.Duration;
import java.util.Base64;
import java.util.UUID;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.data.redis.core.StringRedisTemplate;
import org.springframework.data.redis.core.script.DefaultRedisScript;
import org.springframework.security.core.Authentication;
import org.springframework.security.oauth2.client.OAuth2AuthorizeRequest;
import org.springframework.security.oauth2.client.OAuth2AuthorizedClient;
import org.springframework.security.oauth2.client.OAuth2AuthorizedClientManager;
import org.springframework.security.oauth2.client.web.OAuth2AuthorizedClientRepository;
import org.springframework.security.web.authentication.logout.LogoutHandler;
import org.springframework.stereotype.Component;

import static java.net.URLEncoder.encode;

/** The signed-in person's tokens, which stay in their session on the server: an access token
    refreshed one request at a time per session, and the refresh token revoked on sign-out. */
@Component
public class Tokens implements LogoutHandler {

    private static final Logger log = LoggerFactory.getLogger(Tokens.class);
    private static final DefaultRedisScript<Long> RELEASE = new DefaultRedisScript<>(
        "if redis.call('GET', KEYS[1]) == ARGV[1] then return redis.call('DEL', KEYS[1]) end return 0", Long.class);

    private final OAuth2AuthorizedClientManager manager;
    private final OAuth2AuthorizedClientRepository clients;
    private final StringRedisTemplate redis;
    private final HttpClient http = HttpClient.newBuilder().version(HttpClient.Version.HTTP_1_1).build();

    Tokens(OAuth2AuthorizedClientManager manager, OAuth2AuthorizedClientRepository clients, StringRedisTemplate redis) {
        this.manager = manager;
        this.clients = clients;
        this.redis = redis;
    }

    /** An access token good for a while more. The manager refreshes one that is about to expire
        (rotating the refresh token); a lock in Redis keeps two requests of one session, on any
        instance, from spending the same refresh token. */
    public String accessToken(Authentication user, HttpServletRequest request, HttpServletResponse response) {
        String lock = "spring-app:refresh-lock:" + request.getSession().getId();
        String holder = UUID.randomUUID().toString();
        try {
            for (int attempt = 0; !Boolean.TRUE.equals(redis.opsForValue().setIfAbsent(lock, holder, Duration.ofSeconds(15))); attempt++) {
                if (attempt >= 50) throw new IllegalStateException("another refresh of this session did not finish");
                Thread.sleep(100);
            }
            OAuth2AuthorizedClient client = manager.authorize(OAuth2AuthorizeRequest.withClientRegistrationId("vard")
                .principal(user)
                .attribute(HttpServletRequest.class.getName(), request)
                .attribute(HttpServletResponse.class.getName(), response)
                .build());
            if (client == null) throw new IllegalStateException("no tokens for this session");
            return client.getAccessToken().getTokenValue();
        } catch (InterruptedException e) {
            Thread.currentThread().interrupt();
            throw new IllegalStateException(e);
        } finally {
            redis.execute(RELEASE, java.util.List.of(lock), holder);
        }
    }

    /** On sign-out: ending the session here does not end the refresh token at the provider, so
        it is revoked (RFC 7009), then forgotten with the session. */
    @Override
    public void logout(HttpServletRequest request, HttpServletResponse response, Authentication user) {
        if (user == null) return;
        OAuth2AuthorizedClient client = clients.loadAuthorizedClient("vard", user, request);
        if (client == null || client.getRefreshToken() == null) return;
        var registration = client.getClientRegistration();
        Object endpoint = registration.getProviderDetails().getConfigurationMetadata().get("revocation_endpoint");
        if (endpoint == null) return;
        String basic = Base64.getEncoder().encodeToString(
            (encode(registration.getClientId(), StandardCharsets.UTF_8) + ":"
                + encode(registration.getClientSecret(), StandardCharsets.UTF_8)).getBytes(StandardCharsets.UTF_8));
        try {
            var answer = http.send(HttpRequest.newBuilder(URI.create(endpoint.toString()))
                .header("Authorization", "Basic " + basic)
                .header("Content-Type", "application/x-www-form-urlencoded")
                .POST(HttpRequest.BodyPublishers.ofString("token_type_hint=refresh_token&token="
                    + encode(client.getRefreshToken().getTokenValue(), StandardCharsets.UTF_8)))
                .timeout(Duration.ofSeconds(5))
                .build(), HttpResponse.BodyHandlers.discarding());
            if (answer.statusCode() != 200) log.warn("revoking the refresh token: the provider answered {}", answer.statusCode());
        } catch (Exception e) {
            log.warn("revoking the refresh token: {}", e.getMessage());
        } finally {
            clients.removeAuthorizedClient("vard", user, request, response);
        }
    }
}
