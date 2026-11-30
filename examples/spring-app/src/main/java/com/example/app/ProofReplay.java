package com.example.app;

import java.time.Duration;
import org.springframework.data.redis.core.StringRedisTemplate;
import org.springframework.security.oauth2.core.OAuth2Error;
import org.springframework.security.oauth2.core.OAuth2TokenValidator;
import org.springframework.security.oauth2.core.OAuth2TokenValidatorResult;
import org.springframework.security.oauth2.jwt.Jwt;

/** Each DPoP proof once, across every instance: the first to record its jti in Redis wins.
    Spring's own check remembers proofs in one process only. */
class ProofReplay implements OAuth2TokenValidator<Jwt> {

    private final StringRedisTemplate redis;

    ProofReplay(StringRedisTemplate redis) {
        this.redis = redis;
    }

    @Override
    public OAuth2TokenValidatorResult validate(Jwt proof) {
        String jti = proof.getId();
        if (jti == null || jti.isEmpty() || jti.length() > 256) {
            return OAuth2TokenValidatorResult.failure(new OAuth2Error("invalid_dpop_proof", "the DPoP proof needs a jti", null));
        }
        String thumbprint;
        try {
            @SuppressWarnings("unchecked")
            var jwk = (java.util.Map<String, Object>) proof.getHeaders().get("jwk");
            thumbprint = com.nimbusds.jose.jwk.JWK.parse(jwk).computeThumbprint().toString();
        } catch (Exception e) {
            return OAuth2TokenValidatorResult.failure(new OAuth2Error("invalid_dpop_proof", "the DPoP proof carries no usable key", null));
        }
        String key = "spring-app:dpop:" + thumbprint + ":" + jti;
        if (!Boolean.TRUE.equals(redis.opsForValue().setIfAbsent(key, "1", Duration.ofMinutes(2)))) {
            return OAuth2TokenValidatorResult.failure(new OAuth2Error("invalid_dpop_proof", "the DPoP proof has been used before", null));
        }
        return OAuth2TokenValidatorResult.success();
    }
}
