package cdn

import (
	"context"

	"github.com/cloudquery/plugin-sdk/v4/schema"
	cdnclient "go.mws.cloud/go-sdk/service/cdn/client"
	cdnmodel "go.mws.cloud/go-sdk/service/cdn/model"
	cdnsdk "go.mws.cloud/go-sdk/service/cdn/sdk"

	"cq-source-mws/client"
)

func CacheTasks() *schema.Table {
	return &schema.Table{
		Name:        "mws_cdn_cache_tasks",
		Description: "CDN cache purge and prefetch tasks of every synced project",
		Resolver:    fetchCacheTasks,
		Multiplex:   client.ProjectMultiplex(),
		Transform:   client.TransformResource(&cdnmodel.CacheTaskOptionalResponse{}),
		Columns:     client.ProjectHierarchyColumns(),
	}
}

func fetchCacheTasks(ctx context.Context, meta schema.ClientMeta, _ *schema.Resource, res chan<- any) error {
	c := meta.(*client.Client)

	tasks, err := cdnsdk.NewCacheTask(ctx, c.SDK)
	if err != nil {
		return err
	}

	req := cdnclient.ListCacheTasksRequest{Project: c.ProjectName}
	return client.List(ctx, req, tasks.ListCacheTasks, res, c.Skip(serviceName))
}
