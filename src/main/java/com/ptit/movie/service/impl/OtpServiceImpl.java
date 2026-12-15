package com.ptit.movie.service.impl;

import com.ptit.movie.entity.EmailOtp;
import com.ptit.movie.entity.enums.OtpPurpose;
import com.ptit.movie.exception.BusinessException;
import com.ptit.movie.exception.TooManyRequestsException;
import com.ptit.movie.repository.EmailOtpRepository;
import com.ptit.movie.service.EmailService;
import com.ptit.movie.service.EmailTemplateService;
import com.ptit.movie.service.OtpService;
import lombok.RequiredArgsConstructor;
import lombok.extern.slf4j.Slf4j;
import net.javacrumbs.shedlock.spring.annotation.SchedulerLock;
import org.springframework.dao.DataIntegrityViolationException;
import org.springframework.scheduling.annotation.Scheduled;
import org.springframework.security.crypto.password.PasswordEncoder;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;
import org.springframework.transaction.support.TransactionSynchronization;
import org.springframework.transaction.support.TransactionSynchronizationManager;

import java.security.SecureRandom;
import java.time.Duration;
import java.time.LocalDateTime;
import java.util.UUID;

@Service
@RequiredArgsConstructor
@Slf4j
public class OtpServiceImpl implements OtpService {

    public static final int OTP_EXPIRY_MINUTES = 5;
    public static final int MAX_FAILED_ATTEMPTS = 5;
    public static final int BLOCK_DURATION_MINUTES = 15;
    public static final int RESEND_COOLDOWN_SECONDS = 60;
    public static final int MAX_SENDS_PER_HOUR = 5;
    public static final int RESET_TOKEN_EXPIRY_MINUTES = 10;

    private static final SecureRandom SECURE_RANDOM = new SecureRandom();

    private final EmailOtpRepository emailOtpRepository;
    private final PasswordEncoder passwordEncoder;
    private final EmailService emailService;
    private final EmailTemplateService emailTemplateService;

    @Override
    @Transactional(noRollbackFor = {BusinessException.class, TooManyRequestsException.class})
    public void sendOtp(String email, OtpPurpose purpose, String recipientName) {
        String normalizedEmail = normalizeEmail(email);
        LocalDateTime now = LocalDateTime.now();

        EmailOtp record = loadOrCreateLocked(normalizedEmail, purpose);

        if (record.getBlockedUntil() != null && record.getBlockedUntil().isAfter(now)) {
            long waitMinutes = Math.max(1, Duration.between(now, record.getBlockedUntil()).toMinutes() + 1);
            throw new TooManyRequestsException(
                    "Email tạm thời bị khóa xác thực OTP do nhập sai quá nhiều lần. Vui lòng thử lại sau "
                            + waitMinutes + " phút.");
        }

        if (record.getLastSentAt() != null
                && record.getLastSentAt().plusSeconds(RESEND_COOLDOWN_SECONDS).isAfter(now)) {
            long waitSec = Math.max(1, Duration.between(now, record.getLastSentAt().plusSeconds(RESEND_COOLDOWN_SECONDS)).getSeconds());
            throw new TooManyRequestsException("Vui lòng đợi " + waitSec + " giây trước khi gửi lại mã OTP.");
        }

        if (record.getWindowStartAt() == null || record.getWindowStartAt().plusHours(1).isBefore(now)) {
            record.setWindowStartAt(now);
            record.setSendCountWindow(0);
        }
        int sentInWindow = record.getSendCountWindow() == null ? 0 : record.getSendCountWindow();
        if (sentInWindow >= MAX_SENDS_PER_HOUR) {
            throw new TooManyRequestsException("Bạn đã yêu cầu gửi OTP quá " + MAX_SENDS_PER_HOUR + " lần trong 1 giờ. Vui lòng thử lại sau.");
        }

        String rawOtp = generateSixDigitOtp();
        record.setOtpHash(passwordEncoder.encode(rawOtp));
        record.setExpiresAt(now.plusMinutes(OTP_EXPIRY_MINUTES));
        record.setFailedAttempts(0);
        record.setBlockedUntil(null);
        record.setUsedAt(null);
        record.setResetTokenHash(null);
        record.setResetTokenExpiresAt(null);
        record.setLastSentAt(now);
        record.setSendCountWindow(sentInWindow + 1);
        emailOtpRepository.save(record);

        String subject = purpose == OtpPurpose.REGISTER
                ? "[Cinema Hub] Mã xác thực đăng ký tài khoản"
                : "[Cinema Hub] Mã OTP đặt lại mật khẩu";
        String htmlBody = purpose == OtpPurpose.REGISTER
                ? emailTemplateService.renderRegistrationOtp(recipientName, rawOtp, OTP_EXPIRY_MINUTES)
                : emailTemplateService.renderPasswordResetOtp(recipientName, rawOtp, OTP_EXPIRY_MINUTES);
        String plainFallback = "Mã OTP Cinema Hub của bạn là: " + rawOtp
                + " (hiệu lực " + OTP_EXPIRY_MINUTES + " phút). Không chia sẻ mã này cho bất kỳ ai.";

        dispatchEmailAfterCommit(normalizedEmail, subject, htmlBody, plainFallback);
        log.info("OTP generated for purpose={} email={}", purpose, maskEmail(normalizedEmail));
    }

    @Override
    @Transactional(noRollbackFor = {BusinessException.class, TooManyRequestsException.class})
    public void verifyOtp(String email, OtpPurpose purpose, String otp) {
        String normalizedEmail = normalizeEmail(email);
        EmailOtp record = validateOtpAttempt(normalizedEmail, purpose, otp);
        record.setUsedAt(LocalDateTime.now());
        record.setOtpHash(null);
        record.setFailedAttempts(0);
        emailOtpRepository.save(record);
    }

    @Override
    @Transactional(noRollbackFor = {BusinessException.class, TooManyRequestsException.class})
    public String verifyResetOtpAndIssueToken(String email, String otp) {
        String normalizedEmail = normalizeEmail(email);
        EmailOtp record = validateOtpAttempt(normalizedEmail, OtpPurpose.RESET_PASSWORD, otp);
        LocalDateTime now = LocalDateTime.now();

        String rawResetToken = UUID.randomUUID().toString();
        record.setUsedAt(now);
        record.setOtpHash(null);
        record.setFailedAttempts(0);
        record.setResetTokenHash(passwordEncoder.encode(rawResetToken));
        record.setResetTokenExpiresAt(now.plusMinutes(RESET_TOKEN_EXPIRY_MINUTES));
        emailOtpRepository.save(record);

        return rawResetToken;
    }

    @Override
    @Transactional
    public void consumeResetToken(String email, String resetToken) {
        String normalizedEmail = normalizeEmail(email);
        if (resetToken == null || resetToken.isBlank()) {
            throw new BusinessException("Reset token là bắt buộc");
        }
        EmailOtp record = emailOtpRepository.findWithLockByEmailAndPurpose(normalizedEmail, OtpPurpose.RESET_PASSWORD)
                .orElseThrow(() -> new BusinessException("Phiên đặt lại mật khẩu không hợp lệ hoặc đã hết hạn"));

        LocalDateTime now = LocalDateTime.now();
        if (record.getResetTokenHash() == null
                || record.getResetTokenExpiresAt() == null
                || !record.getResetTokenExpiresAt().isAfter(now)
                || !passwordEncoder.matches(resetToken.trim(), record.getResetTokenHash())) {
            throw new BusinessException("Phiên đặt lại mật khẩu không hợp lệ hoặc đã hết hạn");
        }

        record.setResetTokenHash(null);
        record.setResetTokenExpiresAt(null);
        emailOtpRepository.save(record);
    }

    @Scheduled(cron = "0 30 3 * * *")
    @SchedulerLock(name = "purgeExpiredEmailOtps", lockAtMostFor = "10m", lockAtLeastFor = "1m")
    @Transactional
    public void purgeStaleOtps() {
        emailOtpRepository.purgeStale(LocalDateTime.now().minusDays(1));
    }

    private EmailOtp validateOtpAttempt(String normalizedEmail, OtpPurpose purpose, String otp) {
        if (otp == null || otp.isBlank()) {
            throw new BusinessException("Vui lòng nhập mã OTP");
        }

        EmailOtp record = emailOtpRepository.findWithLockByEmailAndPurpose(normalizedEmail, purpose)
                .orElseThrow(() -> new BusinessException("Mã OTP không tồn tại hoặc đã hết hạn"));

        LocalDateTime now = LocalDateTime.now();
        if (record.getBlockedUntil() != null && record.getBlockedUntil().isAfter(now)) {
            long waitMinutes = Math.max(1, Duration.between(now, record.getBlockedUntil()).toMinutes() + 1);
            throw new TooManyRequestsException(
                    "Bạn đã nhập sai OTP quá " + MAX_FAILED_ATTEMPTS + " lần. Tài khoản bị khóa xác thực OTP trong "
                            + waitMinutes + " phút.");
        }

        if (record.getOtpHash() == null
                || record.getUsedAt() != null
                || record.getExpiresAt() == null
                || !record.getExpiresAt().isAfter(now)) {
            throw new BusinessException("Mã OTP đã hết hạn hoặc không còn hiệu lực. Vui lòng yêu cầu mã mới.");
        }

        if (!passwordEncoder.matches(otp.trim(), record.getOtpHash())) {
            int nextAttempts = (record.getFailedAttempts() == null ? 0 : record.getFailedAttempts()) + 1;
            record.setFailedAttempts(nextAttempts);
            if (nextAttempts >= MAX_FAILED_ATTEMPTS) {
                record.setBlockedUntil(now.plusMinutes(BLOCK_DURATION_MINUTES));
                record.setOtpHash(null);
                emailOtpRepository.save(record);
                throw new TooManyRequestsException(
                        "Bạn đã nhập sai OTP quá " + MAX_FAILED_ATTEMPTS + " lần. Email bị khóa xác thực OTP trong "
                                + BLOCK_DURATION_MINUTES + " phút.");
            }
            emailOtpRepository.save(record);
            int remaining = MAX_FAILED_ATTEMPTS - nextAttempts;
            throw new BusinessException("Mã OTP không chính xác. Bạn còn " + remaining + " lần thử.");
        }

        return record;
    }

    private EmailOtp loadOrCreateLocked(String normalizedEmail, OtpPurpose purpose) {
        return emailOtpRepository.findWithLockByEmailAndPurpose(normalizedEmail, purpose)
                .orElseGet(() -> {
                    EmailOtp created = EmailOtp.builder()
                            .email(normalizedEmail)
                            .purpose(purpose)
                            .failedAttempts(0)
                            .sendCountWindow(0)
                            .build();
                    try {
                        return emailOtpRepository.saveAndFlush(created);
                    } catch (DataIntegrityViolationException ex) {
                        return emailOtpRepository.findWithLockByEmailAndPurpose(normalizedEmail, purpose)
                                .orElseThrow(() -> ex);
                    }
                });
    }

    private void dispatchEmailAfterCommit(String toEmail, String subject, String htmlBody, String plainFallback) {
        Runnable task = () -> emailService.sendHtmlEmail(toEmail, subject, htmlBody, plainFallback);
        if (TransactionSynchronizationManager.isSynchronizationActive()) {
            TransactionSynchronizationManager.registerSynchronization(new TransactionSynchronization() {
                @Override
                public void afterCommit() {
                    task.run();
                }
            });
        } else {
            task.run();
        }
    }

    private String generateSixDigitOtp() {
        int code = SECURE_RANDOM.nextInt(1_000_000);
        return String.format("%06d", code);
    }

    private String normalizeEmail(String email) {
        if (email == null || email.isBlank()) {
            throw new BusinessException("Email là bắt buộc");
        }
        return email.trim().toLowerCase();
    }

    private String maskEmail(String email) {
        int atIdx = email.indexOf('@');
        if (atIdx <= 1) {
            return "***";
        }
        return email.charAt(0) + "***" + email.substring(atIdx);
    }
}
