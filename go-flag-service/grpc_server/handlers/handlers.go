package handlers

import (
	"context"
	"goplay/api/structs"

	"goplay/api/gen/proto"
)

var grpcFlags = []structs.Flags{
	{Name: "port", Description: "Port to run the gRPC server on", Value: "5050"},
	{Name: "keepalive_time", Description: "Keepalive time in seconds", Value: "7200"},
	{Name: "verbose", Description: "Enable verbose logging", Value: "false"},
}

type FlagServer struct{}

func NewFlagService() *FlagServer {
	return &FlagServer{}
}

func (s *FlagServer) ListFlags(_ context.Context, req *proto.ListFlagsRequest) (*proto.ListFlagsResponse, error) {
	var flags []*proto.Flag

	for _, f := range grpcFlags {
		flags = append(flags, &proto.Flag{
			Name:        f.Name,
			Description: f.Description,
			Value:       f.Value,
		})
	}
	return &proto.ListFlagsResponse{Flags: flags}, nil
}

func (s *FlagServer) GetFlag(_ context.Context, req *proto.GetFlagRequest) (*proto.GetFlagResponse, error) {
	for _, f := range grpcFlags {
		if f.Name == req.Name {
			f := proto.Flag{
				Name:        f.Name,
				Description: f.Description,
				Value:       f.Value,
			}

			return &proto.GetFlagResponse{Flag: &f}, nil
		}
	}
	return nil, nil
}
