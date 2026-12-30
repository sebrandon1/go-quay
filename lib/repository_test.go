package lib

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"testing"
)

const (
	testRepoLastCursor = "last"
	testRepoCursor     = "cursor+/="
	testRepoPath       = "/api/v1/repository/testorg/testrepo"
	testTagPath        = "/api/v1/repository/testorg/testrepo/tag/"
)

func TestCreateRepository(t *testing.T) {
	// Mock response
	mockRepo := Repository{
		Namespace:   testNamespace,
		Name:        testRepository,
		Description: testRepoDescription,
		IsPublic:    false,
		Kind:        testKindImage,
	}

	mockResponseJSON := mustMarshal(t, mockRepo)

	// Create test server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verify request method and path
		if r.Method != httpMethodPost {
			t.Errorf("Expected POST request, got %s", r.Method)
		}
		if r.URL.Path != testAPIPathRepository {
			t.Errorf("Expected path %s, got %s", testAPIPathRepository, r.URL.Path)
		}

		// Verify request body
		var req CreateRepositoryRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Errorf("Failed to decode request body: %v", err)
		}

		expectedReq := CreateRepositoryRequest{
			Repository:  testRepository,
			Namespace:   testNamespace,
			Visibility:  "private",
			Description: testRepoDescription,
		}

		if req != expectedReq {
			t.Errorf("Request body mismatch. Expected %+v, got %+v", expectedReq, req)
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		w.Write(mockResponseJSON)
	}))
	defer server.Close()

	// Create client and test
	client, err := NewClientWithURL("test-token", server.URL+"/api/v1")
	if err != nil {
		t.Fatalf("Failed to create client: %v", err)
	}

	repo, err := client.CreateRepository(context.Background(), testNamespace, testRepository, "private", "Test repository")
	if err != nil {
		t.Fatalf("CreateRepository failed: %v", err)
	}

	// Verify response
	if repo.Name != testRepository {
		t.Errorf("Expected repository name 'testrepo', got '%s'", repo.Name)
	}
	if repo.Namespace != testNamespace {
		t.Errorf("Expected namespace 'testorg', got '%s'", repo.Namespace)
	}
}

func TestUpdateRepository(t *testing.T) {
	mockRepo := Repository{
		Namespace:   testNamespace,
		Name:        testRepository,
		Description: updatedDescription,
		IsPublic:    true,
	}

	mockResponseJSON := mustMarshal(t, mockRepo)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != httpMethodPut {
			t.Errorf("Expected PUT request, got %s", r.Method)
		}
		if r.URL.Path != testRepoPath {
			t.Errorf("Expected path /api/v1/repository/testorg/testrepo, got %s", r.URL.Path)
		}

		var req UpdateRepositoryRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Errorf("Failed to decode request body: %v", err)
		}

		if req.Description != updatedDescription {
			t.Errorf("Expected description 'Updated description', got '%s'", req.Description)
		}
		if req.Visibility != "public" {
			t.Errorf("Expected visibility 'public', got '%s'", req.Visibility)
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write(mockResponseJSON)
	}))
	defer server.Close()

	client, err := NewClientWithURL("test-token", server.URL+"/api/v1")
	if err != nil {
		t.Fatalf("Failed to create client: %v", err)
	}

	repo, err := client.UpdateRepository(context.Background(), testNamespace, testRepository, updatedDescription, "public")
	if err != nil {
		t.Fatalf("UpdateRepository failed: %v", err)
	}

	if repo.Description != updatedDescription {
		t.Errorf("Expected description 'Updated description', got '%s'", repo.Description)
	}
}

func TestDeleteRepository(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != httpMethodDelete {
			t.Errorf("Expected DELETE request, got %s", r.Method)
		}
		if r.URL.Path != testRepoPath {
			t.Errorf("Expected path /api/v1/repository/testorg/testrepo, got %s", r.URL.Path)
		}

		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	client, err := NewClientWithURL("test-token", server.URL+"/api/v1")
	if err != nil {
		t.Fatalf("Failed to create client: %v", err)
	}

	err = client.DeleteRepository(context.Background(), testNamespace, testRepository)
	if err != nil {
		t.Fatalf("DeleteRepository failed: %v", err)
	}
}

func TestListRepositories(t *testing.T) {
	mockRepos := RepositoryList{
		Repositories: []OrganizationRepository{
			{Name: testRepository, Namespace: testNamespace, IsPublic: true},
			{Name: "private-repo", Namespace: testNamespace, IsPublic: false},
		},
		HasAdditional: false,
	}
	mockResponseJSON := mustMarshal(t, mockRepos)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != httpMethodGet {
			t.Errorf("Expected GET request, got %s", r.Method)
		}
		expectedPath := testAPIPathRepository
		if r.URL.Path != expectedPath {
			t.Errorf("Expected path %s, got %s", expectedPath, r.URL.Path)
		}
		if r.URL.Query().Get("namespace") != testNamespace {
			t.Errorf("Expected namespace query param '%s', got '%s'", testNamespace, r.URL.Query().Get("namespace"))
		}
		if r.URL.Query().Get("public") != testQueryValueTrue {
			t.Errorf("Expected public=true query param")
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write(mockResponseJSON)
	}))
	defer server.Close()

	client, err := NewClientWithURL("test-token", server.URL+"/api/v1")
	if err != nil {
		t.Fatalf("Failed to create client: %v", err)
	}

	repos, err := client.ListRepositories(context.Background(), testNamespace, true, false, false, 0, 0)
	if err != nil {
		t.Fatalf("ListRepositories returned error: %v", err)
	}

	if len(repos.Repositories) != 2 {
		t.Errorf("Expected 2 repositories, got %d", len(repos.Repositories))
	}
	if repos.Repositories[0].Name != testRepository {
		t.Errorf("Expected repo name %s, got %s", testRepository, repos.Repositories[0].Name)
	}
}

func TestListTags(t *testing.T) {
	mockTags := RepositoryTags{
		Tags: []Tag{
			{Name: "latest", StartTs: 1700000000, IsManifestList: true},
			{Name: "v1.0", StartTs: 1699000000, IsManifestList: false},
		},
		HasAdditional: true,
	}
	mockResponseJSON := mustMarshal(t, mockTags)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != httpMethodGet {
			t.Errorf("Expected GET request, got %s", r.Method)
		}
		expectedPath := "/api/v1/repository/" + testNamespace + "/" + testRepository + "/tag/"
		if r.URL.Path != expectedPath {
			t.Errorf("Expected path %s, got %s", expectedPath, r.URL.Path)
		}
		if r.URL.Query().Get("onlyActiveTags") != testQueryValueTrue {
			t.Error("Expected onlyActiveTags=true query param")
		}
		if r.URL.Query().Get("limit") != "5" {
			t.Errorf("Expected limit=5, got %s", r.URL.Query().Get("limit"))
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write(mockResponseJSON)
	}))
	defer server.Close()

	client, err := NewClientWithURL("test-token", server.URL+"/api/v1")
	if err != nil {
		t.Fatalf("Failed to create client: %v", err)
	}

	tags, err := client.ListTags(context.Background(), testNamespace, testRepository, 5, true)
	if err != nil {
		t.Fatalf("ListTags returned error: %v", err)
	}

	if len(tags.Tags) != 2 {
		t.Errorf("Expected 2 tags, got %d", len(tags.Tags))
	}
	if tags.Tags[0].Name != "latest" {
		t.Errorf("Expected tag name 'latest', got %s", tags.Tags[0].Name)
	}
	if !tags.Tags[0].IsManifestList {
		t.Error("Expected first tag to be a manifest list")
	}
	if !tags.HasAdditional {
		t.Error("Expected HasAdditional to be true")
	}
}

func TestChangeRepositoryVisibility(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != httpMethodPost {
			t.Errorf("Expected POST request, got %s", r.Method)
		}
		expectedPath := "/api/v1/repository/" + testNamespace + "/" + testRepository + "/changevisibility"
		if r.URL.Path != expectedPath {
			t.Errorf("Expected path %s, got %s", expectedPath, r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client, err := NewClientWithURL("test-token", server.URL+"/api/v1")
	if err != nil {
		t.Fatalf("Failed to create client: %v", err)
	}

	err = client.ChangeRepositoryVisibility(context.Background(), testNamespace, testRepository, "public")
	if err != nil {
		t.Fatalf("ChangeRepositoryVisibility returned error: %v", err)
	}
}

func TestGetRepository(t *testing.T) {
	mockRepo := Repository{
		Namespace:   testNamespace,
		Name:        testRepository,
		Description: testRepoDescription,
		IsPublic:    false,
		Kind:        testKindImage,
	}

	mockTags := RepositoryTags{
		Tags: []Tag{
			{Name: testTagNameLatest, ManifestDigest: testDigestSHA256},
			{Name: testTagNameV1, ManifestDigest: "sha256:def456"},
		},
		Page:          1,
		HasAdditional: false,
	}

	mockRepoJSON := mustMarshal(t, mockRepo)
	mockTagsJSON := mustMarshal(t, mockTags)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != httpMethodGet {
			t.Errorf("Expected GET request, got %s", r.Method)
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		// Return different responses based on the path
		switch r.URL.Path {
		case testRepoPath:
			w.Write(mockRepoJSON)
		case testTagPath:
			w.Write(mockTagsJSON)
		default:
			t.Errorf("Unexpected path: %s", r.URL.Path)
		}
	}))
	defer server.Close()

	// Override base URL since GetRepository uses hardcoded URL

	client, err := NewClientWithURL("test-token", server.URL+"/api/v1")
	if err != nil {
		t.Fatalf("Failed to create client: %v", err)
	}

	repoWithTags, err := client.GetRepository(context.Background(), testNamespace, testRepository)
	if err != nil {
		t.Fatalf("GetRepository failed: %v", err)
	}

	if repoWithTags.Name != testRepository {
		t.Errorf("Expected repository name 'testrepo', got '%s'", repoWithTags.Name)
	}
	if repoWithTags.Namespace != testNamespace {
		t.Errorf("Expected namespace 'testorg', got '%s'", repoWithTags.Namespace)
	}
	if len(repoWithTags.Tags.Tags) != 2 {
		t.Errorf("Expected 2 tags, got %d", len(repoWithTags.Tags.Tags))
	}
}

func TestRepositoryHTTPErrors(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	client, err := NewClientWithURL("test-token", server.URL+"/api/v1")
	if err != nil {
		t.Fatalf("Failed to create client: %v", err)
	}

	_, err = client.GetRepository(context.Background(), testNamespace, testRepository)
	if err == nil {
		t.Error("Expected error from GetRepository, got nil")
	}

	_, err = client.CreateRepository(context.Background(), testNamespace, testRepository, "public", testRepoDescription)
	if err == nil {
		t.Error("Expected error from CreateRepository, got nil")
	}

	_, err = client.UpdateRepository(context.Background(), testNamespace, testRepository, updatedDescription, "private")
	if err == nil {
		t.Error("Expected error from UpdateRepository, got nil")
	}

	err = client.DeleteRepository(context.Background(), testNamespace, testRepository)
	if err == nil {
		t.Error("Expected error from DeleteRepository, got nil")
	}

	_, err = client.ListRepositories(context.Background(), testNamespace, false, false, false, 1, 10)
	if err == nil {
		t.Error("Expected error from ListRepositories, got nil")
	}

	err = client.ChangeRepositoryVisibility(context.Background(), testNamespace, testRepository, "public")
	if err == nil {
		t.Error("Expected error from ChangeRepositoryVisibility, got nil")
	}
}

func repositoryCursorClient(t *testing.T) *Client {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Has("page") || q.Has("limit") || q.Get("namespace") != testNamespace ||
			q.Get("public") != testQueryValueTrue || q.Get("starred") != testQueryValueTrue || q.Get("popularity") != testQueryValueTrue {
			t.Errorf("unexpected query: %v", q)
		}
		var list RepositoryList
		switch q.Get("next_page") {
		case "":
			if q.Has("next_page") {
				t.Error("first request should omit next_page")
			}
			list.Repositories = []OrganizationRepository{{Name: "a"}, {Name: "b"}, {Name: "c"}}
			list.NextPage = testRepoCursor
		case testRepoCursor:
			list.Repositories = []OrganizationRepository{{Name: "d"}, {Name: "e"}}
			list.NextPage = testRepoLastCursor
		case testRepoLastCursor:
			list.Repositories = []OrganizationRepository{{Name: "f"}}
		default:
			t.Errorf("unexpected cursor: %v", q)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write(mustMarshal(t, list))
	}))
	t.Cleanup(server.Close)
	client, err := NewClientWithURL(testTokenValue, server.URL+"/api/v1")
	if err != nil {
		t.Fatal(err)
	}
	return client
}

func TestListAllRepositories(t *testing.T) {
	client := repositoryCursorClient(t)
	repos, err := client.ListAllRepositories(context.Background(), testNamespace, true, true, true)
	if err != nil {
		t.Fatal(err)
	}
	var names string
	for _, repo := range repos {
		names += repo.Name
	}
	if names != "abcdef" {
		t.Errorf("repositories = %q, want abcdef", names)
	}
}

func TestListRepositoriesPagination(t *testing.T) {
	client := repositoryCursorClient(t)
	for _, tc := range []struct {
		page, limit int
		names       string
		more        bool
		cursor      string
	}{
		{0, 0, "abc", true, testRepoCursor},
		{2, 0, "de", true, testRepoLastCursor},
		{3, 0, "f", false, ""},
		{4, 0, "", false, ""},
		{1, 2, "ab", true, ""},
		{1, 3, "abc", true, ""},
		{2, 2, "cd", true, ""},
		{3, 2, "ef", false, ""},
		{2, 4, "ef", false, ""},
		{3, 4, "", false, ""},
	} {
		list, err := client.ListRepositories(context.Background(), testNamespace, true, true, true, tc.page, tc.limit)
		if err != nil {
			t.Fatal(err)
		}
		var names string
		for _, repo := range list.Repositories {
			names += repo.Name
		}
		if names != tc.names || list.HasAdditional != tc.more || list.NextPage != tc.cursor {
			t.Errorf("page %d limit %d: got (%q, %t, %q), want (%q, %t, %q)", tc.page, tc.limit, names, list.HasAdditional, list.NextPage, tc.names, tc.more, tc.cursor)
		}
	}
}

func TestListRepositoriesInvalidPagination(t *testing.T) {
	client := repositoryCursorClient(t)
	for _, tc := range []struct{ page, limit int }{{-1, 0}, {1, -1}, {math.MaxInt, 2}} {
		if _, err := client.ListRepositories(context.Background(), testNamespace, true, true, true, tc.page, tc.limit); err == nil {
			t.Errorf("expected error for page %d limit %d", tc.page, tc.limit)
		}
	}
}

func TestListAllTags(t *testing.T) {
	page := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		page++
		hasMore := page < 2
		tags := RepositoryTags{
			Tags:          []Tag{{Name: fmt.Sprintf("v%d", page)}},
			Page:          page,
			HasAdditional: hasMore,
		}
		data := mustMarshal(t, tags)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write(data)
	}))
	defer server.Close()

	client, err := NewClientWithURL(testTokenValue, server.URL+"/api/v1")
	if err != nil {
		t.Fatalf("Failed to create client: %v", err)
	}

	tags, err := client.ListAllTags(context.Background(), testNamespace, testRepository, true)
	if err != nil {
		t.Fatalf("ListAllTags returned error: %v", err)
	}

	if len(tags) != 2 {
		t.Errorf("Expected 2 tags across 2 pages, got %d", len(tags))
	}
}

const (
	testInvalidVisibility = "internal"
	testVisibilityError   = "visibility must be public or private"
)

func TestValidateVisibility(t *testing.T) {
	tests := []struct {
		name       string
		visibility string
		wantErr    bool
	}{
		{name: "public", visibility: VisibilityPublic},
		{name: "private", visibility: VisibilityPrivate},
		{name: "invalid value", visibility: testInvalidVisibility, wantErr: true},
		{name: "missing value", visibility: "", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateVisibility(tt.visibility)
			if tt.wantErr {
				if err == nil || err.Error() != testVisibilityError {
					t.Fatalf("ValidateVisibility(%q) = %v, want %q", tt.visibility, err, testVisibilityError)
				}
				return
			}
			if err != nil {
				t.Fatalf("ValidateVisibility(%q) returned error: %v", tt.visibility, err)
			}
		})
	}
}

func TestRepositoryMethodsAcceptValidVisibility(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte("{}"))
	}))
	defer server.Close()

	client, err := NewClientWithURL(testTokenValue, server.URL+"/api/v1")
	if err != nil {
		t.Fatalf("Failed to create client: %v", err)
	}

	ctx := context.Background()
	for _, visibility := range []string{VisibilityPublic, VisibilityPrivate} {
		t.Run("create "+visibility, func(t *testing.T) {
			if _, err := client.CreateRepository(ctx, testNamespace, testRepository, visibility, testRepoDescription); err != nil {
				t.Fatalf("CreateRepository(%q) returned error: %v", visibility, err)
			}
		})
		t.Run("update "+visibility, func(t *testing.T) {
			if _, err := client.UpdateRepository(ctx, testNamespace, testRepository, "", visibility); err != nil {
				t.Fatalf("UpdateRepository(%q) returned error: %v", visibility, err)
			}
		})
		t.Run("change "+visibility, func(t *testing.T) {
			if err := client.ChangeRepositoryVisibility(ctx, testNamespace, testRepository, visibility); err != nil {
				t.Fatalf("ChangeRepositoryVisibility(%q) returned error: %v", visibility, err)
			}
		})
	}
}

func TestRepositoryMethodsRejectInvalidVisibility(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Error("invalid visibility should be rejected before any request")
	}))
	defer server.Close()

	client, err := NewClientWithURL(testTokenValue, server.URL+"/api/v1")
	if err != nil {
		t.Fatalf("Failed to create client: %v", err)
	}

	ctx := context.Background()
	tests := []struct {
		name string
		call func() error
	}{
		{name: "CreateRepository", call: func() error {
			_, err := client.CreateRepository(ctx, testNamespace, testRepository, testInvalidVisibility, testRepoDescription)
			return err
		}},
		{name: "UpdateRepository", call: func() error {
			_, err := client.UpdateRepository(ctx, testNamespace, testRepository, "", testInvalidVisibility)
			return err
		}},
		{name: "ChangeRepositoryVisibility", call: func() error {
			return client.ChangeRepositoryVisibility(ctx, testNamespace, testRepository, testInvalidVisibility)
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.call()
			if err == nil || err.Error() != testVisibilityError {
				t.Fatalf("%s error = %v, want %q", tt.name, err, testVisibilityError)
			}
		})
	}
}
