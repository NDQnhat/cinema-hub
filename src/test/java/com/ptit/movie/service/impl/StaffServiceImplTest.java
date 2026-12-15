package com.ptit.movie.service.impl;

import com.ptit.movie.dto.response.TicketResponse;
import com.ptit.movie.entity.Booking;
import com.ptit.movie.entity.BookingDetail;
import com.ptit.movie.entity.Showtime;
import com.ptit.movie.entity.Ticket;
import com.ptit.movie.entity.TicketScan;
import com.ptit.movie.entity.User;
import com.ptit.movie.entity.enums.BookingStatus;
import com.ptit.movie.entity.enums.ShowtimeStatus;
import com.ptit.movie.entity.enums.TicketStatus;
import com.ptit.movie.exception.BusinessException;
import com.ptit.movie.exception.ResourceNotFoundException;
import com.ptit.movie.repository.BookingRepository;
import com.ptit.movie.repository.TicketRepository;
import com.ptit.movie.repository.TicketScanRepository;
import com.ptit.movie.repository.UserRepository;
import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.extension.ExtendWith;
import org.mockito.InjectMocks;
import org.mockito.Mock;
import org.mockito.junit.jupiter.MockitoExtension;

import java.time.LocalDateTime;
import java.util.Optional;

import static org.junit.jupiter.api.Assertions.*;
import static org.mockito.ArgumentMatchers.any;
import static org.mockito.Mockito.*;

@ExtendWith(MockitoExtension.class)
class StaffServiceImplTest {

    @Mock
    private TicketRepository ticketRepository;

    @Mock
    private TicketScanRepository ticketScanRepository;

    @Mock
    private UserRepository userRepository;

    @Mock
    private BookingRepository bookingRepository;

    @InjectMocks
    private StaffServiceImpl staffService;

    private User staffUser;
    private Ticket validTicket;
    private Booking paidBooking;

    @BeforeEach
    void setUp() {
        staffUser = new User();
        staffUser.setId(99L);
        staffUser.setEmail("staff@cinema.com");

        paidBooking = new Booking();
        paidBooking.setId(10L);
        paidBooking.setStatus(BookingStatus.PAID);

        BookingDetail detail = new BookingDetail();
        detail.setId(20L);
        detail.setBooking(paidBooking);

        validTicket = new Ticket();
        validTicket.setId(100L);
        validTicket.setTicketCode("TK-123456");
        validTicket.setQrToken("secret-token-abc");
        validTicket.setStatus(TicketStatus.VALID);
        validTicket.setCheckedIn(false);
        validTicket.setBookingDetail(detail);
    }

    @Test
    void checkInTicket_Success_WhenValidQrTokenScanned() {
        when(ticketRepository.findByQrToken("secret-token-abc")).thenReturn(Optional.of(validTicket));
        when(userRepository.findById(99L)).thenReturn(Optional.of(staffUser));
        when(ticketRepository.save(any(Ticket.class))).thenReturn(validTicket);
        when(ticketScanRepository.save(any(TicketScan.class))).thenReturn(null);

        TicketResponse response = staffService.checkInTicket("secret-token-abc", 99L);

        assertNotNull(response);
        assertEquals(TicketStatus.USED, validTicket.getStatus());
        assertTrue(validTicket.getCheckedIn());
        assertEquals(BookingStatus.CHECKED_IN, paidBooking.getStatus());
        verify(ticketScanRepository).save(any(TicketScan.class));
    }

    @Test
    void checkInTicket_RejectsGuessableRawTicketCode_WhenQrTokenMissing() {
        when(ticketRepository.findByQrToken("TK-123456")).thenReturn(Optional.empty());
        when(ticketRepository.findByQrUrl("TK-123456")).thenReturn(Optional.empty());

        assertThrows(ResourceNotFoundException.class, () ->
                staffService.checkInTicket("TK-123456", 99L)
        );

        verify(ticketRepository, never()).findByTicketCode(anyString());
        verify(ticketScanRepository, never()).save(any());
    }

    @Test
    void checkInTicket_ThrowsBusinessException_WhenAlreadyCheckedIn() {
        validTicket.setCheckedIn(true);
        validTicket.setCheckedInAt(LocalDateTime.now().minusHours(1));

        when(ticketRepository.findByQrToken("secret-token-abc")).thenReturn(Optional.of(validTicket));
        when(userRepository.findById(99L)).thenReturn(Optional.of(staffUser));

        BusinessException ex = assertThrows(BusinessException.class, () ->
                staffService.checkInTicket("secret-token-abc", 99L)
        );

        assertTrue(ex.getMessage().contains("already checked in"));
    }

    @Test
    void checkInTicket_ThrowsBusinessException_WhenShowtimeAlreadyEnded() {
        Showtime endedShowtime = Showtime.builder()
                .id(55L)
                .status(ShowtimeStatus.SCHEDULED)
                .startTime(LocalDateTime.now().minusHours(4))
                .endTime(LocalDateTime.now().minusHours(2))
                .build();
        paidBooking.setShowtime(endedShowtime);

        when(ticketRepository.findByQrToken("secret-token-abc")).thenReturn(Optional.of(validTicket));
        when(ticketRepository.findWithLockById(100L)).thenReturn(Optional.of(validTicket));
        when(userRepository.findById(99L)).thenReturn(Optional.of(staffUser));
        when(bookingRepository.findByIdWithLock(10L)).thenReturn(Optional.of(paidBooking));

        BusinessException ex = assertThrows(BusinessException.class, () ->
                staffService.checkInTicket("secret-token-abc", 99L)
        );

        assertTrue(ex.getMessage().contains("already ended"));
    }
}
