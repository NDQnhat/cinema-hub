package com.ptit.movie.service.impl;

import com.ptit.movie.dto.response.TicketResponse;
import com.ptit.movie.entity.Booking;
import com.ptit.movie.entity.Ticket;
import com.ptit.movie.entity.TicketScan;
import com.ptit.movie.entity.User;
import com.ptit.movie.entity.enums.BookingStatus;
import com.ptit.movie.entity.enums.ScanAction;
import com.ptit.movie.entity.enums.TicketStatus;
import com.ptit.movie.exception.BusinessException;
import com.ptit.movie.exception.ResourceNotFoundException;
import com.ptit.movie.repository.TicketRepository;
import com.ptit.movie.repository.TicketScanRepository;
import com.ptit.movie.repository.UserRepository;
import com.ptit.movie.service.StaffService;
import com.google.zxing.BinaryBitmap;
import com.google.zxing.MultiFormatReader;
import com.google.zxing.NotFoundException;
import com.google.zxing.client.j2se.BufferedImageLuminanceSource;
import com.google.zxing.common.HybridBinarizer;
import java.awt.image.BufferedImage;
import java.io.IOException;
import java.time.LocalDateTime;
import java.util.Optional;
import javax.imageio.ImageIO;
import lombok.RequiredArgsConstructor;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;
import org.springframework.web.multipart.MultipartFile;
import org.springframework.web.util.UriComponentsBuilder;

@Service
@RequiredArgsConstructor
public class StaffServiceImpl implements StaffService {

    private final TicketRepository ticketRepository;
    private final TicketScanRepository ticketScanRepository;
    private final UserRepository userRepository;

    @Override
    @Transactional
    public TicketResponse checkInTicket(String qrCode, Long staffId) {
        Ticket ticket = findTicketFromScanValue(qrCode)
                .orElseThrow(() -> new ResourceNotFoundException("Ticket not found"));
        User staff = userRepository.findById(staffId)
                .orElseThrow(() -> new ResourceNotFoundException("Staff not found: " + staffId));

        if (Boolean.TRUE.equals(ticket.getCheckedIn())) {
            throw new BusinessException("Ticket was already checked in at " + ticket.getCheckedInAt());
        }
        if (ticket.getStatus() != TicketStatus.VALID) {
            throw new BusinessException("Ticket cannot be checked in with status: " + ticket.getStatus());
        }
        Booking booking = ticket.getBookingDetail() != null ? ticket.getBookingDetail().getBooking() : null;
        if (booking == null) {
            throw new BusinessException("Ticket is not linked to a booking");
        }
        if (booking.getStatus() != BookingStatus.PAID && booking.getStatus() != BookingStatus.CHECKED_IN) {
            throw new BusinessException("Only paid bookings can be checked in");
        }

        ticket.setCheckedIn(true);
        ticket.setCheckedInAt(LocalDateTime.now());
        ticket.setStatus(TicketStatus.USED);
        booking.setStatus(BookingStatus.CHECKED_IN);

        ticketRepository.save(ticket);
        ticketScanRepository.save(TicketScan.builder()
                .ticket(ticket)
                .staff(staff)
                .action(ScanAction.SCAN)
                .createdAt(LocalDateTime.now())
                .build());
        return mapToResponse(ticket);
    }

    @Override
    @Transactional
    public TicketResponse checkInTicketImage(MultipartFile qrImage, Long staffId) {
        if (qrImage == null || qrImage.isEmpty()) {
            throw new BusinessException("QR image is required");
        }
        String qrCode = decodeQrImage(qrImage);
        return checkInTicket(qrCode, staffId);
    }

    private String decodeQrImage(MultipartFile qrImage) {
        try {
            BufferedImage image = ImageIO.read(qrImage.getInputStream());
            if (image == null) {
                throw new BusinessException("Uploaded file is not a valid image");
            }
            BinaryBitmap bitmap = new BinaryBitmap(new HybridBinarizer(new BufferedImageLuminanceSource(image)));
            return new MultiFormatReader().decode(bitmap).getText();
        } catch (NotFoundException ex) {
            throw new BusinessException("No QR code found in uploaded image");
        } catch (IOException ex) {
            throw new BusinessException("Cannot read uploaded QR image");
        }
    }

    private Optional<Ticket> findTicketFromScanValue(String rawValue) {
        if (rawValue == null || rawValue.isBlank()) {
            return Optional.empty();
        }
        String value = rawValue.trim();
        Optional<Ticket> directMatch = ticketRepository.findByTicketCode(value)
                .or(() -> ticketRepository.findByQrToken(value))
                .or(() -> ticketRepository.findByQrUrl(value));
        if (directMatch.isPresent()) {
            return directMatch;
        }

        try {
            var params = UriComponentsBuilder.fromUriString(value).build().getQueryParams();
            String ticketCode = params.getFirst("ticketCode");
            String qrToken = params.getFirst("qrToken");
            return Optional.ofNullable(ticketCode)
                    .filter(code -> !code.isBlank())
                    .flatMap(ticketRepository::findByTicketCode)
                    .or(() -> Optional.ofNullable(qrToken)
                            .filter(token -> !token.isBlank())
                            .flatMap(ticketRepository::findByQrToken));
        } catch (IllegalArgumentException ex) {
            return Optional.empty();
        }
    }

    private TicketResponse mapToResponse(Ticket ticket) {
        return new TicketResponse(
                ticket.getId(),
                ticket.getBookingDetail() != null ? ticket.getBookingDetail().getId() : null,
                ticket.getTicketCode(),
                ticket.getQrToken(),
                ticket.getQrUrl(),
                ticket.getStatus(),
                ticket.getCheckedIn(),
                ticket.getCheckedInAt(),
                ticket.getCreatedAt()
        );
    }
}
