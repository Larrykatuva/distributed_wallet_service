package grpc

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/katuva/wallet/internal/models"
	"github.com/katuva/wallet/internal/services"
	"github.com/katuva/wallet/internal/types"
	"github.com/katuva/wallet/internal/validation"
	pb "github.com/katuva/wallet/proto/wallet"
)

type WalletGrpcHandler struct {
	pb.UnimplementedWalletServiceServer
	wallets *services.WalletService
}

func NewWalletGrpcHandler(wallets *services.WalletService) *WalletGrpcHandler {
	return &WalletGrpcHandler{wallets: wallets}
}

func (h *WalletGrpcHandler) Create(_ context.Context, req *pb.CreateWalletRequest) (*pb.WalletResponse, error) {
	fe := validation.FieldErrors{}
	profileID, err := uuid.Parse(req.ProfileId)
	if err != nil {
		fe["profile_id"] = "is not a valid UUID"
	}
	merchantID, err := uuid.Parse(req.MerchantId)
	if err != nil {
		fe["merchant_id"] = "is not a valid UUID"
	}
	if len(fe) > 0 {
		return nil, toStatus(fe)
	}

	payload := types.WalletReqDto{ProfileID: profileID, MerchantID: merchantID, Currency: req.Currency}
	if err := validation.Struct(&payload); err != nil {
		return nil, toStatus(err)
	}

	wallet, err := h.wallets.Create(payload)
	if err != nil {
		return nil, toStatus(err)
	}
	return walletToProto(wallet), nil
}

func (h *WalletGrpcHandler) Get(_ context.Context, req *pb.GetWalletRequest) (*pb.WalletResponse, error) {
	id, err := uuid.Parse(req.Id)
	if err != nil {
		return nil, toStatus(validation.FieldErrors{"id": "is not a valid UUID"})
	}

	wallet, err := h.wallets.Get(id)
	if err != nil {
		return nil, toStatus(err)
	}
	return walletToProto(wallet), nil
}

func (h *WalletGrpcHandler) GetByNumber(_ context.Context, req *pb.GetWalletByNumberRequest) (*pb.WalletResponse, error) {
	if req.Number == "" {
		return nil, toStatus(validation.FieldErrors{"number": "is required"})
	}
	wallet, err := h.wallets.GetByNumber(req.Number)
	if err != nil {
		return nil, toStatus(err)
	}
	return walletToProto(wallet), nil
}

func (h *WalletGrpcHandler) List(_ context.Context, req *pb.ListWalletsRequest) (*pb.ListWalletsResponse, error) {
	fe := validation.FieldErrors{}
	f := types.WalletFilter{
		MerchantID: optionalUUID(req.MerchantId, "merchant_id", fe),
		ProfileID:  optionalUUID(req.ProfileId, "profile_id", fe),
	}
	if req.Currency != nil && *req.Currency != "" {
		f.Currency = req.Currency
	}
	if req.Status != nil && *req.Status != "" {
		ws := models.WalletStatus(*req.Status)
		switch ws {
		case models.WalletStatusActive, models.WalletStatusSuspended, models.WalletStatusFrozen, models.WalletStatusClosed:
			f.Status = &ws
		default:
			fe["status"] = "must be one of: active, suspended, frozen, closed"
		}
	}
	if len(fe) > 0 {
		return nil, toStatus(fe)
	}

	page, err := h.wallets.List(f, types.Pagination{Page: int(req.Page), PageSize: int(req.PageSize)})
	if err != nil {
		return nil, toStatus(err)
	}
	out := &pb.ListWalletsResponse{
		Data:     make([]*pb.WalletResponse, 0, len(page.Data)),
		Page:     int32(page.Page),
		PageSize: int32(page.PageSize),
		Total:    page.Total,
	}
	for _, w := range page.Data {
		out.Data = append(out.Data, walletToProto(w))
	}
	return out, nil
}

func (h *WalletGrpcHandler) Summary(_ context.Context, req *pb.WalletSummaryRequest) (*pb.WalletSummaryResponse, error) {
	merchantID, err := uuid.Parse(req.MerchantId)
	if err != nil {
		return nil, toStatus(validation.FieldErrors{"merchant_id": "is not a valid UUID"})
	}
	summary, err := h.wallets.Summary(merchantID)
	if err != nil {
		return nil, toStatus(err)
	}
	out := &pb.WalletSummaryResponse{
		MerchantId: summary.MerchantID.String(),
		Currencies: make([]*pb.WalletCurrencySummary, 0, len(summary.Currencies)),
	}
	for _, c := range summary.Currencies {
		out.Currencies = append(out.Currencies, &pb.WalletCurrencySummary{
			Currency:          c.Currency,
			Wallets:           c.Wallets,
			Active:            c.Active,
			AvailableBalance:  c.AvailableBalance.String(),
			ProcessingBalance: c.ProcessingBalance.String(),
			ActualBalance:     c.ActualBalance.String(),
		})
	}
	return out, nil
}

// optionalUUID parses an optional UUID field, recording a field error when
// it is set but malformed.
func optionalUUID(value *string, field string, fe validation.FieldErrors) *uuid.UUID {
	if value == nil || *value == "" {
		return nil
	}
	id, err := uuid.Parse(*value)
	if err != nil {
		fe[field] = "is not a valid UUID"
		return nil
	}
	return &id
}

func walletToProto(w types.WalletResDto) *pb.WalletResponse {
	return &pb.WalletResponse{
		Id:                w.ID.String(),
		CreatedAt:         w.CreatedAt.Format(time.RFC3339),
		UpdatedAt:         w.UpdatedAt.Format(time.RFC3339),
		Number:            w.Number,
		Status:            string(w.Status),
		Currency:          w.Currency,
		AvailableBalance:  w.AvailableBalance.String(),
		ProcessingBalance: w.ProcessingBalance.String(),
		ActualBalance:     w.ActualBalance.String(),
		Version:           w.Version,
		Profile:           &pb.ProfileDto{Id: w.Profile.ID.String(), FullName: w.Profile.FullName, Type: string(w.Profile.Type)},
		Merchant:          &pb.ProfileDto{Id: w.Merchant.ID.String(), FullName: w.Merchant.FullName, Type: string(w.Merchant.Type)},
	}
}
