package com.ptit.movie.service.impl;

import com.ptit.movie.entity.Ticket;
import com.ptit.movie.entity.TicketScan;
import com.ptit.movie.entity.User;
import com.ptit.movie.entity.enums.ScanAction;
import com.ptit.movie.entity.enums.TicketStatus;
import com.ptit.movie.exception.BusinessException;
import com.ptit.movie.exception.ResourceNotFoundException;
import com.ptit.movie.repository.TicketScanRepository;
import com.ptit.movie.repository.TicketRepository;
import com.ptit.movie.repository.UserRepository;
import com.ptit.movie.service.StaffService;
import lombok.RequiredArgsConstructor;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

import java.time.LocalDateTime;

@Service
@RequiredArgsConstructor
public class StaffServiceImpl implements StaffService {

    private final TicketRepository ticketRepository;
    private final TicketScanRepository ticketScanRepository;
    private final UserRepository userRepository;

    // Check-in vé bằng QR code — chống scan trùng lặp (AlreadyCheckedInException)
    @Override
    @Transactional
    public void checkInTicket(String qrCode, Long staffId) {
        Ticket ticket = ticketRepository.findByQrToken(qrCode)
                .orElseThrow(() -> new ResourceNotFoundException("Ticket not found"));
        User staff = userRepository.findById(staffId)
                .orElseThrow(() -> new ResourceNotFoundException("Staff not found: " + staffId));

        if (ticket.getCheckedIn() != null && ticket.getCheckedIn()) {
            throw new BusinessException("Ticket was already checked in at " + ticket.getCheckedInAt());
        }
        if (ticket.getStatus() != TicketStatus.VALID) {
            throw new BusinessException("Ticket cannot be checked in with status: " + ticket.getStatus());
        }
        
        ticket.setCheckedIn(true);
        ticket.setCheckedInAt(LocalDateTime.now());
        ticket.setStatus(TicketStatus.USED);
        
        ticketRepository.save(ticket);
        ticketScanRepository.save(TicketScan.builder()
                .ticket(ticket)
                .staff(staff)
                .action(ScanAction.SCAN)
                .createdAt(LocalDateTime.now())
                .build());
    }
}
