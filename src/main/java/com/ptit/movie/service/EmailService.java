package com.ptit.movie.service;

import jakarta.mail.internet.InternetAddress;
import jakarta.mail.internet.MimeMessage;
import lombok.RequiredArgsConstructor;
import lombok.extern.slf4j.Slf4j;
import org.springframework.beans.factory.annotation.Value;
import org.springframework.mail.SimpleMailMessage;
import org.springframework.mail.javamail.JavaMailSender;
import org.springframework.mail.javamail.MimeMessageHelper;
import org.springframework.scheduling.annotation.Async;
import org.springframework.stereotype.Service;
import org.springframework.util.StringUtils;

import java.nio.charset.StandardCharsets;

@Service
@Slf4j
@RequiredArgsConstructor
public class EmailService {
    private final JavaMailSender mailSender;

    @Value("${spring.mail.username:}")
    private String mailUsername;

    @Value("${spring.mail.password:}")
    private String mailPassword;

    @Value("${app.mail.from-address:}")
    private String mailFromAddress;

    @Value("${app.mail.from-name:Cinema Hub}")
    private String mailFromName;

    @Async
    public void sendEmail(String toEmail, String subject, String body) {
        if (!StringUtils.hasText(mailUsername) || !StringUtils.hasText(mailPassword)) {
            log.warn("Skip sending email to {} because MAIL_USER_NAME or MAIL_APP_PASSWORD is not configured", toEmail);
            return;
        }
        try {
            SimpleMailMessage message = new SimpleMailMessage();
            message.setFrom(resolveFromAddress());
            message.setTo(toEmail);
            message.setSubject(subject);
            message.setText(body);
            mailSender.send(message);
            log.info("Email sent to {} with subject '{}'", toEmail, subject);
        } catch (Exception ex) {
            log.error("Failed to send email to {} with subject '{}': {}", toEmail, subject, ex.getMessage());
        }
    }

    @Async
    public void sendHtmlEmail(String toEmail, String subject, String htmlBody, String plainTextFallback) {
        if (!StringUtils.hasText(mailUsername) || !StringUtils.hasText(mailPassword)) {
            log.warn("Skip sending HTML email to {} because MAIL_USER_NAME or MAIL_APP_PASSWORD is not configured", toEmail);
            return;
        }
        try {
            MimeMessage mimeMessage = mailSender.createMimeMessage();
            MimeMessageHelper helper = new MimeMessageHelper(mimeMessage, true, StandardCharsets.UTF_8.name());
            String fromAddress = resolveFromAddress();
            String brand = StringUtils.hasText(mailFromName) ? mailFromName : "Cinema Hub";
            helper.setFrom(new InternetAddress(fromAddress, brand, StandardCharsets.UTF_8.name()));
            helper.setTo(toEmail);
            helper.setSubject(subject);
            String plain = StringUtils.hasText(plainTextFallback) ? plainTextFallback : subject;
            helper.setText(plain, htmlBody);
            mailSender.send(mimeMessage);
            log.info("Branded HTML email sent to {} with subject '{}'", toEmail, subject);
        } catch (Exception ex) {
            log.error("Failed to send HTML email to {} with subject '{}': {}", toEmail, subject, ex.getMessage());
        }
    }

    public void sendBookingCreatedEmail(com.ptit.movie.entity.Booking booking) {
        if (booking == null || booking.getUser() == null || !StringUtils.hasText(booking.getUser().getEmail())) {
            return;
        }
        String subject = "Booking created - " + booking.getBookingCode();
        String body = "Xin chao " + booking.getUser().getFullName() + ",\n\n"
                + "Don dat ve " + booking.getBookingCode() + " da duoc tao.\n"
                + "Vui long hoan tat thanh toan truoc " + booking.getExpiresAt() + ".\n"
                + "So tien: " + booking.getFinalAmount() + " VND.\n\n"
                + "Cam on ban da su dung Cinema Hub.";
        sendEmail(booking.getUser().getEmail(), subject, body);
    }

    private String resolveFromAddress() {
        return StringUtils.hasText(mailFromAddress) ? mailFromAddress.trim() : mailUsername.trim();
    }
}
