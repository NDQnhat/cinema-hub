package com.ptit.movie.service.impl;

import com.fasterxml.jackson.databind.JsonNode;
import com.fasterxml.jackson.databind.ObjectMapper;
import com.ptit.movie.exception.BusinessException;
import io.jsonwebtoken.Claims;
import io.jsonwebtoken.Jwts;
import lombok.RequiredArgsConstructor;
import lombok.extern.slf4j.Slf4j;
import org.springframework.beans.factory.annotation.Value;
import org.springframework.http.client.SimpleClientHttpRequestFactory;
import org.springframework.stereotype.Service;
import org.springframework.util.StringUtils;
import org.springframework.web.client.RestTemplate;

import java.math.BigInteger;
import java.nio.charset.StandardCharsets;
import java.security.KeyFactory;
import java.security.interfaces.RSAPublicKey;
import java.security.spec.RSAPublicKeySpec;
import java.time.Instant;
import java.util.Base64;
import java.util.List;
import java.util.Map;
import java.util.Set;
import java.util.concurrent.ConcurrentHashMap;

@Service
@RequiredArgsConstructor
@Slf4j
public class GoogleTokenVerifierService {

    private static final String GOOGLE_CERTS_URL = "https://www.googleapis.com/oauth2/v3/certs";
    private static final Set<String> VALID_ISSUERS = Set.of("accounts.google.com", "https://accounts.google.com");

    public record GoogleUserInfo(String sub, String email, String fullName, String avatarUrl) {
    }

    private final ObjectMapper objectMapper;

    @Value("${app.google.client-id:}")
    private String googleClientId;

    private final Map<String, RSAPublicKey> cachedKeys = new ConcurrentHashMap<>();
    private volatile Instant cacheExpiry = Instant.EPOCH;

    public GoogleUserInfo verifyIdToken(String idToken) {
        if (!StringUtils.hasText(googleClientId)) {
            throw new BusinessException("Đăng nhập Google chưa được cấu hình trên máy chủ (thiếu GOOGLE_CLIENT_ID)");
        }
        if (!StringUtils.hasText(idToken)) {
            throw new BusinessException("Google ID token là bắt buộc");
        }

        String[] parts = idToken.split("\\.");
        if (parts.length != 3) {
            throw new BusinessException("Google ID token không hợp lệ");
        }

        String kid;
        try {
            byte[] headerBytes = Base64.getUrlDecoder().decode(parts[0]);
            JsonNode header = objectMapper.readTree(new String(headerBytes, StandardCharsets.UTF_8));
            kid = header.path("kid").asText(null);
        } catch (Exception ex) {
            throw new BusinessException("Không thể đọc thông tin token Google");
        }

        RSAPublicKey publicKey = resolvePublicKey(kid);
        Claims claims;
        try {
            claims = Jwts.parser()
                    .verifyWith(publicKey)
                    .build()
                    .parseSignedClaims(idToken)
                    .getPayload();
        } catch (Exception ex) {
            log.warn("Google ID token verification failed: {}", ex.getMessage());
            throw new BusinessException("Xác thực Google token thất bại hoặc token đã hết hạn");
        }

        String issuer = claims.getIssuer();
        if (!StringUtils.hasText(issuer) || !VALID_ISSUERS.contains(issuer)) {
            throw new BusinessException("Google token issuer không hợp lệ");
        }

        if (!audienceMatches(claims)) {
            throw new BusinessException("Google token audience không khớp ứng dụng");
        }

        Object rawEmailVerified = claims.get("email_verified");
        boolean isEmailVerified = Boolean.TRUE.equals(rawEmailVerified)
                || "true".equalsIgnoreCase(String.valueOf(rawEmailVerified));
        if (!isEmailVerified) {
            throw new BusinessException("Tài khoản Google chưa xác thực email");
        }

        String email = claims.get("email", String.class);
        if (!StringUtils.hasText(email)) {
            throw new BusinessException("Không lấy được email từ tài khoản Google");
        }

        String sub = claims.getSubject();
        String name = claims.get("name", String.class);
        String picture = claims.get("picture", String.class);

        return new GoogleUserInfo(
                sub,
                email.trim().toLowerCase(),
                StringUtils.hasText(name) ? name.trim() : email.substring(0, email.indexOf('@')),
                picture
        );
    }

    private boolean audienceMatches(Claims claims) {
        if (claims.getAudience() != null && claims.getAudience().contains(googleClientId.trim())) {
            return true;
        }
        Object rawAud = claims.get("aud");
        if (rawAud instanceof String str) {
            return googleClientId.trim().equals(str);
        }
        if (rawAud instanceof List<?> list) {
            return list.contains(googleClientId.trim());
        }
        return false;
    }

    private synchronized RSAPublicKey resolvePublicKey(String kid) {
        if (!StringUtils.hasText(kid)) {
            throw new BusinessException("Google token thiếu key id");
        }
        if (Instant.now().isAfter(cacheExpiry) || !cachedKeys.containsKey(kid)) {
            refreshGoogleCerts();
        }
        RSAPublicKey key = cachedKeys.get(kid);
        if (key == null) {
            throw new BusinessException("Không tìm thấy khóa công khai Google phù hợp");
        }
        return key;
    }

    private void refreshGoogleCerts() {
        try {
            SimpleClientHttpRequestFactory factory = new SimpleClientHttpRequestFactory();
            factory.setConnectTimeout(5000);
            factory.setReadTimeout(5000);
            RestTemplate restTemplate = new RestTemplate(factory);

            String response = restTemplate.getForObject(GOOGLE_CERTS_URL, String.class);
            if (!StringUtils.hasText(response)) {
                throw new BusinessException("Không nhận được danh sách khóa từ Google");
            }
            JsonNode root = objectMapper.readTree(response);
            JsonNode keys = root.path("keys");
            if (!keys.isArray()) {
                throw new BusinessException("Định dạng JWKS Google không hợp lệ");
            }

            Map<String, RSAPublicKey> refreshed = new ConcurrentHashMap<>();
            KeyFactory keyFactory = KeyFactory.getInstance("RSA");
            for (JsonNode keyNode : keys) {
                String keyId = keyNode.path("kid").asText(null);
                String modulusB64 = keyNode.path("n").asText(null);
                String exponentB64 = keyNode.path("e").asText(null);
                if (StringUtils.hasText(keyId) && StringUtils.hasText(modulusB64) && StringUtils.hasText(exponentB64)) {
                    BigInteger modulus = new BigInteger(1, Base64.getUrlDecoder().decode(modulusB64));
                    BigInteger exponent = new BigInteger(1, Base64.getUrlDecoder().decode(exponentB64));
                    RSAPublicKey rsaKey = (RSAPublicKey) keyFactory.generatePublic(new RSAPublicKeySpec(modulus, exponent));
                    refreshed.put(keyId, rsaKey);
                }
            }
            cachedKeys.clear();
            cachedKeys.putAll(refreshed);
            cacheExpiry = Instant.now().plusSeconds(3600);
        } catch (BusinessException ex) {
            throw ex;
        } catch (Exception ex) {
            log.error("Failed to fetch Google JWKS certs: {}", ex.getMessage());
            throw new BusinessException("Không thể kết nối xác thực với Google lúc này");
        }
    }
}
