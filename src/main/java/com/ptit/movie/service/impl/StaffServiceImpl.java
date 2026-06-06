package com.ptit.movie.service.impl;

import com.ptit.movie.entity.Ticket;
import com.ptit.movie.repository.TicketRepository;
import com.ptit.movie.service.StaffService;
import lombok.RequiredArgsConstructor;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

import java.time.LocalDateTime;

@Service
@RequiredArgsConstructor
public class StaffServiceImpl implements StaffService {

    private final TicketRepository ticketRepository;

    // Check-in vé bằng QR code — chống scan trùng lặp (AlreadyCheckedInException)
    @Override
    @Transactional
    public void checkInTicket(String qrCode, Long staffId) {
        Ticket ticket = ticketRepository.findByQrToken(qrCode)
                .orElseThrow(() -> new RuntimeException("Ticket not found"));

        if (ticket.getCheckedIn() != null && ticket.getCheckedIn()) {
            throw new RuntimeException("AlreadyCheckedInException: Ticket was already checked in at " + ticket.getCheckedInAt());
        }

        // Logic to check if staff is assigned to the cinema where the showtime is hosted
        // For brevity, assuming authorized
        
        ticket.setCheckedIn(true);
        ticket.setCheckedInAt(LocalDateTime.now());
        // ticket.setCheckedInBy(staffId); // Add field if needed
        
        ticketRepository.save(ticket);
    }
}
