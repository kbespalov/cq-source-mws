package alb

import (
	"context"

	"github.com/cloudquery/plugin-sdk/v4/schema"
	albclient "go.mws.cloud/go-sdk/service/alb/client"
	albmodel "go.mws.cloud/go-sdk/service/alb/model"
	albsdk "go.mws.cloud/go-sdk/service/alb/sdk"

	"cq-source-mws/client"
)

func HTTPRoutes() *schema.Table {
	return &schema.Table{
		Name:        "mws_alb_http_routes",
		Description: "HTTP routes for application load balancers in every synced project",
		Resolver:    fetchHTTPRoutes,
		Multiplex:   client.ProjectMultiplex(),
		Transform:   client.TransformResource(&albmodel.HttpRouteOptionalResponse{}),
		Columns:     client.ProjectHierarchyColumns(),
	}
}

func fetchHTTPRoutes(ctx context.Context, meta schema.ClientMeta, _ *schema.Resource, res chan<- any) error {
	c := meta.(*client.Client)
	api, err := albsdk.NewHttpRoute(ctx, c.SDK)
	if err != nil {
		return err
	}

	req := albclient.ListHttpRoutesRequest{Project: c.ProjectName}
	return fetchList(ctx, c, req, api.ListHttpRoutes, res)
}
