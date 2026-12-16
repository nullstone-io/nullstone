package modules

import (
	"os"
	"slices"
	"strings"

	"gopkg.in/nullstone-io/go-api-client.v0/types"
)

type generateFunc func(manifest *types.ModuleManifest) error

var (
	scaffoldTfFilename = "nullstone.tf"

	generateFns = []generateFunc{
		generateScaffold,
		generateApp,
		generateCapability,
		generateSubdomain,
		generateDomain,
	}
)

func Generate(manifest *types.ModuleManifest) error {
	for _, gfn := range generateFns {
		if err := gfn(manifest); err != nil {
			return err
		}
	}
	return nil
}

func generateScaffold(manifest *types.ModuleManifest) error {
	return generateFile(scaffoldTfFilename, baseScaffoldTf(manifest))
}

func baseScaffoldTf(manifest *types.ModuleManifest) string {
	return `terraform {
  required_providers {
    ns = {
      source = "nullstone-io/ns"
    }
  }
}

data "ns_workspace" "this" {}

// Generate a random suffix to ensure uniqueness of resources
resource "random_string" "resource_suffix" {
  length  = 5
  lower   = true
  upper   = false
  numeric = false
  special = false
}

locals {
` + tagLocals(manifest) + `  block_name    = data.ns_workspace.this.block_name
  resource_name = "${data.ns_workspace.this.block_ref}-${random_string.resource_suffix.result}"
}
`
}

// tagLocals returns the locals that tag resources for each cloud and platform the module targets.
// The names are padded to align with the other locals in baseScaffoldTf.
func tagLocals(manifest *types.ModuleManifest) string {
	var sb strings.Builder
	if slices.Contains(manifest.ProviderTypes, "aws") {
		sb.WriteString("  tags          = data.ns_workspace.this.aws_tags\n")
	}
	if slices.Contains(manifest.ProviderTypes, "gcp") {
		sb.WriteString("  labels        = data.ns_workspace.this.gcp_labels\n")
	}
	if slices.Contains(manifest.ProviderTypes, "azure") {
		sb.WriteString("  azure_tags    = data.ns_workspace.this.azure_tags\n")
	}
	if manifest.Platform == "k8s" {
		sb.WriteString("  k8s_labels    = data.ns_workspace.this.k8s_labels\n")
	}
	return sb.String()
}

func generateFile(filename string, content string) error {
	return os.WriteFile(filename, []byte(content), 0600)
}
