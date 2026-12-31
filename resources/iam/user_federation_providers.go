package iam

import (
	"context"

	"github.com/cloudquery/plugin-sdk/v4/schema"
	iamclient "go.mws.cloud/go-sdk/service/iam/client"
	iammodel "go.mws.cloud/go-sdk/service/iam/model"
	iamsdk "go.mws.cloud/go-sdk/service/iam/sdk"

	"cq-source-mws/client"
)

func UserFederationProviders() *schema.Table {
	return &schema.Table{
		Name:        "mws_iam_user_federation_providers",
		Description: "Identity providers of every user federation",
		Resolver:    fetchUserFederationProviders,
		Transform:   client.TransformResource(&iammodel.UserFederationProviderOptionalResponse{}),
		Columns:     []schema.Column{client.OrganizationColumn, client.ParentColumn("user_federation_id")},
	}
}

func fetchUserFederationProviders(ctx context.Context, meta schema.ClientMeta, parent *schema.Resource, res chan<- any) error {
	c := meta.(*client.Client)
	federation, err := client.ParentResourceName(parent)
	if err != nil {
		return err
	}
	api, err := iamsdk.NewUserFederationProvider(ctx, c.SDK)
	if err != nil {
		return err
	}

	req := iamclient.ListUserFederationProvidersRequest{Organization: c.OrganizationName, UserFederation: federation}
	return client.List(ctx, req, api.ListUserFederationProviders, res, c.Skip(serviceName))
}
