package alb

import (
	"context"
	"strings"

	"github.com/cloudquery/plugin-sdk/v4/schema"
	albclient "go.mws.cloud/go-sdk/service/alb/client"
	albmodel "go.mws.cloud/go-sdk/service/alb/model"
	albsdk "go.mws.cloud/go-sdk/service/alb/sdk"

	"cq-source-mws/client"
)

func BackendGroups() *schema.Table {
	return &schema.Table{
		Name:        "mws_alb_backend_groups",
		Description: "ALB backend groups in every synced project",
		Resolver:    fetchBackendGroups,
		Multiplex:   client.ProjectMultiplex(),
		Transform:   transformBackendGroup,
		Columns:     client.ProjectHierarchyColumns(),
	}
}

// The full backend traffic policy prefix makes the HTTP health check's
// expected_response_text and expected_response_binary collide at 63 bytes.
func transformBackendGroup(table *schema.Table) error {
	if err := client.TransformResource(&albmodel.BackendGroupOptionalResponse{})(table); err != nil {
		return err
	}
	for i, col := range table.Columns {
		if suffix, ok := strings.CutPrefix(col.Name, "spec_backend_traffic_policy_"); ok {
			table.Columns[i].Name = "spec_policy_" + suffix
		}
	}
	return nil
}

func fetchBackendGroups(ctx context.Context, meta schema.ClientMeta, _ *schema.Resource, res chan<- any) error {
	c := meta.(*client.Client)
	api, err := albsdk.NewBackendGroup(ctx, c.SDK)
	if err != nil {
		return err
	}

	req := albclient.ListBackendGroupsRequest{Project: c.ProjectName}
	return fetchList(ctx, c, req, api.ListBackendGroups, res)
}
