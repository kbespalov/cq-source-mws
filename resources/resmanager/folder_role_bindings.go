package resmanager

import (
	"context"

	"github.com/cloudquery/plugin-sdk/v4/schema"
	commonmodel "go.mws.cloud/go-sdk/service/common/model"
	orgclient "go.mws.cloud/go-sdk/service/org/client"
	orgsdk "go.mws.cloud/go-sdk/service/org/sdk"

	"cq-source-mws/client"
)

func FolderRoleBindings() *schema.Table {
	return &schema.Table{
		Name:        "mws_resmanager_folder_role_bindings",
		Description: "Who holds which role on every synced folder",
		Resolver:    fetchFolderRoleBindings,
		Transform:   client.TransformResource(&commonmodel.CommonRoleBindingOptionalResponse{}),
		Columns:     []schema.Column{client.OrganizationColumn, client.ParentColumn("folder_id")},
	}
}

func fetchFolderRoleBindings(ctx context.Context, meta schema.ClientMeta, parent *schema.Resource, res chan<- any) error {
	c := meta.(*client.Client)
	folder, err := client.ParentResourceName(parent)
	if err != nil {
		return err
	}
	bindings, err := orgsdk.NewFolderRoleBinding(ctx, c.SDK)
	if err != nil {
		return err
	}

	req := orgclient.ListFolderRoleBindingsRequest{Organization: c.OrganizationName, Folder: folder}
	return client.List(ctx, req, bindings.ListFolderRoleBindings, res, c.Skip(serviceName))
}
