package com.ptit.movie.service;

import com.ptit.movie.entity.Booking;

public interface EmailService {
    void sendBookingCreatedEmail(Booking booking);
}

