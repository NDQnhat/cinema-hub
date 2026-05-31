package com.ptit.movie.service.impl;

import com.ptit.movie.entity.Booking;
import com.ptit.movie.service.EmailService;
import lombok.RequiredArgsConstructor;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.stereotype.Service;

@Service
@RequiredArgsConstructor
public class EmailServiceImpl implements EmailService {

    private static final Logger logger = LoggerFactory.getLogger(EmailServiceImpl.class);

    @Override
    public void sendBookingCreatedEmail(Booking booking) {
        if (booking == null || booking.getUser() == null) {
            return;
        }

        logger.info("Send booking email to {} for booking {}", booking.getUser().getEmail(), booking.getBookingCode());
    }
}

