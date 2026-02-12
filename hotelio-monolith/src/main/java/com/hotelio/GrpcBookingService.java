package com.hotelio;

import com.hotelio.monolith.entity.Booking;
import com.hotelio.monolith.grpc.BookingGrpcClient;
import com.hotelio.monolith.grpc.booking.BookingResponse;
import com.hotelio.monolith.service.BookingService;
import org.springframework.stereotype.Service;

import java.time.Instant;
import java.time.format.DateTimeParseException;
import java.util.Collections;
import java.util.List;

/**
 * Реализация BookingService, делегирующая создание бронирования в Booking Service по gRPC.
 * Список бронирований не поддерживается (возвращает пустой список).
 */
@Service("grpcBookingService")
public class GrpcBookingService implements BookingService {

    private final BookingGrpcClient bookingGrpcClient;

    public GrpcBookingService(BookingGrpcClient bookingGrpcClient) {
        this.bookingGrpcClient = bookingGrpcClient;
    }

    @Override
    public List<Booking> listAll(String userId) {
        return Collections.emptyList();
    }

    @Override
    public Booking createBooking(String userId, String hotelId, String promoCode) {
        BookingResponse response = bookingGrpcClient.createBooking(userId, hotelId, promoCode);
        return toEntity(response);
    }

    private static Booking toEntity(BookingResponse r) {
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
