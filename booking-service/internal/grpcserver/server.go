package grpcserver

import (
	"booking-service/internal/grpcclient/bookingpb"
	"booking-service/internal/model"
	"booking-service/internal/service"
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Server реализует gRPC BookingService — монолит перенаправляет сюда create booking.
type Server struct {
	bookingpb.UnimplementedBookingServiceServer
	svc *service.Service
}

// NewServer создаёт gRPC server.
func NewServer(svc *service.Service) *Server {
	return &Server{svc: svc}
}

// CreateBooking вызывается монолитом при перенаправлении запроса на создание бронирования.
func (s *Server) CreateBooking(ctx context.Context, req *bookingpb.BookingRequest) (*bookingpb.BookingResponse, error) {
	if req == nil || req.UserId == "" || req.HotelId == "" {
		return nil, status.Error(codes.InvalidArgument, "user_id and hotel_id required")
	}
	b, err := s.svc.CreateBooking(ctx, req.UserId, req.HotelId, req.PromoCode)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	return bookingToProto(b), nil
}

// ListBookings возвращает список бронирований (из своей БД).
func (s *Server) ListBookings(ctx context.Context, req *bookingpb.BookingListRequest) (*bookingpb.BookingListResponse, error) {
	var userID string
	if req != nil {
		userID = req.UserId
	}
	list, err := s.svc.ListBookings(ctx, userID)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	out := &bookingpb.BookingListResponse{
		Bookings: make([]*bookingpb.BookingResponse, 0, len(list)),
	}
	for _, b := range list {
		out.Bookings = append(out.Bookings, bookingToProto(b))
	}
	return out, nil
}

func bookingToProto(b *model.Booking) *bookingpb.BookingResponse {
	if b == nil {
		return nil
	}
	promoCode := ""
	if b.PromoCode != nil {
		promoCode = *b.PromoCode
	}
	return &bookingpb.BookingResponse{
		Id:              b.ID,
		UserId:          b.UserID,
		HotelId:         b.HotelID,
		PromoCode:       promoCode,
		DiscountPercent: b.DiscountPercent,
		Price:           b.Price,
		CreatedAt:       b.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
}
