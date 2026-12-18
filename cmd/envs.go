package cmd

import (
	"context"
	"fmt"
	"github.com/AlecAivazis/survey/v2"
	"github.com/ryanuber/columnize"
	"github.com/urfave/cli/v2"
	"gopkg.in/nullstone-io/go-api-client.v0"
	"gopkg.in/nullstone-io/go-api-client.v0/find"
	"gopkg.in/nullstone-io/go-api-client.v0/types"
	"math"
	"os"
	"regexp"
	"sort"
	"strings"
)

var (
	awsDefaultRegion = "us-east-1"
	gcpDefaultRegion = "us-east1"
	gcpDefaultZone   = "us-east1b"
)

// envTypesByName maps the flag-friendly name of an environment type to its API value
var envTypesByName = map[string]types.EnvironmentType{
	"pipeline":        types.EnvTypePipeline,
	"preview":         types.EnvTypePreview,
	"previews-shared": types.EnvTypePreviewsShared,
	"global":          types.EnvTypeGlobal,
}

func envTypeNames() []string {
	names := make([]string, 0, len(envTypesByName))
	for name := range envTypesByName {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

func parseEnvType(raw string) (types.EnvironmentType, error) {
	normalized := strings.ToLower(strings.TrimSpace(raw))
	if envType, ok := envTypesByName[normalized]; ok {
		return envType, nil
	}
	return "", fmt.Errorf("invalid --type %q: must be one of %s", raw, strings.Join(envTypeNames(), ", "))
}

var Envs = &cli.Command{
	Name:      "envs",
	Usage:     "View and modify environments",
	UsageText: "nullstone envs [subcommand]",
	Subcommands: []*cli.Command{
		EnvsList,
		EnvsNew,
		EnvsUpdate,
		EnvsDelete,
		EnvsUp,
		EnvsDown,
		EnvsApps,
	},
}

var EnvsList = &cli.Command{
	Name: "list",
	Description: `Shows a list of the environments for the given stack. Set the ` + "`--detail`" + ` flag to show more details about each environment.
Filters are applied by the API. They can be combined: an environment must satisfy every flag given, and repeating --type widens the match.`,
	Usage:     "List environments",
	UsageText: "nullstone envs list --stack=<stack-name> [--type=<type>] [--tag KEY=VALUE] [--status=<status>] [--prod|--non-prod] [--name=<pattern>]",
	Flags: append([]cli.Flag{
		StackRequiredFlag,
		&cli.BoolFlag{
			Name:    "detail",
			Aliases: []string{"d"},
			Usage:   "Use this flag to show more details about each environment",
		},
	}, EnvFilterFlags...),
	Action: func(c *cli.Context) error {
		ctx := context.TODO()
		return ProfileAction(c, func(cfg api.Config) error {
			// Parse filters before fetching so bad input fails fast.
			filters, err := ParseEnvFilters(c)
			if err != nil {
				return err
			}

			stackName := c.String(StackRequiredFlag.Name)
			stack, err := find.Stack(ctx, cfg, stackName)
			if err != nil {
				return fmt.Errorf("error retrieving stack: %w", err)
			} else if stack == nil {
				return fmt.Errorf("stack %s does not exist", stackName)
			}

			client := api.Client{Config: cfg}
			envs, err := client.Environments().Find(ctx, stack.Id, filters)
			if err != nil {
				return fmt.Errorf("error listing environments: %w", err)
			}
			sort.SliceStable(envs, func(i, j int) bool {
				var first int
				if envs[i].PipelineOrder == nil {
					first = math.MaxInt
				} else {
					first = *envs[i].PipelineOrder
				}
				var second int
				if envs[j].PipelineOrder == nil {
					second = math.MaxInt
				} else {
					second = *envs[j].PipelineOrder
				}
				return first < second
			})

			if c.Bool("detail") {
				envDetails := make([]string, len(envs)+1)
				envDetails[0] = "ID|Name|Type"
				for i, env := range envs {
					envDetails[i+1] = fmt.Sprintf("%d|%s|%s", env.Id, env.Name, strings.TrimSuffix(string(env.Type), "Env"))
				}
				fmt.Println(columnize.Format(envDetails, columnize.DefaultConfig()))
			} else {
				for _, env := range envs {
					fmt.Println(env.Name)
				}
			}

			return nil
		})
	},
}

var EnvsNew = &cli.Command{
	Name:        "new",
	Description: "Creates a new environment in the given stack. If the `--preview` parameter is set, a preview environment will be created and the `--provider` parameter will not be used. Otherwise, a standard environment will be created as the last environment in the pipeline. Specify the provider, region, and zone to determine where infrastructure will be provisioned for this environment.",
	Usage:       "Create new environment",
	UsageText:   "nullstone envs new --name=<name> --stack=<stack> [--provider=<provider>] [--preview]",
	Flags: []cli.Flag{
		&cli.StringFlag{
			Name:     "name",
			Usage:    "Provide a name for this new environment. If creating a preview environment, we recommend `<branch>-<pull_request_id>`.",
			Required: true,
		},
		StackRequiredFlag,
		&cli.BoolFlag{
			Name:  "preview",
			Usage: "Use this flag to create a preview environment. If not set, a standard environment will be created.",
		},
		&cli.StringFlag{
			Name:  "provider",
			Usage: "Select the name of the provider to use for this environment. When creating a preview environment, this parameter will not be used.",
		},
		&cli.StringFlag{
			Name:  "region",
			Usage: fmt.Sprintf("Select which region to launch infrastructure for this environment. Defaults to %s for AWS and %s for GCP. Not used for Cloudflare.", awsDefaultRegion, gcpDefaultRegion),
		},
		&cli.StringFlag{
			Name:  "zone",
			Usage: fmt.Sprintf("For GCP, select the zone to launch infrastructure for this environment. Defaults to %s", gcpDefaultZone),
		},
		&cli.StringFlag{
			Name:  "description",
			Usage: "Describe what this environment is for.",
		},
		EnvSetTagFlag,
	},
	Action: func(c *cli.Context) error {
		ctx := context.TODO()
		return ProfileAction(c, func(cfg api.Config) error {
			// Parse tags before the API call so a malformed --tag doesn't create an env.
			tags, err := ParseEnvTagSets(c)
			if err != nil {
				return err
			}

			client := api.Client{Config: cfg}
			name := c.String("name")
			stackName := c.String("stack")
			providerName := c.String("provider")
			region := c.String("region")
			zone := c.String("zone")
			preview := c.Bool("preview")

			stack, err := client.StacksByName().Get(ctx, stackName)
			if err != nil {
				return fmt.Errorf("error looking for stack %q: %w", stackName, err)
			} else if stack == nil {
				return fmt.Errorf("stack %q does not exist", stackName)
			}

			// orgName and stackId come from the path; the rest of the fields are server-assigned.
			// Tags are sent whole here because there is nothing to clobber yet; after create,
			// tag writes go through `envs update`, which patches per key.
			input := &types.Environment{
				OrgName:  client.Config.OrgName,
				StackId:  stack.Id,
				Name:     sanitizeEnvName(name),
				Metadata: types.EnvironmentMetadata{Description: c.String("description")},
				Tags:     tags,
			}

			if preview {
				return createPreviewEnv(client, stack.Id, input)
			}
			return createPipelineEnv(client, stack.Id, input, providerName, region, zone)
		})
	},
}

var invalidCharsMatchRe = regexp.MustCompile(`[^a-z\d\-]`) // match characters that aren't: a-z, 0-9, -

// sanitizeEnvName allows a user to specify --name during `envs new` without worrying about sanitizing bad input
func sanitizeEnvName(input string) string {
	// https://go.dev/play/p/agF5MlgKpLN
	// 1. Convert uppercase to lowercase
	// 2. Convert all special characters to '-'
	// 3. Collapse double hyphens into single
	// 4. Ensure name starts with a letter
	// 5. Ensure env name is at most 32 chars
	sanitized := strings.ToLower(input)
	sanitized = invalidCharsMatchRe.ReplaceAllString(sanitized, "-")
	for strings.Contains(sanitized, "--") {
		sanitized = strings.ReplaceAll(sanitized, "--", "-")
	}

	if len(sanitized) > 32 {
		// It's common to use <branch>-<pr_id>
		// We're going to split on the last '-', and trim before that '-'
		// If there is no '-', we will have to trim off the entire string
		if lastIndex := strings.LastIndex(sanitized, "-"); lastIndex > -1 {
			after := sanitized[lastIndex+1:]
			before := sanitized[:32-1-len(after)]
			sanitized = fmt.Sprintf("%s-%s", before, after)
		} else {
			sanitized = sanitized[0:32]
		}
	}

	return sanitized
}

var EnvsDelete = &cli.Command{
	Name:        "delete",
	Description: "Deletes the given environment. Before issuing this command, make sure you have destroyed all infrastructure in the environment. If you are deleting a preview environment, you can use the `--force` flag to skip the confirmation prompt.",
	Usage:       "Create new environment",
	UsageText:   "nullstone envs delete --stack=<stack> --env=<env>	[--force]",
	Flags: []cli.Flag{
		StackRequiredFlag,
		EnvFlag,
		&cli.BoolFlag{
			Name:  "force",
			Usage: "Use this flag to skip the confirmation prompt when deleting an environment.",
		},
	},
	Action: func(c *cli.Context) error {
		ctx := context.TODO()
		return ProfileAction(c, func(cfg api.Config) error {
			client := api.Client{Config: cfg}
			stackName := c.String("stack")
			envName := c.String("env")
			force := c.Bool("force")

			stack, err := client.StacksByName().Get(ctx, stackName)
			if err != nil {
				return fmt.Errorf("error looking for stack %q: %w", stackName, err)
			} else if stack == nil {
				return fmt.Errorf("stack %q does not exist", stackName)
			}

			env, err := find.Env(ctx, cfg, stack.Id, envName)
			if err != nil {
				return fmt.Errorf("error looking for environment in stack %q - %q: %w", stack.Name, envName, err)
			} else if env == nil {
				return fmt.Errorf("environment %q does not exist in stack %q", envName, stack.Name)
			}

			if !force {
				fmt.Printf("You are about to delete an environment. Make sure you have destroyed all infrastructure in the environment before continuing.\n")
				confirm := []*survey.Question{
					{
						Name:     "Confirm",
						Validate: survey.Required,
						Prompt: &survey.Input{
							Message: "To confirm all infrastructure has been destroyed and you wish to continue, type 'delete':",
						},
					},
				}
				var confirmResponse string
				err := survey.Ask(confirm, &confirmResponse)
				if err != nil {
					return err
				}
				if confirmResponse != "delete" {
					fmt.Println("Deletion of the environment has been cancelled")
					return nil
				}
			}

			_, err = client.Environments().Destroy(ctx, stack.Id, env.Id)
			if err != nil {
				return fmt.Errorf("error deleting environment: %w", err)
			}

			fmt.Printf("Environment %s has been deleted\n", env.Name)
			return nil
		})
	},
}

func createPipelineEnv(client api.Client, stackId int64, input *types.Environment, providerName, region, zone string) error {
	ctx := context.TODO()

	if providerName == "" {
		return fmt.Errorf("provider is required")
	}
	provider, err := client.Providers().Get(ctx, providerName)
	if err != nil {
		return fmt.Errorf("error looking for provider %q: %w", providerName, err)
	} else if provider == nil {
		return fmt.Errorf("provider %q does not exist", providerName)
	}

	pc := types.ProviderConfig{}
	switch provider.ProviderType {
	case "aws":
		pc.Aws = &types.AwsProviderConfig{
			ProviderName: provider.Name,
			Region:       region,
		}
		if pc.Aws.Region == "" {
			pc.Aws.Region = awsDefaultRegion
		}
	case "gcp":
		pc.Gcp = &types.GcpProviderConfig{
			ProviderName: provider.Name,
			Region:       region,
			Zone:         zone,
		}
		if pc.Gcp.Region == "" || pc.Gcp.Zone == "" {
			pc.Gcp.Region = gcpDefaultRegion
			pc.Gcp.Zone = gcpDefaultZone
		}
	case types.ProviderCloudflare:
		// Cloudflare accounts are global, so there is no region
		pc.Cloudflare = &types.CloudflareProviderConfig{ProviderName: provider.Name}
	default:
		return fmt.Errorf("CLI does not support provider type %q yet", provider.ProviderType)
	}

	input.Type = types.EnvTypePipeline
	input.ProviderConfig = pc
	env, err := client.Environments().Create(ctx, stackId, input)
	if err != nil {
		return fmt.Errorf("error creating environment: %w", err)
	}

	fmt.Fprintf(os.Stderr, "created %q environment\n", env.Name)
	fmt.Println(env.Name)
	return nil
}

func createPreviewEnv(client api.Client, stackId int64, input *types.Environment) error {
	ctx := context.TODO()
	input.Type = types.EnvTypePreview
	env, err := client.Environments().Create(ctx, stackId, input)
	if err != nil {
		return fmt.Errorf("error creating preview environment: %w", err)
	} else if env == nil {
		return fmt.Errorf("unable to create preview environment")
	}

	fmt.Fprintf(os.Stderr, "created %q preview environment\n", env.Name)
	fmt.Println(env.Name)
	return nil
}

var EnvsUp = &cli.Command{
	Name: "up",
	Description: `Launches an entire environment including all of its apps. 
This command can be used to stand up an entire preview environment.
This will only build/deploy apps that have auto-deploy enabled.`,
	Usage:     "Launch an entire environment",
	UsageText: "nullstone envs up --stack=<stack> --env=<env>",
	Flags: []cli.Flag{
		StackRequiredFlag,
		EnvFlag,
	},
	Action: func(c *cli.Context) error {
		return ProfileAction(c, func(cfg api.Config) error {
			if err := createEnvRun(c, cfg, false); err != nil {
				return fmt.Errorf("error when trying to launch environment: %w", err)
			}
			return nil
		})
	},
}

var EnvsDown = &cli.Command{
	Name: "down",
	Description: `Destroys all infrastructure in an environment. 
This command is useful for tearing down preview environments once you are finished with them.`,
	Usage:     "Destroy an entire environment",
	UsageText: "nullstone envs down --stack=<stack> --env=<env>",
	Flags: []cli.Flag{
		StackRequiredFlag,
		EnvFlag,
	},
	Action: func(c *cli.Context) error {
		return ProfileAction(c, func(cfg api.Config) error {
			if err := createEnvRun(c, cfg, true); err != nil {
				return fmt.Errorf("error when trying to destroy environment: %w", err)
			}
			return nil
		})
	},
}

func createEnvRun(c *cli.Context, cfg api.Config, isDestroy bool) error {
	ctx := context.TODO()
	client := api.Client{Config: cfg}
	stackName := c.String("stack")
	envName := c.String("env")

	stack, err := client.StacksByName().Get(ctx, stackName)
	if err != nil {
		return fmt.Errorf("error looking for stack %q: %w", stackName, err)
	} else if stack == nil {
		return fmt.Errorf("stack %q does not exist", stackName)
	}

	env, err := find.Env(ctx, cfg, stack.Id, envName)
	if err != nil {
		return fmt.Errorf("error looking for environment in stack %d - %q: %w", stack.Id, envName, err)
	} else if env == nil {
		return fmt.Errorf("environment %q does not exist in stack %d", envName, stack.Id)
	}

	input := PerformEnvRunInput{
		CommitSha: "",
		Stack:     *stack,
		Env:       *env,
		IsDestroy: isDestroy,
	}
	return PerformEnvRun(ctx, cfg, input)
}
