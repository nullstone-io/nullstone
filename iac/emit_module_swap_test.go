package iac

import (
	"bytes"
	"testing"

	"github.com/nullstone-io/iac/workspace"
	"github.com/stretchr/testify/assert"
	"gopkg.in/nullstone-io/go-api-client.v0/types"
)

// Two modules can share a version string. Moving a block from one to the other is still a change.
func TestEmitWorkspaceChanges_ModuleSwapWithSameVersion(t *testing.T) {
	cur := types.WorkspaceConfig{Source: "nullstone/aws-fargate-service", SourceVersion: "0.1.0"}
	des := types.WorkspaceConfig{Source: "nullstone/aws-ec2-service", SourceVersion: "0.1.0"}

	var buf bytes.Buffer
	emitWorkspaceChanges(&buf, types.Block{Name: "api"}, workspace.DiffWorkspaceConfig(cur, des))

	got := buf.String()
	assert.Contains(t, got, "1 change")
	assert.Contains(t, got, "nullstone/aws-fargate-service@0.1.0")
	assert.Contains(t, got, "nullstone/aws-ec2-service@0.1.0")
}
