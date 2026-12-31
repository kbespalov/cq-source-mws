package client

import "testing"

func TestLastSegment(t *testing.T) {
	for _, tc := range []struct {
		path, want string
	}{
		{"rm/projects/my-project", "my-project"},
		{"my-project", "my-project"},
		{"org/organizations/my-org/folders/my-folder", "my-folder"},
		{"", ""},
	} {
		if got := lastSegment(tc.path); got != tc.want {
			t.Errorf("lastSegment(%q) = %q, want %q", tc.path, got, tc.want)
		}
	}
}

func TestKeepMatchesFullPathOrName(t *testing.T) {
	p := Project{
		ID:           "rm/projects/my-project",
		Name:         "my-project",
		Folder:       "org/organizations/my-org/folders/my-folder",
		Organization: "org/organizations/my-org",
	}

	if !keep(p, nil, nil, nil) {
		t.Fatal("empty filters must keep every project")
	}
	if !keep(p, []string{"my-org"}, nil, nil) {
		t.Fatal("organization name should match")
	}
	if !keep(p, []string{"org/organizations/my-org"}, nil, nil) {
		t.Fatal("organization path should match")
	}
	if keep(p, []string{"other"}, nil, nil) {
		t.Fatal("a different organization must drop the project")
	}
	if !keep(p, nil, nil, []string{"my-project"}) {
		t.Fatal("project name should match")
	}
	if keep(p, nil, nil, []string{"other"}) {
		t.Fatal("a different project must be dropped")
	}
}

func TestUniqueBySkipsEmptyAndDuplicates(t *testing.T) {
	projects := []Project{
		{ID: "rm/projects/a", Folder: "org/organizations/o/folders/f", Organization: "org/organizations/o"},
		{ID: "rm/projects/b", Folder: "org/organizations/o/folders/f", Organization: "org/organizations/o"},
		{ID: "rm/projects/c", Folder: "", Organization: ""},
	}

	h := &ResourceHierarchy{projects: projects}
	if got := h.Organizations(); len(got) != 1 || got[0] != "org/organizations/o" {
		t.Errorf("Organizations() = %v", got)
	}
	if got := h.Folders(); len(got) != 1 || got[0] != "org/organizations/o/folders/f" {
		t.Errorf("Folders() = %v", got)
	}
	if got := h.OrganizationRows(); len(got) != 1 || got[0].ID != "rm/projects/a" {
		t.Errorf("OrganizationRows() kept the wrong first row: %+v", got)
	}
}

func TestFolderInventoryFilters(t *testing.T) {
	const (
		org   = "org/organizations/one"
		main  = org + "/folders/main"
		empty = org + "/folders/empty"
	)
	projects := []Project{
		{ID: "rm/projects/a", Organization: org, Folder: main},
		{ID: "rm/projects/b", Organization: org, Folder: org + "/folders/other"},
		{ID: "rm/projects/c", Organization: "org/organizations/two", Folder: "org/organizations/two/folders/main"},
	}
	for _, tc := range []struct {
		name                string
		folders, projects   []string
		wantMain, wantEmpty bool
	}{
		{"all folders", nil, nil, true, true},
		{"empty folder by name", []string{"empty"}, nil, false, true},
		{"empty folder by path", []string{empty}, nil, false, true},
		{"project only", nil, []string{"a"}, true, false},
		{"intersection", []string{main, empty}, []string{"a"}, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := filterHierarchy(projects, []string{"one"}, tc.folders, tc.projects)
			clients := FolderOrganizationMultiplex()(&Client{hierarchy: h})
			if len(clients) != 1 || clients[0].(*Client).OrganizationID != org {
				t.Fatalf("unexpected folder scopes: %v", clients)
			}
			if h.IncludesFolder(main) != tc.wantMain || h.IncludesFolder(empty) != tc.wantEmpty || h.IncludesFolder("") {
				t.Errorf("unexpected folder selection: main=%t empty=%t", h.IncludesFolder(main), h.IncludesFolder(empty))
			}
		})
	}
	h := filterHierarchy(projects, nil, []string{empty}, []string{"a"})
	if len(h.folderOrganizations) != 0 || h.IncludesFolder(empty) {
		t.Error("incompatible project and folder filters should select nothing")
	}
}
