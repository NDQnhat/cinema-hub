package com.ptit.movie.service;

import com.ptit.movie.entity.enums.OtpPurpose;

public interface OtpService {
    void sendOtp(String email, OtpPurpose purpose, String recipientName);
    void verifyOtp(String email, OtpPurpose purpose, String otp);
    String verifyResetOtpAndIssueToken(String email, String otp);
    void consumeResetToken(String email, String resetToken);
}
