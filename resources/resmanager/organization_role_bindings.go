package resmanager

import (
	"context"

	"github.com/cloudquery/plugin-sdk/v4/schema"
	commonmodel "go.mws.cloud/go-sdk/service/common/model"
	orgclient "go.mws.cloud/go-sdk/service/org/client"
	orgsdk "go.mws.cloud/go-sdk/service/org/sdk"

	"cq-source-mws/client"
)

func OrganizationRoleBindings() *schema.Table {
	return &schema.Table{
		Name:        "mws_resmanager_organization_role_bindings",
		Description: "Who holds which role on every synced organization",
		Resolver:    fetchOrganizationRoleBindings,
		Multiplex:   client.OrganizationMultiplex(),
		Transform:   client.TransformResource(&commonmodel.CommonRoleBindingOptionalResponse{}),
		Columns:     []schema.Column{client.OrganizationColumn},
	}
}

func fetchOrganizationRoleBindings(ctx context.Context, meta schema.ClientMeta, _ *schema.Resource, res chan<- any) error {
	c := meta.(*client.Client)
	bindings, err := orgsdk.NewOrganizationRoleBinding(ctx, c.SDK)
	if err != nil {
		return err
	}

	req := orgclient.ListOrganizationRoleBindingsRequest{Organization: c.OrganizationName}
	return client.List(ctx, req, bindings.ListOrganizationRoleBindings, res, c.Skip(serviceName))
}
