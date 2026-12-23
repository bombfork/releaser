package github_test

import (
	"context"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	gh "github.com/google/go-github/v94/github"
	"github.com/migueleliasweb/go-github-mock/src/mock"

	releasergh "github.com/bombfork/releaser/internal/github"
)

func TestGetReleaseByTag_Happy(t *testing.T) {
	httpClient := mock.NewMockedHTTPClient(
		mock.WithRequestMatch(
			mock.GetReposReleasesTagsByOwnerByRepoByTag,
			gh.RepositoryRelease{
				ID:      int64(42),
				TagName: "v1.0.0",
				Name:    new("Release 1.0.0"),
				Body:    new("notes"),
			},
		),
	)
	c := releasergh.NewClient(httpClient)
	r, err := c.GetReleaseByTag(context.Background(), "owner", "repo", "v1.0.0")
	if err != nil {
		t.Fatalf("GetReleaseByTag: %v", err)
	}
	if r.ID != 42 || r.Tag != "v1.0.0" || r.Name != "Release 1.0.0" || r.Body != "notes" {
		t.Errorf("got %+v", r)
	}
}

func TestGetReleaseByTag_NotFoundReturnsSentinel(t *testing.T) {
	httpClient := mock.NewMockedHTTPClient(
		mock.WithRequestMatchHandler(
			mock.GetReposReleasesTagsByOwnerByRepoByTag,
			http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				mock.WriteError(w, http.StatusNotFound, "release not found")
			}),
		),
	)
	c := releasergh.NewClient(httpClient)
	_, err := c.GetReleaseByTag(context.Background(), "owner", "repo", "v1.0.0")
	if !errors.Is(err, releasergh.ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestGetLatestRelease_Happy(t *testing.T) {
	httpClient := mock.NewMockedHTTPClient(
		mock.WithRequestMatch(
			mock.GetReposReleasesLatestByOwnerByRepo,
			gh.RepositoryRelease{
				ID:      int64(7),
				TagName: "v0.14.1",
			},
		),
	)
	c := releasergh.NewClient(httpClient)
	r, err := c.GetLatestRelease(context.Background(), "owner", "repo")
	if err != nil {
		t.Fatalf("GetLatestRelease: %v", err)
	}
	if r.ID != 7 || r.Tag != "v0.14.1" {
		t.Errorf("got %+v", r)
	}
}

func TestGetLatestRelease_NotFoundReturnsSentinel(t *testing.T) {
	httpClient := mock.NewMockedHTTPClient(
		mock.WithRequestMatchHandler(
			mock.GetReposReleasesLatestByOwnerByRepo,
			http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				mock.WriteError(w, http.StatusNotFound, "no releases")
			}),
		),
	)
	c := releasergh.NewClient(httpClient)
	_, err := c.GetLatestRelease(context.Background(), "owner", "repo")
	if !errors.Is(err, releasergh.ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestCreateRelease_Happy(t *testing.T) {
	httpClient := mock.NewMockedHTTPClient(
		mock.WithRequestMatch(
			mock.PostReposReleasesByOwnerByRepo,
			gh.RepositoryRelease{
				ID:      int64(99),
				TagName: "v0.2.0",
				Name:    new("Release 0.2.0"),
			},
		),
	)
	c := releasergh.NewClient(httpClient)
	r, err := c.CreateRelease(context.Background(), "owner", "repo", releasergh.ReleaseInput{
		Tag:             "v0.2.0",
		Name:            "Release 0.2.0",
		Body:            "notes",
		TargetCommitish: "main",
	})
	if err != nil {
		t.Fatalf("CreateRelease: %v", err)
	}
	if r.ID != 99 || r.Tag != "v0.2.0" {
		t.Errorf("got %+v", r)
	}
}

func TestResolveRefToSHA_Happy(t *testing.T) {
	httpClient := mock.NewMockedHTTPClient(
		mock.WithRequestMatch(
			mock.GetReposCommitsByOwnerByRepoByRef,
			gh.RepositoryCommit{SHA: new("0123456789abcdef0123456789abcdef01234567")},
		),
	)
	c := releasergh.NewClient(httpClient)
	sha, err := c.ResolveRefToSHA(context.Background(), "owner", "repo", "v1.0.0")
	if err != nil {
		t.Fatalf("ResolveRefToSHA: %v", err)
	}
	if sha != "0123456789abcdef0123456789abcdef01234567" {
		t.Errorf("got %q", sha)
	}
}

func TestResolveRefToSHA_NotFoundReturnsSentinel(t *testing.T) {
	httpClient := mock.NewMockedHTTPClient(
		mock.WithRequestMatchHandler(
			mock.GetReposCommitsByOwnerByRepoByRef,
			http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				mock.WriteError(w, http.StatusNotFound, "no such ref")
			}),
		),
	)
	c := releasergh.NewClient(httpClient)
	_, err := c.ResolveRefToSHA(context.Background(), "owner", "repo", "v9.9.9")
	if !errors.Is(err, releasergh.ErrNotFound) {
		t.Errorf("got %v, want ErrNotFound", err)
	}
}

func TestListTagNames_Happy(t *testing.T) {
	httpClient := mock.NewMockedHTTPClient(
		mock.WithRequestMatch(
			mock.GetReposTagsByOwnerByRepo,
			[]gh.RepositoryTag{
				{Name: new("v1.2.0")},
				{Name: new("v1.1.0")},
				{Name: new("v1.0.0")},
			},
		),
	)
	c := releasergh.NewClient(httpClient)
	names, err := c.ListTagNames(context.Background(), "owner", "repo")
	if err != nil {
		t.Fatalf("ListTagNames: %v", err)
	}
	if len(names) != 3 || names[0] != "v1.2.0" || names[2] != "v1.0.0" {
		t.Errorf("got %v", names)
	}
}

func TestListReleaseAssets_Happy(t *testing.T) {
	httpClient := mock.NewMockedHTTPClient(
		mock.WithRequestMatch(
			mock.GetReposReleasesAssetsByOwnerByRepoByReleaseId,
			[]gh.ReleaseAsset{
				{ID: new(int64(1)), Name: new("a.tar.gz"), Size: new(1024)},
				{ID: new(int64(2)), Name: new("b.tar.gz"), Size: new(2048)},
			},
		),
	)
	c := releasergh.NewClient(httpClient)
	assets, err := c.ListReleaseAssets(context.Background(), "owner", "repo", 42)
	if err != nil {
		t.Fatalf("ListReleaseAssets: %v", err)
	}
	if len(assets) != 2 {
		t.Fatalf("got %d assets, want 2", len(assets))
	}
	if assets[0].Name != "a.tar.gz" || assets[1].Name != "b.tar.gz" {
		t.Errorf("got %+v", assets)
	}
}

func TestUploadReleaseAsset_Happy(t *testing.T) {
	tmp := t.TempDir()
	src := filepath.Join(tmp, "release.tar.gz")
	if err := os.WriteFile(src, []byte("payload"), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}

	httpClient := mock.NewMockedHTTPClient(
		mock.WithRequestMatch(
			mock.PostReposReleasesAssetsByOwnerByRepoByReleaseId,
			gh.ReleaseAsset{
				ID:   new(int64(7)),
				Name: new("release.tar.gz"),
				Size: new(7),
			},
		),
	)
	c := releasergh.NewClient(httpClient)
	a, err := c.UploadReleaseAsset(context.Background(), "owner", "repo", 42, "release.tar.gz", src)
	if err != nil {
		t.Fatalf("UploadReleaseAsset: %v", err)
	}
	if a.ID != 7 || a.Name != "release.tar.gz" {
		t.Errorf("got %+v", a)
	}
}

func TestGetPRByHead_Happy(t *testing.T) {
	httpClient := mock.NewMockedHTTPClient(
		mock.WithRequestMatch(
			mock.GetReposPullsByOwnerByRepo,
			[]gh.PullRequest{
				{
					Number: new(12),
					Title:  new("Release 0.2.0"),
					State:  new("open"),
					Head:   &gh.PullRequestBranch{Ref: new("releaser/pending-release")},
					Base:   &gh.PullRequestBranch{Ref: new("main")},
				},
			},
		),
	)
	c := releasergh.NewClient(httpClient)
	pr, err := c.GetPRByHead(context.Background(), "owner", "repo", "releaser/pending-release")
	if err != nil {
		t.Fatalf("GetPRByHead: %v", err)
	}
	if pr.Number != 12 || pr.HeadRef != "releaser/pending-release" || pr.BaseRef != "main" {
		t.Errorf("got %+v", pr)
	}
}

func TestGetPRByHead_EmptyListReturnsNotFound(t *testing.T) {
	httpClient := mock.NewMockedHTTPClient(
		mock.WithRequestMatch(
			mock.GetReposPullsByOwnerByRepo,
			[]gh.PullRequest{},
		),
	)
	c := releasergh.NewClient(httpClient)
	_, err := c.GetPRByHead(context.Background(), "owner", "repo", "releaser/pending-release")
	if !errors.Is(err, releasergh.ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestCreatePR_Happy(t *testing.T) {
	httpClient := mock.NewMockedHTTPClient(
		mock.WithRequestMatch(
			mock.PostReposPullsByOwnerByRepo,
			gh.PullRequest{
				Number: new(7),
				Title:  new("Release 0.2.0"),
				State:  new("open"),
				Head:   &gh.PullRequestBranch{Ref: new("releaser/pending-release")},
				Base:   &gh.PullRequestBranch{Ref: new("main")},
			},
		),
	)
	c := releasergh.NewClient(httpClient)
	pr, err := c.CreatePR(context.Background(), "owner", "repo", releasergh.PRInput{
		Title: "Release 0.2.0",
		Body:  "notes",
		Head:  "releaser/pending-release",
		Base:  "main",
	})
	if err != nil {
		t.Fatalf("CreatePR: %v", err)
	}
	if pr.Number != 7 {
		t.Errorf("got %+v", pr)
	}
}

func TestGetRepo_ReturnsDefaultBranch(t *testing.T) {
	httpClient := mock.NewMockedHTTPClient(
		mock.WithRequestMatch(
			mock.GetReposByOwnerByRepo,
			gh.Repository{
				DefaultBranch: new("trunk"),
			},
		),
	)
	c := releasergh.NewClient(httpClient)
	r, err := c.GetRepo(context.Background(), "owner", "repo")
	if err != nil {
		t.Fatalf("GetRepo: %v", err)
	}
	if r.DefaultBranch != "trunk" {
		t.Errorf("DefaultBranch = %q, want %q", r.DefaultBranch, "trunk")
	}
}

func TestGetRepo_NotFoundReturnsSentinel(t *testing.T) {
	httpClient := mock.NewMockedHTTPClient(
		mock.WithRequestMatchHandler(
			mock.GetReposByOwnerByRepo,
			http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				mock.WriteError(w, http.StatusNotFound, "not found")
			}),
		),
	)
	c := releasergh.NewClient(httpClient)
	_, err := c.GetRepo(context.Background(), "owner", "repo")
	if !errors.Is(err, releasergh.ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestUpdatePR_TitleAndBody(t *testing.T) {
	httpClient := mock.NewMockedHTTPClient(
		mock.WithRequestMatch(
			mock.PatchReposPullsByOwnerByRepoByPullNumber,
			gh.PullRequest{
				Number: new(7),
				Title:  new("Release 0.3.0"),
				Body:   new("updated notes"),
			},
		),
	)
	c := releasergh.NewClient(httpClient)
	newTitle := "Release 0.3.0"
	newBody := "updated notes"
	pr, err := c.UpdatePR(context.Background(), "owner", "repo", 7, releasergh.PRUpdate{
		Title: &newTitle,
		Body:  &newBody,
	})
	if err != nil {
		t.Fatalf("UpdatePR: %v", err)
	}
	if pr.Title != newTitle || pr.Body != newBody {
		t.Errorf("got %+v", pr)
	}
}
