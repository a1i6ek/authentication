package com.example.app;

import java.nio.ByteBuffer;
import java.security.GeneralSecurityException;
import java.security.SecureRandom;
import java.util.Base64;
import javax.crypto.Cipher;
import javax.crypto.spec.GCMParameterSpec;
import javax.crypto.spec.SecretKeySpec;
import org.springframework.beans.factory.annotation.Value;
import org.springframework.context.annotation.Bean;
import org.springframework.context.annotation.Configuration;
import org.springframework.data.redis.serializer.JdkSerializationRedisSerializer;
import org.springframework.data.redis.serializer.RedisSerializer;
import org.springframework.data.redis.serializer.SerializationException;

/** Seals every session attribute Spring Session writes to Redis (AES-256-GCM), so the tokens
    kept there are no use to whoever reads Redis or a backup of it without SESSION_KEY. */
@Configuration
public class SessionSealing {

    private static final SecureRandom RANDOM = new SecureRandom();

    @Bean("springSessionDefaultRedisSerializer")
    RedisSerializer<Object> sealedSerializer(@Value("${app.session-key}") String encoded) {
        byte[] key = Base64.getDecoder().decode(encoded);
        if (key.length != 32) {
            throw new IllegalStateException("SESSION_KEY must be 32 bytes, base64 encoded (openssl rand -base64 32)");
        }
        var secret = new SecretKeySpec(key, "AES");
        var plain = new JdkSerializationRedisSerializer();
        return new RedisSerializer<>() {
            @Override
            public byte[] serialize(Object value) {
                if (value == null) return null;
                try {
                    byte[] iv = new byte[12];
                    RANDOM.nextBytes(iv);
                    var cipher = Cipher.getInstance("AES/GCM/NoPadding");
                    cipher.init(Cipher.ENCRYPT_MODE, secret, new GCMParameterSpec(128, iv));
                    byte[] sealed = cipher.doFinal(plain.serialize(value));
                    return ByteBuffer.allocate(iv.length + sealed.length).put(iv).put(sealed).array();
                } catch (GeneralSecurityException e) {
                    throw new SerializationException("sealing a session attribute", e);
                }
            }

            @Override
            public Object deserialize(byte[] bytes) {
                if (bytes == null || bytes.length < 12) return null;
                try {
                    var cipher = Cipher.getInstance("AES/GCM/NoPadding");
                    cipher.init(Cipher.DECRYPT_MODE, secret, new GCMParameterSpec(128, bytes, 0, 12));
                    return plain.deserialize(cipher.doFinal(bytes, 12, bytes.length - 12));
                } catch (GeneralSecurityException e) {
                    // Sealed under another key, or altered: no value.
                    return null;
                }
            }
        };
    }
}
