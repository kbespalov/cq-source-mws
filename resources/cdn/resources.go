// Package cdn holds the tables of the Content Delivery Network service: the
// CDN resources and cache tasks of each project, plus the global list of CDN
// egress IP prefixes.
package cdn

import (
	"context"

	"github.com/cloudquery/plugin-sdk/v4/schema"
	cdnclient "go.mws.cloud/go-sdk/service/cdn/client"
	cdnmodel "go.mws.cloud/go-sdk/service/cdn/model"
	cdnsdk "go.mws.cloud/go-sdk/service/cdn/sdk"

	"cq-source-mws/client"
)

// serviceName is what a skipped project is logged under.
const serviceName = "cdn"

func Resources() *schema.Table {
	return &schema.Table{
		Name:        "mws_cdn_resources",
		Description: "CDN resources of every synced project",
		Resolver:    fetchResources,
		Multiplex:   client.ProjectMultiplex(),
		Transform:   client.TransformResource(&cdnmodel.CdnResourceOptionalResponse{}),
		Columns:     client.ProjectHierarchyColumns(),
	}
}

func fetchResources(ctx context.Context, meta schema.ClientMeta, _ *schema.Resource, res chan<- any) error {
	c := meta.(*client.Client)

	resources, err := cdnsdk.NewCdnResource(ctx, c.SDK)
	if err != nil {
		return err
	}

	req := cdnclient.ListCdnResourcesRequest{Project: c.ProjectName}
	return client.List(ctx, req, resources.ListCdnResources, res, c.Skip(serviceName))
}
