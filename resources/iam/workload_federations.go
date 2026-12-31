package iam

import (
	"context"

	"github.com/cloudquery/plugin-sdk/v4/schema"
	iamclient "go.mws.cloud/go-sdk/service/iam/client"
	iammodel "go.mws.cloud/go-sdk/service/iam/model"
	iamsdk "go.mws.cloud/go-sdk/service/iam/sdk"

	"cq-source-mws/client"
)

func WorkloadFederations() *schema.Table {
	return &schema.Table{
		Name:        "mws_iam_workload_federations",
		Description: "Workload federations of every synced project",
		Resolver:    fetchWorkloadFederations,
		Multiplex:   client.ProjectMultiplex(),
		Transform:   client.TransformResource(&iammodel.WorkloadFederationOptionalResponse{}),
		Columns:     client.ProjectHierarchyColumns(),
		Relations:   []*schema.Table{WorkloadFederationProviders()},
	}
}

func fetchWorkloadFederations(ctx context.Context, meta schema.ClientMeta, _ *schema.Resource, res chan<- any) error {
	c := meta.(*client.Client)
	api, err := iamsdk.NewWorkloadFederation(ctx, c.SDK)
	if err != nil {
		return err
	}

	req := iamclient.ListWorkloadFederationsRequest{Project: c.ProjectName}
	return client.List(ctx, req, api.ListWorkloadFederations, res, c.Skip(serviceName))
}
