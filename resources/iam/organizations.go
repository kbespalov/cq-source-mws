package iam

import (
	"context"

	"github.com/cloudquery/plugin-sdk/v4/schema"
	iamclient "go.mws.cloud/go-sdk/service/iam/client"
	iammodel "go.mws.cloud/go-sdk/service/iam/model"
	iamsdk "go.mws.cloud/go-sdk/service/iam/sdk"

	"cq-source-mws/client"
)

// Organizations fetches the IAM organization settings (such as organizational
// quotas) for every organization discovered from the project hierarchy.
func Organizations() *schema.Table {
	return &schema.Table{
		Name:        "mws_iam_organizations",
		Description: "IAM organization settings and quotas for every synced organization",
		Resolver:    fetchOrganizations,
		Multiplex:   client.OrganizationMultiplex(),
		Transform:   client.TransformResource(&iammodel.IamOrganizationOptionalResponse{}),
		Columns:     []schema.Column{client.OrganizationColumn},
	}
}

func fetchOrganizations(ctx context.Context, meta schema.ClientMeta, _ *schema.Resource, res chan<- any) error {
	c := meta.(*client.Client)

	orgs, err := iamsdk.NewIamOrganization(ctx, c.SDK)
	if err != nil {
		return err
	}

	req := iamclient.GetIamOrganizationRequest{Organization: c.OrganizationName}
	return client.Fetch(func() ([]*iammodel.IamOrganizationOptionalResponse, error) {
		org, err := orgs.GetIamOrganization(ctx, req)
		if err != nil {
			return nil, err
		}
		if org == nil {
			return nil, nil
		}
		return []*iammodel.IamOrganizationOptionalResponse{org}, nil
	}, res, c.Skip(serviceName))
}
