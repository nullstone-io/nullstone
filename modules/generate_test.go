package modules

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/nullstone-io/go-api-client.v0/types"
)

func TestGenerate_TagLocals(t *testing.T) {
	const (
		awsTags   = "  tags          = data.ns_workspace.this.aws_tags\n"
		gcpLabels = "  labels        = data.ns_workspace.this.gcp_labels\n"
		azureTags = "  azure_tags    = data.ns_workspace.this.azure_tags\n"
		k8sLabels = "  k8s_labels    = data.ns_workspace.this.k8s_labels\n"
	)

	tests := []struct {
		name          string
		providerTypes []string
		platform      string
		want          string
	}{
		{name: "aws", providerTypes: []string{"aws"}, platform: "ecs", want: awsTags},
		{name: "gcp", providerTypes: []string{"gcp"}, platform: "cloudrun", want: gcpLabels},
		{name: "azure", providerTypes: []string{"azure"}, platform: "container-app", want: azureTags},
		{name: "k8s on azure", providerTypes: []string{"azure"}, platform: "k8s", want: azureTags + k8sLabels},
		{name: "gcp and azure", providerTypes: []string{"gcp", "azure"}, platform: "postgres", want: gcpLabels + azureTags},
		{name: "aws and azure", providerTypes: []string{"azure", "aws"}, platform: "postgres", want: awsTags + azureTags},
		{name: "k8s on every cloud", providerTypes: []string{"aws", "gcp", "azure"}, platform: "k8s", want: awsTags + gcpLabels + azureTags + k8sLabels},
		{name: "k8s on aws", providerTypes: []string{"aws"}, platform: "k8s", want: awsTags + k8sLabels},
		{name: "k8s on gcp", providerTypes: []string{"gcp"}, platform: "k8s", want: gcpLabels + k8sLabels},
		{name: "k8s without provider", platform: "k8s", want: k8sLabels},
		{name: "multi-cloud", providerTypes: []string{"aws", "gcp"}, platform: "postgres", want: awsTags + gcpLabels},
		{name: "multi-cloud order does not matter", providerTypes: []string{"gcp", "aws"}, platform: "postgres", want: awsTags + gcpLabels},
		{name: "k8s on multi-cloud", providerTypes: []string{"aws", "gcp"}, platform: "k8s", want: awsTags + gcpLabels + k8sLabels},
		{name: "no provider", platform: "postgres", want: ""},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			require.NoError(t, Generate(&types.ModuleManifest{
				Category:      string(types.CategoryBlock),
				ProviderTypes: test.providerTypes,
				Platform:      test.platform,
			}))

			raw, err := os.ReadFile(scaffoldTfFilename)
			require.NoError(t, err)
			_, locals, found := strings.Cut(string(raw), "locals {\n")
			require.True(t, found, "missing locals block")
			want := test.want + `  block_name    = data.ns_workspace.this.block_name
  resource_name = "${data.ns_workspace.this.block_ref}-${random_string.resource_suffix.result}"
}
`
			assert.Equal(t, want, locals)
		})
	}
}

func TestGenerate_NoDeprecatedTags(t *testing.T) {
	for _, category := range types.AllCategoryNames {
		t.Run(category, func(t *testing.T) {
			t.Chdir(t.TempDir())
			require.NoError(t, Generate(&types.ModuleManifest{
				Category:      category,
				ProviderTypes: []string{"aws", "gcp", "azure"},
				Platform:      "k8s",
			}))

			files, err := filepath.Glob("*")
			require.NoError(t, err)
			require.NotEmpty(t, files)
			for _, file := range files {
				raw, err := os.ReadFile(file)
				require.NoError(t, err)
				assert.NotContains(t, string(raw), "data.ns_workspace.this.tags", file)
			}
		})
	}
}
