package com.hotelio.monolith.grpc;

import com.hotelio.monolith.grpc.booking.BookingRequest;
import com.hotelio.monolith.grpc.booking.BookingResponse;
import com.hotelio.monolith.grpc.booking.BookingServiceGrpc;
import io.grpc.ManagedChannel;
import io.grpc.ManagedChannelBuilder;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.beans.factory.annotation.Value;
import org.springframework.stereotype.Component;

import jakarta.annotation.PreDestroy;

/**
 * gRPC-клиент к Booking Service. Монолит перенаправляет сюда запросы на создание бронирования.
 */
@Component
public class BookingGrpcClient {

    private static final Logger log = LoggerFactory.getLogger(BookingGrpcClient.class);

    private final String host;
    private final int port;
    private ManagedChannel channel;
    private BookingServiceGrpc.BookingServiceBlockingStub stub;

    public BookingGrpcClient(
            @Value("${BOOKING_SERVICE_GRPC_HOST:localhost}") String host,
            @Value("${BOOKING_SERVICE_GRPC_PORT:9091}") int port) {
        this.host = host;
        this.port = port;
        this.channel = ManagedChannelBuilder.forAddress(host, port).usePlaintext().build();
        this.stub = BookingServiceGrpc.newBlockingStub(channel);
        log.info("Booking gRPC client connected to {}:{}", host, port);
    }

    public BookingResponse createBooking(String userId, String hotelId, String promoCode) {
        BookingRequest req = BookingRequest.newBuilder()
                .setUserId(userId)
                .setHotelId(hotelId)
                .setPromoCode(promoCode != null ? promoCode : "")
                .build();
        return stub.createBooking(req);
    }

    @PreDestroy
    public void shutdown() {
        if (channel != null && !channel.isShutdown()) {
            channel.shutdown();
        }
    }
}
