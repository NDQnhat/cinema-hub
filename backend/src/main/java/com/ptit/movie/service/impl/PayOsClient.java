package com.ptit.movie.service.impl;

import com.fasterxml.jackson.core.JsonProcessingException;
import com.fasterxml.jackson.core.type.TypeReference;
import com.fasterxml.jackson.databind.JsonNode;
import com.fasterxml.jackson.databind.ObjectMapper;
import com.ptit.movie.dto.response.PayOsPaymentLinkResponse;
import com.ptit.movie.exception.BusinessException;
import java.math.BigDecimal;
import java.nio.charset.StandardCharsets;
import java.security.MessageDigest;
import java.time.Instant;
import java.util.LinkedHashMap;
import java.util.Map;
import java.util.TreeMap;
import javax.crypto.Mac;
import javax.crypto.spec.SecretKeySpec;
import lombok.RequiredArgsConstructor;
import lombok.extern.slf4j.Slf4j;
import org.springframework.beans.factory.annotation.Value;
import org.springframework.http.HttpEntity;
import org.springframework.http.HttpHeaders;
import org.springframework.http.HttpMethod;
import org.springframework.http.MediaType;
import org.springframework.http.ResponseEntity;
import org.springframework.stereotype.Service;
import org.springframework.util.StringUtils;
import org.springframework.web.client.RestClientException;
import org.springframework.web.client.RestTemplate;

@Service
@RequiredArgsConstructor
@Slf4j
public class PayOsClient {
    private static final String SUCCESS_CODE = "00";

    private final ObjectMapper objectMapper;
    private final RestTemplate restTemplate = createRestTemplate();

    private static RestTemplate createRestTemplate() {
        org.springframework.http.client.SimpleClientHttpRequestFactory factory = new org.springframework.http.client.SimpleClientHttpRequestFactory();
        factory.setConnectTimeout(java.time.Duration.ofSeconds(5));
        factory.setReadTimeout(java.time.Duration.ofSeconds(15));
        return new RestTemplate(factory);
    }

    @Value("${app.payos.api-url:https://api-merchant.payos.vn}")
    private String apiUrl;

    @Value("${app.payos.client-id:}")
    private String clientId;

    @Value("${app.payos.api-key:}")
    private String apiKey;

    @Value("${app.payos.checksum-key:}")
    private String checksumKey;

    @Value("${app.payos.expire-minutes:15}")
    private long expireMinutes;

    public PayOsPaymentLinkResponse createPaymentLink(
            Long orderCode,
            BigDecimal amount,
            String description,
            String buyerName,
            String buyerEmail,
            String buyerPhone,
            String returnUrl,
            String cancelUrl
    ) {
        assertConfigured();
        int normalizedAmount = normalizeAmount(amount);
        String cleanDescription = normalizeDescription(description);

        Map<String, Object> payload = new LinkedHashMap<>();
        payload.put("orderCode", orderCode);
        payload.put("amount", normalizedAmount);
        payload.put("description", cleanDescription);
        if (StringUtils.hasText(buyerName)) payload.put("buyerName", buyerName);
        if (StringUtils.hasText(buyerEmail)) payload.put("buyerEmail", buyerEmail);
        if (StringUtils.hasText(buyerPhone)) payload.put("buyerPhone", buyerPhone);
        payload.put("returnUrl", returnUrl);
        payload.put("cancelUrl", cancelUrl);
        payload.put("expiredAt", Instant.now().plusSeconds(expireMinutes * 60).getEpochSecond());
        payload.put("signature", hmacSha256(checksumKey, buildCreatePaymentSignatureData(
                orderCode,
                normalizedAmount,
                cleanDescription,
                returnUrl,
                cancelUrl
        )));

        try {
            ResponseEntity<JsonNode> response = restTemplate.exchange(
                    normalizeApiUrl() + "/v2/payment-requests",
                    HttpMethod.POST,
                    new HttpEntity<>(payload, authHeaders()),
                    JsonNode.class
            );
            return parsePaymentLinkResponse(response.getBody(), "Cannot create payOS payment link");
        } catch (RestClientException ex) {
            log.warn("Cannot create payOS payment link for orderCode={}: {}", orderCode, ex.getMessage());
            throw new BusinessException("Cannot create payOS payment link");
        }
    }

    public String getPaymentStatus(Long orderCode) {
        assertConfigured();
        try {
            ResponseEntity<JsonNode> response = restTemplate.exchange(
                    normalizeApiUrl() + "/v2/payment-requests/" + orderCode,
                    HttpMethod.GET,
                    new HttpEntity<>(authHeaders()),
                    JsonNode.class
            );
            JsonNode body = response.getBody();
            if (body == null || !SUCCESS_CODE.equals(body.path("code").asText())) {
                throw new BusinessException("Cannot get payOS payment status");
            }
            return body.path("data").path("status").asText("PENDING");
        } catch (RestClientException ex) {
            log.warn("Cannot get payOS payment status for orderCode={}: {}", orderCode, ex.getMessage());
            throw new BusinessException("Cannot get payOS payment status");
        }
    }

    public boolean isValidWebhookSignature(Map<String, Object> data, String signature) {
        if (!StringUtils.hasText(checksumKey) || !StringUtils.hasText(signature)) {
            return false;
        }
        String dataToSign = buildSignatureData(data);
        String expectedSignature = hmacSha256(checksumKey, dataToSign);
        return MessageDigest.isEqual(
                signature.trim().toLowerCase().getBytes(StandardCharsets.UTF_8),
                expectedSignature.toLowerCase().getBytes(StandardCharsets.UTF_8)
        );
    }

    public Long extractOrderCode(Map<String, Object> data) {
        Object raw = data.get("orderCode");
        if (raw instanceof Number number) return number.longValue();
        if (raw instanceof String text && StringUtils.hasText(text)) return Long.parseLong(text);
        throw new BusinessException("payOS orderCode is required");
    }

    public Map<String, Object> toMap(Object value) {
        return objectMapper.convertValue(value, new TypeReference<>() {});
    }

    private PayOsPaymentLinkResponse parsePaymentLinkResponse(JsonNode body, String errorMessage) {
        if (body == null || !SUCCESS_CODE.equals(body.path("code").asText())) {
            String desc = body != null ? body.path("desc").asText(errorMessage) : errorMessage;
            throw new BusinessException(desc);
        }

        JsonNode data = body.path("data");
        return new PayOsPaymentLinkResponse(
                data.path("checkoutUrl").asText(null),
                data.path("orderCode").isMissingNode() ? null : data.path("orderCode").asLong(),
                data.path("paymentLinkId").asText(null),
                data.path("status").asText(null),
                data.path("qrCode").asText(null)
        );
    }

    private HttpHeaders authHeaders() {
        HttpHeaders headers = new HttpHeaders();
        headers.setContentType(MediaType.APPLICATION_JSON);
        headers.set("x-client-id", clientId);
        headers.set("x-api-key", apiKey);
        return headers;
    }

    private String buildCreatePaymentSignatureData(
            Long orderCode,
            int amount,
            String description,
            String returnUrl,
            String cancelUrl
    ) {
        return "amount=" + amount
                + "&cancelUrl=" + cancelUrl
                + "&description=" + description
                + "&orderCode=" + orderCode
                + "&returnUrl=" + returnUrl;
    }

    private String buildSignatureData(Map<String, Object> data) {
        TreeMap<String, Object> sorted = new TreeMap<>(data);
        StringBuilder result = new StringBuilder();
        sorted.forEach((key, value) -> {
            if (value == null || "undefined".equals(value)) return;
            if (!result.isEmpty()) result.append("&");
            result.append(key).append("=").append(normalizeSignatureValue(value));
        });
        return result.toString();
    }

    private String normalizeSignatureValue(Object value) {
        if (value == null) return "";
        if (value instanceof String text && ("null".equals(text) || "undefined".equals(text))) return "";
        if (value instanceof Iterable<?> || value instanceof Map<?, ?>) {
            try {
                return objectMapper.writeValueAsString(value);
            } catch (JsonProcessingException ex) {
                throw new BusinessException("Cannot verify payOS signature");
            }
        }
        return String.valueOf(value);
    }

    private String hmacSha256(String secret, String data) {
        try {
            Mac mac = Mac.getInstance("HmacSHA256");
            mac.init(new SecretKeySpec(secret.getBytes(StandardCharsets.UTF_8), "HmacSHA256"));
            byte[] bytes = mac.doFinal(data.getBytes(StandardCharsets.UTF_8));
            StringBuilder result = new StringBuilder(bytes.length * 2);
            for (byte b : bytes) {
                result.append(String.format("%02x", b));
            }
            return result.toString();
        } catch (Exception ex) {
            throw new BusinessException("Cannot create payOS signature");
        }
    }

    private int normalizeAmount(BigDecimal amount) {
        if (amount == null || amount.signum() <= 0) {
            throw new BusinessException("Payment amount must be greater than 0");
        }
        try {
            return amount.intValueExact();
        } catch (ArithmeticException ex) {
            throw new BusinessException("Payment amount must be a whole VND amount");
        }
    }

    private String normalizeDescription(String description) {
        String normalized = StringUtils.hasText(description) ? description.trim() : "CinemaHub";
        return normalized.length() <= 25 ? normalized : normalized.substring(0, 25);
    }

    private void assertConfigured() {
        if (!StringUtils.hasText(clientId) || !StringUtils.hasText(apiKey) || !StringUtils.hasText(checksumKey)) {
            throw new BusinessException("payOS is not configured");
        }
    }

    private String normalizeApiUrl() {
        return apiUrl.endsWith("/") ? apiUrl.substring(0, apiUrl.length() - 1) : apiUrl;
    }
}
