package cmd

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/sebrandon1/go-quay/lib"
)

const (
	testAllParam = "all"
	testAllFlag  = "--" + testAllParam
	testAllFirst = "first-page-item"
	testAllLast  = "last-page-item"
)

// resetAllFlags clears --all and the flags it conflicts with on both spellings
// of the list commands, before and after a test.
func resetAllFlags(t *testing.T) {
	t.Helper()
	resetRepositoryFlags(t)
	resetTagFlags(t)
	reset := func() {
		repoAll, tagAll = false, false
		resetCommandFlagChanges(repoListCmd)
		resetCommandFlagChanges(tagListCmd)
		resetCommandFlagChanges(subcommand(listCmd, cmdRepository))
		resetCommandFlagChanges(subcommand(listCmd, cmdTag))
	}
	reset()
	t.Cleanup(reset)
}

func TestListAllFetchesEveryPage(t *testing.T) {
	const tagPath = repositoryPath + "/" + testNamespace + "/" + testRepository + "/tag/"
	repoArgs := []string{"-n", testNamespace}
	tagArgs := []string{"-n", testNamespace, "-r", testRepository}
	for _, tc := range []struct {
		name string
		path string
		args []string
	}{
		{"list repository", repositoryPath, append([]string{cmdList, cmdRepository}, repoArgs...)},
		{"get repository list", repositoryPath, append([]string{cmdGet, cmdRepository, subcmdList}, repoArgs...)},
		{"list tag", tagPath, append([]string{cmdList, cmdTag}, tagArgs...)},
		{"get tag list", tagPath, append([]string{cmdGet, cmdTag, subcmdList}, tagArgs...)},
	} {
		for _, format := range []string{outputJSON, outputTable} {
			t.Run(tc.name+" "+format, func(t *testing.T) {
				resetAllFlags(t)
				resetRootFlags(t)
				requests := 0
				server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if r.URL.Path != tc.path {
						// The repository table also looks up each repository's tags.
						writeJSON(t, w, lib.RepositoryTags{})
						return
					}
					requests++
					q := r.URL.Query()
					if tc.path == tagPath {
						if q.Get(testSearchPageParam) == "1" {
							writeJSON(t, w, lib.RepositoryTags{Tags: []lib.Tag{{Name: testAllFirst}}, HasAdditional: true})
							return
						}
						writeJSON(t, w, lib.RepositoryTags{Tags: []lib.Tag{{Name: testAllLast}}})
						return
					}
					if q.Get("next_page") == "" {
						writeJSON(t, w, lib.RepositoryList{Repositories: []lib.OrganizationRepository{{Name: testAllFirst}}, NextPage: testRepoCursor})
						return
					}
					writeJSON(t, w, lib.RepositoryList{Repositories: []lib.OrganizationRepository{{Name: testAllLast}}})
				}))
				defer server.Close()

				rootCmd.SetArgs(append(append([]string{}, tc.args...), testAllFlag, "-O", format, testTokenFlag, testTokenValue, testQuayURLFlag, server.URL))
				var err error
				output := captureStdout(t, func() { err = rootCmd.Execute() })
				if err != nil {
					t.Fatal(err)
				}
				if !strings.Contains(output, testAllFirst) || !strings.Contains(output, testAllLast) {
					t.Errorf("output is missing a page: %s", output)
				}
				if strings.Contains(output, "next_page") || strings.Contains(output, "has_additional") {
					t.Errorf("complete listing still advertises more pages: %s", output)
				}
				if requests != 2 {
					t.Errorf("list requests = %d, want 2", requests)
				}
			})
		}
	}
}

func TestListAllRejectsPaginationFlags(t *testing.T) {
	for _, tc := range []struct {
		resource string
		flag     string
		value    string
	}{
		{cmdRepository, testSearchPageParam, "1"},
		{cmdRepository, testLimitParam, "5"},
		{cmdRepository, testRepoCursorParam, testRepoCursor},
		{cmdTag, testSearchPageParam, "1"},
		{cmdTag, testLimitParam, "5"},
	} {
		t.Run(tc.resource+" "+tc.flag, func(t *testing.T) {
			resetAllFlags(t)
			args := []string{cmdList, tc.resource, "-n", testNamespace, testAllFlag, "--" + tc.flag, tc.value, testTokenFlag, testTokenValue, testQuayURLFlag, testUnreachableURL}
			if tc.resource == cmdTag {
				args = append(args, "-r", testRepository)
			}
			_, err := executeCapturingAll(t, args)
			if err == nil || !strings.Contains(err.Error(), "["+testAllParam+" "+tc.flag+"]") {
				t.Errorf("error = %v, want a conflict between --all and --%s", err, tc.flag)
			}
		})
	}
}
