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
import org.springframework.beans.factory.annotation.Value;
import org.springframework.http.HttpEntity;
import org.springframework.http.HttpHeaders;
import org.springframework.http.HttpMethod;
import org.springframework.http.ResponseEntity;
import org.springframework.stereotype.Service;
import org.springframework.util.StringUtils;
import org.springframework.web.client.RestClientException;
import org.springframework.web.client.RestTemplate;

@Service
@RequiredArgsConstructor
public class SePayClient {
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

    private final RestTemplate restTemplate = new RestTemplate();

    public String generateQrUrl(String orderCode, BigDecimal amount) {
        if (!StringUtils.hasText(bankCode) || !StringUtils.hasText(accountNo)) {
            throw new BusinessException("SePay bank account configuration is missing");
        }
        return "https://qr.sepay.vn/img?bank=" + bankCode
                + "&acc=" + accountNo
                + "&template=qr_only"
                + "&amount=" + amount.toPlainString()
                + "&mem=MOV_" + orderCode;
    }

    public List<SePayTransaction> fetchRecentTransactions() {
        if (!StringUtils.hasText(apiUrl)) {
            throw new BusinessException("SePay API URL is missing");
        }
        if (!StringUtils.hasText(apiKey)) {
            throw new BusinessException("SePay API key is missing");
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
                return List.of();
            }
            return body.transactions();
        } catch (RestClientException ex) {
            throw new BusinessException("Cannot fetch SePay transactions");
        }
    }

    public Optional<SePayTransaction> findMatchingTransaction(String orderCode, BigDecimal requiredAmount) {
        Pattern memoToken = Pattern.compile("(?<![A-Za-z0-9])" + Pattern.quote("MOV_" + orderCode) + "(?![A-Za-z0-9])");
        return fetchRecentTransactions().stream()
                .filter(transaction -> transaction.transaction_content() != null)
                .filter(transaction -> memoToken.matcher(transaction.transaction_content()).find())
                .filter(this::hasSuccessfulStatusIfProvided)
                .filter(transaction -> transaction.amount() != null)
                .filter(transaction -> transaction.amount().compareTo(requiredAmount) >= 0)
                .findFirst();
    }

    private boolean hasSuccessfulStatusIfProvided(SePayTransaction transaction) {
        if (!StringUtils.hasText(transaction.status())) {
            return true;
        }
        return SUCCESSFUL_STATUSES.contains(transaction.status().trim().toLowerCase());
    }
}
