package com.ptit.movie.service.impl;

import com.ptit.movie.dto.response.SePayTransaction;
import com.ptit.movie.dto.response.SePayTransactionListResponse;
import com.ptit.movie.exception.BusinessException;
import java.math.BigDecimal;
import java.util.List;
import java.util.Optional;
import java.util.Set;
import java.util.regex.Pattern;
import lombok.RequiredArgsConstructor;
import lombok.extern.slf4j.Slf4j;
import org.springframework.beans.factory.annotation.Value;
import org.springframework.http.HttpEntity;
import org.springframework.http.HttpHeaders;
import org.springframework.http.HttpMethod;
import org.springframework.http.ResponseEntity;
import org.springframework.stereotype.Service;
import org.springframework.util.StringUtils;
import org.springframework.web.util.UriComponentsBuilder;
import org.springframework.web.client.RestClientException;
import org.springframework.web.client.RestTemplate;

@Service
@RequiredArgsConstructor
@Slf4j
public class SePayClient {
    private static final Pattern ALPHANUMERIC_ONLY = Pattern.compile("^[A-Za-z0-9]+$");

    private static final Set<String> SUCCESSFUL_STATUSES = Set.of(
            "success",
            "successful",
            "completed",
            "complete",
            "paid",
            "settled"
    );

    @Value("${app.sepay.api-key:}")
    private String apiKey;

    @Value("${app.sepay.bank-code:970422}")
    private String bankCode;

    @Value("${app.sepay.account-no:}")
    private String accountNo;

    @Value("${app.sepay.account-name:}")
    private String accountName;

    @Value("${app.sepay.api-url:https://sandbox.sepay.vn/userapi/transactions/list}")
    private String apiUrl;

    private final RestTemplate restTemplate = createRestTemplate();

    private static RestTemplate createRestTemplate() {
        org.springframework.http.client.SimpleClientHttpRequestFactory factory = new org.springframework.http.client.SimpleClientHttpRequestFactory();
        factory.setConnectTimeout(java.time.Duration.ofSeconds(5));
        factory.setReadTimeout(java.time.Duration.ofSeconds(15));
        return new RestTemplate(factory);
    }

    public String buildTransferContent(String orderCode) {
        return "MOV" + orderCode;
    }

    public String generateQrUrl(String orderCode, BigDecimal amount) {
        String normalizedBankCode = normalizeConfigValue(bankCode);
        String normalizedAccountNo = normalizeConfigValue(accountNo);
        String transferContent = buildTransferContent(orderCode);

        if (!StringUtils.hasText(normalizedBankCode) || !StringUtils.hasText(normalizedAccountNo)) {
            return UriComponentsBuilder
                    .fromUriString("https://api.qrserver.com/v1/create-qr-code/")
                    .queryParam("size", "300x300")
                    .queryParam("data", transferContent + " " + amount.toPlainString() + "VND")
                    .build()
                    .encode()
                    .toUriString();
        }

        if (!ALPHANUMERIC_ONLY.matcher(normalizedAccountNo).matches()) {
            throw new BusinessException("SePay account number is invalid");
        }

        return UriComponentsBuilder
                .fromUriString("https://qr.sepay.vn/img")
                .queryParam("bank", normalizedBankCode)
                .queryParam("acc", normalizedAccountNo)
                .queryParam("template", "qr_only")
                .queryParam("amount", amount.toPlainString())
                .queryParam("des", transferContent)
                .build()
                .encode()
                .toUriString();
    }

    private String normalizeConfigValue(String value) {
        if (value == null) {
            return "";
        }

        String normalized = value.trim();
        if (normalized.length() >= 2
                && ((normalized.startsWith("\"") && normalized.endsWith("\""))
                || (normalized.startsWith("'") && normalized.endsWith("'")))) {
            normalized = normalized.substring(1, normalized.length() - 1).trim();
        }
        return normalized;
    }

    public List<SePayTransaction> fetchRecentTransactions() {
        if (!StringUtils.hasText(apiUrl) || !StringUtils.hasText(apiKey)) {
            log.warn("SePay transaction fetch skipped because apiUrl/apiKey is not configured");
            return List.of();
        }

        HttpHeaders headers = new HttpHeaders();
        headers.setBearerAuth(apiKey);
        HttpEntity<Void> entity = new HttpEntity<>(headers);

        try {
            ResponseEntity<SePayTransactionListResponse> response = restTemplate.exchange(
                    apiUrl,
                    HttpMethod.GET,
                    entity,
                    SePayTransactionListResponse.class
            );
            SePayTransactionListResponse body = response.getBody();
            if (body == null || body.transactions() == null) {
                log.warn("SePay transaction response has no transactions. status={}, messages={}",
                        body != null ? body.status() : null,
                        body != null ? body.messages() : null);
                return List.of();
            }
            log.debug("Fetched {} SePay transactions", body.transactions().size());
            return body.transactions();
        } catch (RestClientException ex) {
            log.warn("Cannot fetch SePay transactions: {}", ex.getMessage());
            return List.of();
        }
    }

    public Optional<SePayTransaction> findMatchingTransaction(String orderCode, BigDecimal requiredAmount) {
        Pattern memoToken = Pattern.compile(Pattern.quote(buildTransferContent(orderCode)), Pattern.CASE_INSENSITIVE);
        List<SePayTransaction> transactions = fetchRecentTransactions();
        Optional<SePayTransaction> matchedTransaction = transactions.stream()
                .filter(transaction -> hasMatchingContent(transaction, memoToken))
                .filter(this::hasSuccessfulStatusIfProvided)
                .filter(transaction -> hasEnoughAmount(transaction, requiredAmount))
                .findFirst();

        if (matchedTransaction.isEmpty()) {
            long contentMatches = transactions.stream()
                    .filter(transaction -> hasMatchingContent(transaction, memoToken))
                    .count();
            long amountMatches = transactions.stream()
                    .filter(transaction -> hasMatchingContent(transaction, memoToken))
                    .filter(transaction -> hasEnoughAmount(transaction, requiredAmount))
                    .count();
            log.debug(
                    "No matching SePay transaction for orderCode={}, requiredAmount={}, fetched={}, contentMatches={}, amountMatches={}",
                    orderCode,
                    requiredAmount,
                    transactions.size(),
                    contentMatches,
                    amountMatches
            );
        }

        return matchedTransaction;
    }

    private boolean hasMatchingContent(SePayTransaction transaction, Pattern memoToken) {
        return transaction.transaction_content() != null
                && memoToken.matcher(transaction.transaction_content()).find();
    }

    private boolean hasEnoughAmount(SePayTransaction transaction, BigDecimal requiredAmount) {
        return transaction.amount() != null && transaction.amount().compareTo(requiredAmount) >= 0;
    }

    private boolean hasSuccessfulStatusIfProvided(SePayTransaction transaction) {
        if (!StringUtils.hasText(transaction.status())) {
            return true;
        }
        return SUCCESSFUL_STATUSES.contains(transaction.status().trim().toLowerCase());
    }
}
