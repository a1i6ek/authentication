package com.example.app;

import java.net.http.HttpClient;
import java.time.Duration;
import java.util.List;
import org.springframework.beans.factory.annotation.Value;
import org.springframework.context.annotation.Bean;
import org.springframework.context.annotation.Configuration;
import org.springframework.core.annotation.Order;
import org.springframework.http.HttpStatusCode;
import org.springframework.http.client.JdkClientHttpRequestFactory;
import org.springframework.http.converter.FormHttpMessageConverter;
import org.springframework.data.redis.core.StringRedisTemplate;
import org.springframework.security.config.annotation.web.builders.HttpSecurity;
import org.springframework.security.config.http.SessionCreationPolicy;
import org.springframework.security.oauth2.client.OAuth2AuthorizedClientManager;
import org.springframework.security.oauth2.client.OAuth2AuthorizedClientProviderBuilder;
import org.springframework.security.oauth2.client.RefreshTokenOAuth2AuthorizedClientProvider;
import org.springframework.security.oauth2.client.endpoint.OAuth2AccessTokenResponseClient;
import org.springframework.security.oauth2.client.endpoint.OAuth2AuthorizationCodeGrantRequest;
import org.springframework.security.oauth2.client.endpoint.RestClientAuthorizationCodeTokenResponseClient;
import org.springframework.security.oauth2.client.http.OAuth2ErrorResponseErrorHandler;
import org.springframework.security.oauth2.client.oidc.web.logout.OidcClientInitiatedLogoutSuccessHandler;
import org.springframework.security.oauth2.client.registration.ClientRegistrationRepository;
import org.springframework.security.oauth2.client.web.DefaultOAuth2AuthorizationRequestResolver;
import org.springframework.security.oauth2.client.web.DefaultOAuth2AuthorizedClientManager;
import org.springframework.security.oauth2.client.web.HttpSessionOAuth2AuthorizedClientRepository;
import org.springframework.security.oauth2.client.web.OAuth2AuthorizedClientRepository;
import org.springframework.security.oauth2.client.web.OAuth2AuthorizationRequestCustomizers;
import org.springframework.security.oauth2.core.http.converter.OAuth2AccessTokenResponseHttpMessageConverter;
import org.springframework.security.oauth2.jwt.DPoPProofJwtDecoderFactory;
import org.springframework.security.oauth2.jwt.JwtDecoder;
import org.springframework.security.oauth2.jwt.JwtValidators;
import org.springframework.security.oauth2.jwt.NimbusJwtDecoder;
import org.springframework.security.oauth2.server.resource.web.authentication.BearerTokenAuthenticationFilter;
import org.springframework.security.web.SecurityFilterChain;
import org.springframework.security.web.authentication.AnonymousAuthenticationFilter;
import org.springframework.web.client.RestClient;

@Configuration
public class SecurityConfig {

    /** The API: /api/** takes only an access token for this API with the scope it needs, as Bearer,
        or as DPoP with a proof when the token is bound to a key. Stateless: no session, no cookie. */
    @Bean
    @Order(1)
    SecurityFilterChain api(HttpSecurity http, @Value("${app.api-scope}") String scope, StringRedisTemplate redis)
            throws Exception {
        var proofs = new DPoPProofJwtDecoderFactory();
        proofs.setJwtValidatorFactory(DPoPProofJwtDecoderFactory.createDefaultJwtValidatorFactory(
            List.of(new ProofReplay(redis))));

        http.securityMatcher("/api/**")
            .authorizeHttpRequests(auth -> auth.anyRequest().hasAuthority("SCOPE_" + scope))
            .sessionManagement(session -> session.sessionCreationPolicy(SessionCreationPolicy.STATELESS))
            .csrf(csrf -> csrf.disable()) // tokens only: no cookie is read here
            .addFilterBefore(new BoundTokens(), BearerTokenAuthenticationFilter.class)
            .oauth2ResourceServer(server -> server
                .jwt(jwt -> {})
                .dPoP(dpop -> dpop.dPoPProofVerifierFactory(proofs)));
        return http.build();
    }

    /** An RFC 9068 access token: typ at+jwt (an ID token is refused), Vard as issuer, this API as audience. */
    @Bean
    JwtDecoder jwtDecoder(@Value("${spring.security.oauth2.client.provider.vard.issuer-uri}") String issuer,
                          @Value("${app.api-audience}") String audience) {
        NimbusJwtDecoder decoder = NimbusJwtDecoder.withIssuerLocation(issuer).build();
        decoder.setJwtValidator(JwtValidators.createAtJwtValidator().issuer(issuer).audience(audience).build());
        return decoder;
    }

    /** The web app: signs people in with the authorization code flow, PKCE and the client secret. */
    @Bean
    @Order(2)
    SecurityFilterChain web(HttpSecurity http, ClientRegistrationRepository clients, Tokens tokens,
                            @Value("${app.api-audience}") String audience,
                            @Value("${app.session-absolute-lifetime}") Duration absolute) throws Exception {
        // Every client sends PKCE (S256), a confidential one too, and names the API it wants a token for.
        var requests = new DefaultOAuth2AuthorizationRequestResolver(clients, "/oauth2/authorization");
        requests.setAuthorizationRequestCustomizer(OAuth2AuthorizationRequestCustomizers.withPkce()
            .andThen(request -> request.additionalParameters(params -> params.put("resource", audience))));

        var logout = new OidcClientInitiatedLogoutSuccessHandler(clients);
        logout.setPostLogoutRedirectUri("{baseUrl}/");

        http.authorizeHttpRequests(auth -> auth.anyRequest().authenticated())
            .addFilterBefore(new SessionLifetime(absolute), AnonymousAuthenticationFilter.class)
            .oauth2Login(login -> login
                .authorizationEndpoint(endpoint -> endpoint.authorizationRequestResolver(requests))
                .redirectionEndpoint(endpoint -> endpoint.baseUri("/callback")))
            // A new session id on signing in (no fixation); CSRF on by default, so sign-out is a POST
            // with the session's token: revoke the refresh token, end the session and its cookie,
            // then the provider's session.
            .sessionManagement(session -> session.sessionFixation(fixation -> fixation.changeSessionId()))
            .logout(out -> out
                .addLogoutHandler(tokens)
                .invalidateHttpSession(true)
                .deleteCookies("SESSION")
                .logoutSuccessHandler(logout));
        return http.build();
    }

    /** The tokens are kept in the person's session (in Redis, sealed), not in one process's memory. */
    @Bean
    OAuth2AuthorizedClientRepository authorizedClients() {
        return new HttpSessionOAuth2AuthorizedClientRepository();
    }

    /** Gets and refreshes tokens; a refresh rotates the refresh token, and the new one replaces it. */
    @Bean
    OAuth2AuthorizedClientManager authorizedClientManager(ClientRegistrationRepository clients,
                                                          OAuth2AuthorizedClientRepository authorized) {
        var refresh = new RefreshTokenOAuth2AuthorizedClientProvider();
        refresh.setClockSkew(Duration.ofSeconds(30));
        var manager = new DefaultOAuth2AuthorizedClientManager(clients, authorized);
        manager.setAuthorizedClientProvider(OAuth2AuthorizedClientProviderBuilder.builder()
            .authorizationCode()
            .provider(refresh)
            .build());
        return manager;
    }

    /** Spring's code exchange, over HTTP/1.1: on plain http the JDK client would first ask to
        upgrade to HTTP/2, which a development server may leave unanswered. */
    @Bean
    OAuth2AccessTokenResponseClient<OAuth2AuthorizationCodeGrantRequest> tokenClient() {
        var client = new RestClientAuthorizationCodeTokenResponseClient();
        var errors = new OAuth2ErrorResponseErrorHandler();
        client.setRestClient(RestClient.builder()
            .requestFactory(new JdkClientHttpRequestFactory(
                HttpClient.newBuilder().version(HttpClient.Version.HTTP_1_1).build()))
            .configureMessageConverters(converters -> {
                converters.addCustomConverter(new FormHttpMessageConverter());
                converters.addCustomConverter(new OAuth2AccessTokenResponseHttpMessageConverter());
            })
            .defaultStatusHandler(HttpStatusCode::isError,
                (request, response) -> errors.handleError(request.getURI(), request.getMethod(), response))
            .build());
        return client;
    }
}
