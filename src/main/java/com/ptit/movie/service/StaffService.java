package com.ptit.movie.service;

import com.ptit.movie.dto.response.TicketResponse;
import org.springframework.web.multipart.MultipartFile;

public interface StaffService {
    TicketResponse checkInTicket(String qrCode, Long staffId);

    TicketResponse checkInTicketImage(MultipartFile qrImage, Long staffId);
}
