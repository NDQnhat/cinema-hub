package com.ptit.movie.service.impl;

import com.google.zxing.BinaryBitmap;
import com.google.zxing.MultiFormatReader;
import com.google.zxing.NotFoundException;
import com.google.zxing.client.j2se.BufferedImageLuminanceSource;
import com.google.zxing.common.HybridBinarizer;
import com.ptit.movie.dto.response.TicketResponse;
import com.ptit.movie.entity.Booking;
import com.ptit.movie.entity.Showtime;
import com.ptit.movie.entity.Ticket;
import com.ptit.movie.entity.TicketScan;
import com.ptit.movie.entity.User;
import com.ptit.movie.entity.enums.BookingStatus;
import com.ptit.movie.entity.enums.ScanAction;
import com.ptit.movie.entity.enums.ShowtimeStatus;
import com.ptit.movie.entity.enums.TicketStatus;
import com.ptit.movie.exception.BusinessException;
import com.ptit.movie.exception.ResourceNotFoundException;
import com.ptit.movie.repository.BookingRepository;
import com.ptit.movie.repository.TicketRepository;
import com.ptit.movie.repository.TicketScanRepository;
import com.ptit.movie.repository.UserRepository;
import com.ptit.movie.service.StaffService;
import lombok.RequiredArgsConstructor;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;
import org.springframework.web.multipart.MultipartFile;
import org.springframework.web.util.UriComponentsBuilder;

import javax.imageio.ImageIO;
import javax.imageio.ImageReader;
import javax.imageio.stream.ImageInputStream;
import java.awt.image.BufferedImage;
import java.io.ByteArrayInputStream;
import java.io.IOException;
import java.time.LocalDateTime;
import java.util.Iterator;
import java.util.Optional;

@Service
@RequiredArgsConstructor
public class StaffServiceImpl implements StaffService {

    private static final long MAX_QR_IMAGE_BYTES = 5L * 1024 * 1024;
    private static final int MAX_QR_IMAGE_DIMENSION = 4096;

    private final TicketRepository ticketRepository;
    private final TicketScanRepository ticketScanRepository;
    private final UserRepository userRepository;
    private final BookingRepository bookingRepository;

    @Override
    @Transactional
    public TicketResponse checkInTicket(String qrCode, Long staffId) {
        Ticket foundTicket = findTicketFromScanValue(qrCode)
                .orElseThrow(() -> new ResourceNotFoundException("Ticket not found"));
        Ticket ticket = ticketRepository.findWithLockById(foundTicket.getId())
                .orElse(foundTicket);
        User staff = userRepository.findById(staffId)
                .orElseThrow(() -> new ResourceNotFoundException("Staff not found: " + staffId));

        if (Boolean.TRUE.equals(ticket.getCheckedIn())) {
            throw new BusinessException("Ticket was already checked in at " + ticket.getCheckedInAt());
        }
        if (ticket.getStatus() != TicketStatus.VALID) {
            throw new BusinessException("Ticket cannot be checked in with status: " + ticket.getStatus());
        }
        Booking bookingRef = ticket.getBookingDetail() != null ? ticket.getBookingDetail().getBooking() : null;
        if (bookingRef == null) {
            throw new BusinessException("Ticket is not linked to a booking");
        }
        Booking booking = (bookingRepository != null && bookingRef.getId() != null)
                ? bookingRepository.findByIdWithLock(bookingRef.getId()).orElse(bookingRef)
                : bookingRef;

        if (booking.getStatus() != BookingStatus.PAID && booking.getStatus() != BookingStatus.CHECKED_IN) {
            throw new BusinessException("Only paid bookings can be checked in");
        }

        Showtime showtime = booking.getShowtime();
        if (showtime != null) {
            if (showtime.getStatus() == ShowtimeStatus.CANCELLED) {
                throw new BusinessException("Cannot check in ticket for a cancelled showtime");
            }
            if (showtime.getEndTime() != null && showtime.getEndTime().isBefore(LocalDateTime.now())) {
                throw new BusinessException("Cannot check in ticket because showtime has already ended");
            }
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
        if (qrImage.getSize() > MAX_QR_IMAGE_BYTES) {
            throw new BusinessException("QR image exceeds maximum allowed size of 5MB");
        }
        String qrCode = decodeQrImage(qrImage);
        return checkInTicket(qrCode, staffId);
    }

    private String decodeQrImage(MultipartFile qrImage) {
        try {
            byte[] bytes = qrImage.getBytes();
            if (bytes.length > MAX_QR_IMAGE_BYTES) {
                throw new BusinessException("QR image exceeds maximum allowed size of 5MB");
            }
            validateImageDimensions(bytes);
            BufferedImage image = ImageIO.read(new ByteArrayInputStream(bytes));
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

    private void validateImageDimensions(byte[] bytes) throws IOException {
        try (ImageInputStream iis = ImageIO.createImageInputStream(new ByteArrayInputStream(bytes))) {
            if (iis == null) {
                throw new BusinessException("Uploaded file is not a valid image");
            }
            Iterator<ImageReader> readers = ImageIO.getImageReaders(iis);
            if (!readers.hasNext()) {
                throw new BusinessException("Uploaded file is not a supported image format");
            }
            ImageReader reader = readers.next();
            try {
                reader.setInput(iis, true, true);
                int width = reader.getWidth(0);
                int height = reader.getHeight(0);
                if (width <= 0 || height <= 0 || width > MAX_QR_IMAGE_DIMENSION || height > MAX_QR_IMAGE_DIMENSION) {
                    throw new BusinessException("QR image dimensions exceed maximum allowed limits");
                }
            } finally {
                reader.dispose();
            }
        }
    }

    private Optional<Ticket> findTicketFromScanValue(String rawValue) {
        if (rawValue == null || rawValue.isBlank()) {
            return Optional.empty();
        }
        String value = rawValue.trim();
        Optional<Ticket> directMatch = ticketRepository.findByQrToken(value)
                .or(() -> ticketRepository.findByQrUrl(value));
        if (directMatch.isPresent()) {
            return directMatch;
        }

        try {
            var params = UriComponentsBuilder.fromUriString(value).build().getQueryParams();
            String ticketCode = params.getFirst("ticketCode");
            String qrToken = params.getFirst("qrToken");
            if (org.springframework.util.StringUtils.hasText(ticketCode) && org.springframework.util.StringUtils.hasText(qrToken)) {
                return ticketRepository.findByTicketCodeAndQrToken(ticketCode.trim(), qrToken.trim());
            }
            if (org.springframework.util.StringUtils.hasText(qrToken)) {
                return ticketRepository.findByQrToken(qrToken.trim());
            }
            return Optional.empty();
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
