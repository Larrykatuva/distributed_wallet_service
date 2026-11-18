package grpc

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"
	"github.com/katuva/wallet/internal/models"
	"github.com/katuva/wallet/internal/services"
	"github.com/katuva/wallet/internal/types"
	"github.com/katuva/wallet/internal/validation"
	pb "github.com/katuva/wallet/proto/profile"
)

type ProfileGrpcHandler struct {
	pb.UnimplementedProfileServiceServer
	profiles *services.ProfileService
}

func NewProfileGrpcHandler(profiles *services.ProfileService) *ProfileGrpcHandler {
	return &ProfileGrpcHandler{profiles: profiles}
}

func (h *ProfileGrpcHandler) Register(_ context.Context, req *pb.RegisterRequest) (*pb.RegisterResponse, error) {
	payload := types.ProfileReqDto{
		ExternalId: req.ExternalId,
		Type:       models.ProfileType(req.Type),
		FullName:   req.FullName,
		Email:      req.Email,
		Phone:      req.Phone,
	}
	if req.Metadata != nil && *req.Metadata != "" {
		if !json.Valid([]byte(*req.Metadata)) {
			return nil, toStatus(validation.FieldErrors{"metadata": "is not valid JSON"})
		}
		payload.Metadata = json.RawMessage(*req.Metadata)
	}
	if err := validation.Struct(&payload); err != nil {
		return nil, toStatus(err)
	}

	profile, err := h.profiles.Register(payload)
	if err != nil {
		return nil, toStatus(err)
	}
	return profileToProto(profile), nil
}

func (h *ProfileGrpcHandler) Get(_ context.Context, req *pb.GetProfileRequest) (*pb.RegisterResponse, error) {
	id, err := uuid.Parse(req.Id)
	if err != nil {
		return nil, toStatus(validation.FieldErrors{"id": "is not a valid UUID"})
	}
	profile, err := h.profiles.Get(id)
	if err != nil {
		return nil, toStatus(err)
	}
	return profileToProto(profile), nil
}

func (h *ProfileGrpcHandler) List(_ context.Context, req *pb.ListProfilesRequest) (*pb.ListProfilesResponse, error) {
	f := types.ProfileFilter{}
	if req.ExternalId != nil && *req.ExternalId != "" {
		f.ExternalID = req.ExternalId
	}
	if req.Search != nil && *req.Search != "" {
		f.Search = req.Search
	}
	if req.Type != nil && *req.Type != "" {
		pt := models.ProfileType(*req.Type)
		if pt != models.ProfileTypeIndividual && pt != models.ProfileTypeBusiness {
			return nil, toStatus(validation.FieldErrors{"type": "must be one of: individual, business"})
		}
		f.Type = &pt
	}

	page, err := h.profiles.List(f, types.Pagination{Page: int(req.Page), PageSize: int(req.PageSize)})
	if err != nil {
		return nil, toStatus(err)
	}
	out := &pb.ListProfilesResponse{
		Data:     make([]*pb.RegisterResponse, 0, len(page.Data)),
		Page:     int32(page.Page),
		PageSize: int32(page.PageSize),
		Total:    page.Total,
	}
	for _, p := range page.Data {
		out.Data = append(out.Data, profileToProto(p))
	}
	return out, nil
}

func profileToProto(p types.ProfileResDto) *pb.RegisterResponse {
	return &pb.RegisterResponse{
		Id:         p.ID.String(),
		ExternalId: p.ExternalId,
		Type:       string(p.Type),
		FullName:   p.FullName,
		Email:      p.Email,
	}
}
