// Package alb lists application load balancers, backend groups and routes by project.
package alb

import (
	"context"

	"github.com/cloudquery/plugin-sdk/v4/schema"
	albclient "go.mws.cloud/go-sdk/service/alb/client"
	albmodel "go.mws.cloud/go-sdk/service/alb/model"
	albsdk "go.mws.cloud/go-sdk/service/alb/sdk"

	"cq-source-mws/client"
)

func LoadBalancers() *schema.Table {
	return &schema.Table{
		Name:        "mws_alb_load_balancers",
		Description: "Application load balancers in every synced project",
		Resolver:    fetchLoadBalancers,
		Multiplex:   client.ProjectMultiplex(),
		Transform:   client.TransformResource(&albmodel.ApplicationLoadBalancerOptionalResponse{}),
		Columns:     client.ProjectHierarchyColumns(),
	}
}

func fetchLoadBalancers(ctx context.Context, meta schema.ClientMeta, _ *schema.Resource, res chan<- any) error {
	c := meta.(*client.Client)
	api, err := albsdk.NewApplicationLoadBalancer(ctx, c.SDK)
	if err != nil {
		return err
	}

	req := albclient.ListApplicationLoadBalancersRequest{Project: c.ProjectName}
	return fetchList(ctx, c, req, api.ListApplicationLoadBalancers, res)
}

// ALB accepts pageSize but its SDK responses expose only items, with no
// nextPageToken. Request the same page size as the paginated services.
func fetchList[T, Req any, Resp interface{ GetItems() []T }](
	ctx context.Context, c *client.Client, req Req, do func(context.Context, Req) (Resp, error), res chan<- any,
) error {
	return client.Fetch(func() ([]T, error) {
		resp, err := do(ctx, client.WithPageSize(req))
		if err != nil {
			return nil, err
		}
		return resp.GetItems(), nil
	}, res, c.Skip("alb"))
}
