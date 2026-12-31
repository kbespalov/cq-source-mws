package alb

import (
	"context"

	"github.com/cloudquery/plugin-sdk/v4/schema"
	albclient "go.mws.cloud/go-sdk/service/alb/client"
	albmodel "go.mws.cloud/go-sdk/service/alb/model"
	albsdk "go.mws.cloud/go-sdk/service/alb/sdk"

	"cq-source-mws/client"
)

func TLSRoutes() *schema.Table {
	return &schema.Table{
		Name:        "mws_alb_tls_routes",
		Description: "TLS routes for application load balancers in every synced project",
		Resolver:    fetchTLSRoutes,
		Multiplex:   client.ProjectMultiplex(),
		Transform:   client.TransformResource(&albmodel.TlsRouteOptionalResponse{}),
		Columns:     client.ProjectHierarchyColumns(),
	}
}

func fetchTLSRoutes(ctx context.Context, meta schema.ClientMeta, _ *schema.Resource, res chan<- any) error {
	c := meta.(*client.Client)
	api, err := albsdk.NewTlsRoute(ctx, c.SDK)
	if err != nil {
		return err
	}

	req := albclient.ListTlsRoutesRequest{Project: c.ProjectName}
	return fetchList(ctx, c, req, api.ListTlsRoutes, res)
}
