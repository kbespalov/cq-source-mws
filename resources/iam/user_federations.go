package iam

import (
	"context"

	"github.com/cloudquery/plugin-sdk/v4/schema"
	iamclient "go.mws.cloud/go-sdk/service/iam/client"
	iammodel "go.mws.cloud/go-sdk/service/iam/model"
	iamsdk "go.mws.cloud/go-sdk/service/iam/sdk"

	"cq-source-mws/client"
)

func UserFederations() *schema.Table {
	return &schema.Table{
		Name:        "mws_iam_user_federations",
		Description: "User federations of every synced organization",
		Resolver:    fetchUserFederations,
		Multiplex:   client.OrganizationMultiplex(),
		Transform:   client.TransformResource(&iammodel.UserFederationOptionalResponse{}),
		Columns:     []schema.Column{client.OrganizationColumn},
		Relations:   []*schema.Table{UserFederationProviders()},
	}
}

func fetchUserFederations(ctx context.Context, meta schema.ClientMeta, _ *schema.Resource, res chan<- any) error {
	c := meta.(*client.Client)
	api, err := iamsdk.NewUserFederation(ctx, c.SDK)
	if err != nil {
		return err
	}

	req := iamclient.ListUserFederationsRequest{Organization: c.OrganizationName}
	return client.List(ctx, req, api.ListUserFederations, res, c.Skip(serviceName))
}
