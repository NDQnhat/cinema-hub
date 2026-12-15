package com.ptit.movie.service;

import com.ptit.movie.dto.response.PaymentResponse;
import com.ptit.movie.dto.response.RefundRequestResponse;
import com.ptit.movie.entity.enums.RefundRequestStatus;

import java.util.List;

public interface RefundService {
    RefundRequestResponse submitRefundRequest(Long bookingId, Long userId, String reason);

    RefundRequestResponse getLatestRefundRequestForBooking(Long bookingId, Long userId, boolean isAdmin);

    List<RefundRequestResponse> getMyRefundRequests(Long userId);

    List<RefundRequestResponse> getAllRefundRequests(RefundRequestStatus status);

    RefundRequestResponse approveRefundRequest(Long requestId, Long adminId, String adminNote);

    RefundRequestResponse rejectRefundRequest(Long requestId, Long adminId, String adminNote);

    PaymentResponse refundDirectPaymentByAdmin(Long paymentId, Long adminId, String reason);
}
