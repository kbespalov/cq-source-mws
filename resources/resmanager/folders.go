package resmanager

import (
	"context"

	"github.com/cloudquery/plugin-sdk/v4/schema"
	"go.mws.cloud/go-sdk/mws/page"
	orgclient "go.mws.cloud/go-sdk/service/org/client"
	orgmodel "go.mws.cloud/go-sdk/service/org/model"
	orgsdk "go.mws.cloud/go-sdk/service/org/sdk"

	"cq-source-mws/client"
)

func Folders() *schema.Table {
	return &schema.Table{
		Name:        "mws_resmanager_folders",
		Description: "Folders of each discovered organization, including empty folders",
		Resolver:    fetchFolders,
		Multiplex:   client.FolderOrganizationMultiplex(),
		Transform:   client.TransformResource(&orgmodel.FolderResponse{}),
		Columns:     []schema.Column{client.OrganizationColumn},
		Relations:   []*schema.Table{FolderRoleBindings()},
	}
}

func fetchFolders(ctx context.Context, meta schema.ClientMeta, _ *schema.Resource, res chan<- any) error {
	c := meta.(*client.Client)
	folders, err := orgsdk.NewFolder(ctx, c.SDK)
	if err != nil {
		return err
	}

	req := orgclient.ListFoldersRequest{Organization: c.OrganizationName}
	pager := page.NewPager(client.WithPageSize(req), folders.ListFolders)
	skip := c.Skip(serviceName)
	for folder, err := range pager.All(ctx) {
		if err != nil {
			if skip(err) {
				return nil
			}
			return err
		}
		if c.Hierarchy().IncludesFolder(folder.GetMetadata().GetId().ID()) {
			res <- folder
		}
	}
	return nil
}
