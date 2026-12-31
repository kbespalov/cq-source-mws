package alb

import (
	"context"

	"github.com/cloudquery/plugin-sdk/v4/schema"
	albclient "go.mws.cloud/go-sdk/service/alb/client"
	albmodel "go.mws.cloud/go-sdk/service/alb/model"
	albsdk "go.mws.cloud/go-sdk/service/alb/sdk"

	"cq-source-mws/client"
)

func GRPCRoutes() *schema.Table {
	return &schema.Table{
		Name:        "mws_alb_grpc_routes",
		Description: "gRPC routes for application load balancers in every synced project",
		Resolver:    fetchGRPCRoutes,
		Multiplex:   client.ProjectMultiplex(),
		Transform:   client.TransformResource(&albmodel.GrpcRouteOptionalResponse{}),
		Columns:     client.ProjectHierarchyColumns(),
	}
}

func fetchGRPCRoutes(ctx context.Context, meta schema.ClientMeta, _ *schema.Resource, res chan<- any) error {
	c := meta.(*client.Client)
	api, err := albsdk.NewGrpcRoute(ctx, c.SDK)
	if err != nil {
		return err
	}

	req := albclient.ListGrpcRoutesRequest{Project: c.ProjectName}
	return fetchList(ctx, c, req, api.ListGrpcRoutes, res)
}
