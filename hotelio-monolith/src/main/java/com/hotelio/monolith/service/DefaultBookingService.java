package com.hotelio.monolith.service;

import com.hotelio.monolith.entity.Booking;
import com.hotelio.monolith.grpc.BookingGrpcClient;
import com.hotelio.monolith.grpc.booking.BookingResponse;
import com.hotelio.monolith.repository.BookingRepository;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.context.annotation.Primary;
import org.springframework.stereotype.Service;

import java.time.Instant;
import java.time.format.DateTimeParseException;
import java.util.List;

/**
 * Сервис бронирований: создание перенаправляется в Booking Service по gRPC,
 * список пока отдаётся из БД монолита.
 */
@Service("bookingService")
@Primary
public class DefaultBookingService implements BookingService {

    private static final Logger log = LoggerFactory.getLogger(DefaultBookingService.class);

    private final BookingRepository bookingRepository;
    private final BookingGrpcClient bookingGrpcClient;

    public DefaultBookingService(BookingRepository bookingRepository, BookingGrpcClient bookingGrpcClient) {
        this.bookingRepository = bookingRepository;
        this.bookingGrpcClient = bookingGrpcClient;
    }

    @Override
    public List<Booking> listAll(String userId) {
        return userId != null ? bookingRepository.findByUserId(userId) : bookingRepository.findAll();
    }

    /**
     * Перенаправляет запрос в Booking Service по gRPC, сохраняет результат в БД монолита для списка.
     */
    @Override
    public Booking createBooking(String userId, String hotelId, String promoCode) {
        log.info("Forwarding create booking to Booking Service: userId={}, hotelId={}, promoCode={}", userId, hotelId, promoCode);
        BookingResponse response = bookingGrpcClient.createBooking(userId, hotelId, promoCode);
        Booking booking = toEntity(response);
        return bookingRepository.save(booking);
    }

    static Booking toEntity(BookingResponse r) {
        Booking b = new Booking();
        b.setUserId(r.getUserId());
        b.setHotelId(r.getHotelId());
        b.setPromoCode(r.getPromoCode().isEmpty() ? null : r.getPromoCode());
        b.setDiscountPercent(r.getDiscountPercent());
        b.setPrice(r.getPrice());
        b.setCreatedAt(parseInstant(r.getCreatedAt()));
        return b;
    }

    private static Instant parseInstant(String createdAt) {
        if (createdAt == null || createdAt.isEmpty()) return Instant.now();
        try {
            return Instant.parse(createdAt);
        } catch (DateTimeParseException e) {
            return Instant.now();
        }
    }
}
