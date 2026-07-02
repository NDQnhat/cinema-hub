package com.ptit.movie.dto.response;

public record PayOsPaymentLinkResponse(
        String checkoutUrl,
        Long orderCode,
        String paymentLinkId,
        String status,
        String qrCode
) {
}
