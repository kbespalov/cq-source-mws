package plugin

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/cloudquery/plugin-sdk/v4/message"
	sdkplugin "github.com/cloudquery/plugin-sdk/v4/plugin"
)

// Exercise the real SDK decoders, multiplexers and parent joins without MWS credentials.
func TestSyncInventory(t *testing.T) {
	const (
		org       = "org/organizations/acme"
		folder    = org + "/folders/empty"
		project   = "rm/projects/app"
		users     = "iam/organizations/acme/userFederations/staff"
		workloads = "iam/projects/app/workloadFederations/jobs"
		binding   = `{"role":"iam/roles/reader","subject":{"workloadFederation":{"id":"` + workloads + `","context":{"subject":"build"}}}}`
		route     = `{"applicationLoadBalancers":[{"ref":"alb/projects/app/applicationLoadBalancers/web"}],"hostnames":["example.org"],"rules":[]}`
		backend   = `{"port":80,"endpoint":{},"backendTrafficPolicy":{
			"loadBalancer":{"roundRobin":{}},
			"activeHealthCheck":{"http":{"port":80,"path":"/","expectedStatuses":[200],"expectedResponse":{"text":"ok"}}}
		}}`
	)
	// Each path is requested in its own scope. The folder and its binding
	// are only reachable by following the second page of ListFolders.
	fixtures := map[string]struct{ table, id, spec string }{
		"/org/v1/organizations/acme/folders":                          {"mws_resmanager_folders", folder, "{}"},
		"/org/v1/organizations/acme/folders/empty/folderRoleBindings": {"mws_resmanager_folder_role_bindings", folder + "/folderRoleBindings/r", binding},
		"/org/v1/organizations/acme/organizationRoleBindings":         {"mws_resmanager_organization_role_bindings", org + "/organizationRoleBindings/r", binding},
		"/iam/v1/organizations/acme/userFederations":                  {"mws_iam_user_federations", users, "{}"},
		"/iam/v1/organizations/acme/userFederations/staff/providers":  {"mws_iam_user_federation_providers", users + "/providers/sso", `{"attributeMapping":{}}`},
		"/iam/v1/projects/app/workloadFederations":                    {"mws_iam_workload_federations", workloads, "{}"},
		"/iam/v1/projects/app/workloadFederations/jobs/providers":     {"mws_iam_workload_federation_providers", workloads + "/providers/ci", `{"attributeMapping":{"subject":{"value":"sub"}},"condition":"true"}`},
		"/alb/v1/projects/app/applicationLoadBalancers":               {"mws_alb_load_balancers", "alb/projects/app/applicationLoadBalancers/web", `{"subnets":[],"serviceAccount":{"ref":"iam/projects/app/serviceAccounts/sa"},"endpoints":[],"scale":{"fixed":2}}`},
		"/alb/v1/projects/app/backendGroups":                          {"mws_alb_backend_groups", "alb/projects/app/backendGroups/backend", backend},
		"/alb/v1/projects/app/httpRoutes":                             {"mws_alb_http_routes", "alb/projects/app/httpRoutes/http", route},
		"/alb/v1/projects/app/grpcRoutes":                             {"mws_alb_grpc_routes", "alb/projects/app/grpcRoutes/grpc", route},
		"/alb/v1/projects/app/tlsRoutes":                              {"mws_alb_tls_routes", "alb/projects/app/tlsRoutes/tls", route},
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/endpoint" {
			fmt.Fprintf(w, `[{"id":"rm","address":%[1]q},{"id":"org","address":%[1]q},{"id":"iam","address":%[1]q},{"id":"alb","address":%[1]q}]`, "http://"+r.Host)
			return
		}
		if r.Method != http.MethodGet || r.URL.Query().Get("pageSize") != "1000" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL)
		}
		if r.URL.Path == "/rm/v3/projects" {
			fmt.Fprint(w, `{"items":[{"metadata":{"id":"rm/projects/app"},"spec":{"folder":"org/organizations/acme/folders/main"},"status":{"organization":"organizations/acme"}}]}`)
			return
		}
		f, ok := fixtures[r.URL.Path]
		if !ok {
			t.Errorf("unexpected path: %s", r.URL)
			http.NotFound(w, r)
			return
		}
		if f.table == "mws_resmanager_folders" && r.URL.Query().Get("pageToken") == "" {
			fmt.Fprint(w, `{"items":[{"metadata":{"id":"org/organizations/acme/folders/other"},"spec":{}}],"nextPageToken":"more"}`)
			return
		}
		fmt.Fprintf(w, `{"items":[{"metadata":{"id":%q},"spec":%s}]}`, f.id, f.spec)
	}))
	defer server.Close()
	t.Setenv("MWS_BASE_ENDPOINT", server.URL)
	t.Setenv("MWS_TOKEN", "fixture")
	t.Setenv("MWS_SERVICE_ACCOUNT_AUTHORIZED_KEY_PATH", "")
	ctx := t.Context()
	p := Plugin()
	if err := p.Init(ctx, []byte(`{"folder_ids":["main","empty"]}`), sdkplugin.NewClientOptions{}); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := p.Close(ctx); err != nil {
			t.Error(err)
		}
	}()

	var names []string
	want := make(map[string]string)
	for _, f := range fixtures {
		names = append(names, f.table)
		want[f.table] = f.id
	}
	messages, err := p.SyncAll(ctx, sdkplugin.SyncOptions{Tables: names})
	if err != nil {
		t.Fatal(err)
	}
	for _, msg := range messages {
		switch m := msg.(type) {
		case *message.SyncError:
			t.Errorf("%s: %s", m.TableName, m.Error)
		case *message.SyncInsert:
			rec := m.Record
			defer rec.Release()
			name := m.GetTable().Name
			if rec.NumRows() != 1 || want[name] == "" {
				t.Errorf("unexpected rows for %s: %d", name, rec.NumRows())
				continue
			}
			check := func(col, expected string) {
				idx := rec.Schema().FieldIndices(col)
				if len(idx) != 1 || rec.Column(idx[0]).ValueStr(0) != expected {
					t.Errorf("%s.%s: expected %q", name, col, expected)
				}
			}
			check("id", want[name])
			check("organization_id", org)
			switch name {
			case "mws_resmanager_folder_role_bindings":
				check("folder_id", folder)
				check("spec_subject_workload_federation_id", workloads)
			case "mws_iam_user_federation_providers":
				check("user_federation_id", users)
			case "mws_iam_workload_federation_providers":
				check("workload_federation_id", workloads)
				check("project_id", project)
			case "mws_alb_load_balancers":
				check("project_id", project)
				check("spec_scale_fixed", "2")
			case "mws_alb_backend_groups":
				check("spec_policy_active_health_check_http_expected_response_text", "ok")
				for _, field := range rec.Schema().Fields() {
					if len(field.Name) > 63 {
						t.Errorf("backend group column exceeds 63 bytes: %s", field.Name)
					}
				}
			}
			delete(want, name)
		}
	}
	if len(want) != 0 {
		t.Errorf("missing rows: %v", want)
	}
}
