package iam

import (
	"context"

	"github.com/cloudquery/plugin-sdk/v4/schema"
	iamclient "go.mws.cloud/go-sdk/service/iam/client"
	iammodel "go.mws.cloud/go-sdk/service/iam/model"
	iamsdk "go.mws.cloud/go-sdk/service/iam/sdk"

	"cq-source-mws/client"
)

func WorkloadFederationProviders() *schema.Table {
	return &schema.Table{
		Name:        "mws_iam_workload_federation_providers",
		Description: "Identity providers of every workload federation",
		Resolver:    fetchWorkloadFederationProviders,
		Transform:   client.TransformResource(&iammodel.WorkloadFederationProviderOptionalResponse{}),
		Columns:     client.ChildColumns("workload_federation_id"),
	}
}

func fetchWorkloadFederationProviders(ctx context.Context, meta schema.ClientMeta, parent *schema.Resource, res chan<- any) error {
	c := meta.(*client.Client)
	federation, err := client.ParentResourceName(parent)
	if err != nil {
		return err
	}
	api, err := iamsdk.NewWorkloadFederationProvider(ctx, c.SDK)
	if err != nil {
		return err
	}

	req := iamclient.ListWorkloadFederationProvidersRequest{Project: c.ProjectName, WorkloadFederation: federation}
	return client.List(ctx, req, api.ListWorkloadFederationProviders, res, c.Skip(serviceName))
}
