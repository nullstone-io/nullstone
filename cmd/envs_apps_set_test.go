package cmd

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/nullstone-io/go-api-client.v0"
	"gopkg.in/nullstone-io/go-api-client.v0/types"
)

// envAppsServer is a Nullstone API for `envs apps set` tests: one stack (primary), one preview env
// (preview-7) and three apps, two of them from acme/shop.
//
// The env follows a trigger per repository (gitops configs) and its apps are turned on and off (automations).
type envAppsServer struct {
	// what the command wrote
	putGitopsConfigs []byte
	putAutomations   []byte
}

func (s *envAppsServer) start(t *testing.T) api.Config {
	t.Helper()
	send := func(w http.ResponseWriter, body any) {
		w.Header().Set("Content-Type", "application/json")
		require.NoError(t, json.NewEncoder(w).Encode(body))
	}
	app := func(id int64, name, repo string) types.Application {
		return types.Application{Block: types.Block{
			IdModel: types.IdModel{Id: id}, OrgName: "acme", StackId: 1, Name: name,
			Repo: repo, RepoUrl: "https://github.com/" + repo,
		}}
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/orgs/acme/stacks", func(w http.ResponseWriter, r *http.Request) {
		send(w, []types.Stack{{IdModel: types.IdModel{Id: 1}, OrgName: "acme", Name: "primary"}})
	})
	mux.HandleFunc("/orgs/acme/stacks/1/envs", func(w http.ResponseWriter, r *http.Request) {
		send(w, []types.Environment{{IdModel: types.IdModel{Id: 7}, OrgName: "acme", StackId: 1, Name: "preview-7", Type: types.EnvTypePreview}})
	})
	mux.HandleFunc("/orgs/acme/stacks/1/apps", func(w http.ResponseWriter, r *http.Request) {
		send(w, []types.Application{app(12, "worker", "acme/shop"), app(11, "api", "acme/shop"), app(13, "web", "acme/site")})
	})
	mux.HandleFunc("/orgs/acme/stacks/1/envs/7/gitops_configs", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPut {
			s.putGitopsConfigs, _ = io.ReadAll(r.Body)
			send(w, []types.GitopsConnectionConfig{{GitopsConnectionId: 3, EnvId: 7}})
			return
		}
		send(w, []types.GitopsConnectionConfig{})
	})
	mux.HandleFunc("/orgs/acme/stacks/1/envs/7/automations", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPut {
			s.putAutomations, _ = io.ReadAll(r.Body)
		}
		send(w, []types.WorkspaceAutomation{{BlockId: 11, EnvId: 7, IsEnabled: true, AutoDeploy: true}})
	})

	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	return api.Config{BaseAddress: server.URL, OrgName: "acme"}
}

// run runs `envs apps set --stack=primary --env=preview-7` with the update and returns stdout and stderr
func (s *envAppsServer) run(t *testing.T, update envAppsUpdate) (string, string, error) {
	t.Helper()
	require.NoError(t, update.Validate(), "the flags of the test are not a valid invocation")
	cfg := s.start(t)
	var stdout, stderr bytes.Buffer
	err := setEnvApps(context.Background(), cfg, "primary", "preview-7", update, &stdout, &stderr)
	return stdout.String(), stderr.String(), err
}

// A CI script that points a preview environment at a branch runs
//
//	nullstone envs apps set --stack=<stack> --env=<env> --repo=<owner/name> --branch=<branch>
//
// Scripts read its output: the names of the apps it applied to on stdout, what it did on stderr.
func TestSetEnvApps_FollowBranchOfRepo(t *testing.T) {
	wantStdout := "api\nworker\n"
	wantStderr := "environment \"preview-7\" now follows branch feature-x of \"acme/shop\"\n"

	t.Run("sets the trigger of the repo", func(t *testing.T) {
		server := &envAppsServer{}

		stdout, stderr, err := server.run(t, envAppsUpdate{Repo: "acme/shop", BranchName: strPtr("feature-x")})

		require.NoError(t, err)
		assert.Equal(t, wantStdout, stdout)
		assert.Equal(t, wantStderr, stderr)
		var triggers []api.SetEnvGitopsTriggerInput
		require.NoError(t, json.Unmarshal(server.putGitopsConfigs, &triggers), "the trigger of the repo was not written")
		require.Len(t, triggers, 1)
		assert.Equal(t, "https://github.com/acme/shop", triggers[0].RepoUrl)
		assert.Equal(t, "feature-x", triggers[0].GitBranch)
		assert.Nil(t, triggers[0].PullRequestId)
		assert.Nil(t, server.putAutomations, "following a branch does not turn apps on or off")
	})

	t.Run("repo is matched without regard to case", func(t *testing.T) {
		server := &envAppsServer{}

		stdout, _, err := server.run(t, envAppsUpdate{Repo: "Acme/Shop", BranchName: strPtr("feature-x")})

		require.NoError(t, err)
		assert.Equal(t, wantStdout, stdout)
	})
}

func TestSetEnvApps_FollowPullRequestOfRepo(t *testing.T) {
	server := &envAppsServer{}

	stdout, stderr, err := server.run(t, envAppsUpdate{Repo: "acme/site", PullRequestId: i64Ptr(9)})

	require.NoError(t, err)
	assert.Equal(t, "web\n", stdout)
	assert.Equal(t, "environment \"preview-7\" now follows pull request 9 of \"acme/site\"\n", stderr)
	var triggers []api.SetEnvGitopsTriggerInput
	require.NoError(t, json.Unmarshal(server.putGitopsConfigs, &triggers), "the trigger of the repo was not written")
	require.Len(t, triggers, 1)
	assert.Equal(t, "https://github.com/acme/site", triggers[0].RepoUrl)
	assert.Empty(t, triggers[0].GitBranch)
	require.NotNil(t, triggers[0].PullRequestId)
	assert.EqualValues(t, 9, *triggers[0].PullRequestId)
	assert.Nil(t, server.putAutomations, "following a pull request does not turn apps on or off")
}

func TestSetEnvApps_EnableAndDisable(t *testing.T) {
	t.Run("disabled turns the apps of the repo off", func(t *testing.T) {
		server := &envAppsServer{}

		stdout, stderr, err := server.run(t, envAppsUpdate{Repo: "acme/shop", Disable: true})

		require.NoError(t, err)
		assert.Equal(t, "api\nworker\n", stdout)
		assert.Equal(t, "disabled 2 app(s) from \"acme/shop\" in environment \"preview-7\"\n", stderr)
		var sent []api.UpdateWorkspaceAutomationInput
		require.NoError(t, json.Unmarshal(server.putAutomations, &sent))
		assert.Equal(t, []api.UpdateWorkspaceAutomationInput{
			{BlockId: 11, IsEnabled: false, AutoDeploy: true},
			{BlockId: 12, IsEnabled: false, AutoDeploy: false},
		}, sent)
		assert.Nil(t, server.putGitopsConfigs)
	})

	t.Run("disabled narrowed to one app", func(t *testing.T) {
		server := &envAppsServer{}

		stdout, _, err := server.run(t, envAppsUpdate{Repo: "acme/shop", AppName: "worker", Disable: true})

		require.NoError(t, err)
		assert.Equal(t, "worker\n", stdout)
		var sent []api.UpdateWorkspaceAutomationInput
		require.NoError(t, json.Unmarshal(server.putAutomations, &sent))
		assert.Equal(t, []api.UpdateWorkspaceAutomationInput{
			{BlockId: 12, IsEnabled: false, AutoDeploy: false},
		}, sent)
	})

	t.Run("enabled turns the apps of the repo on", func(t *testing.T) {
		server := &envAppsServer{}

		stdout, stderr, err := server.run(t, envAppsUpdate{Repo: "acme/shop", Enable: true})

		require.NoError(t, err)
		assert.Equal(t, "api\nworker\n", stdout)
		assert.Equal(t, "enabled 2 app(s) from \"acme/shop\" in environment \"preview-7\"\n", stderr)
		var sent []api.UpdateWorkspaceAutomationInput
		require.NoError(t, json.Unmarshal(server.putAutomations, &sent))
		assert.Equal(t, []api.UpdateWorkspaceAutomationInput{
			{BlockId: 11, IsEnabled: true, AutoDeploy: true},
			{BlockId: 12, IsEnabled: true, AutoDeploy: false},
		}, sent)
		assert.Nil(t, server.putGitopsConfigs)
	})

	t.Run("repo with no app in the stack writes nothing", func(t *testing.T) {
		server := &envAppsServer{}

		_, _, err := server.run(t, envAppsUpdate{Repo: "acme/other", BranchName: strPtr("main")})

		require.EqualError(t, err, `no apps in stack "primary" come from repo "acme/other"`)
		assert.Nil(t, server.putGitopsConfigs)
		assert.Nil(t, server.putAutomations)
	})
}

// The API client reads a 404 as an empty result, so a write that the server has no route for must not be
// reported as done.
func TestEnvAppsUpdate_Apply_WriteWithNoRoute(t *testing.T) {
	mux := http.NewServeMux()
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	client := api.Client{Config: api.Config{BaseAddress: server.URL, OrgName: "acme"}}
	stack := types.Stack{IdModel: types.IdModel{Id: 1}, OrgName: "acme", Name: "primary"}
	env := types.Environment{IdModel: types.IdModel{Id: 7}, OrgName: "acme", StackId: 1, Name: "preview-7", Type: types.EnvTypePreview}
	update := envAppsUpdate{Repo: "nullstone-io/backend", BranchName: strPtr("main")}

	_, err := update.apply(context.Background(), &client, stack, env, envAppFixtures())

	require.EqualError(t, err, `error updating what environment "preview-7" follows: the server did not accept the change`)
}
