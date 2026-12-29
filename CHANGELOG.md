# 0.0.219 (Dec 29, 2026)
* `nullstone run`, `nullstone exec`, `nullstone ssh` and `nullstone status` on an ECS or Fargate app now state the correct purpose (`run`, `exec-remote`, `view-status`) when they request credentials. Before, all three sent `adminer`, which is not a purpose. They also ask for the app module's `adminer` identity first and fall back to `deployer`, so a module can provide either.

# 0.0.218 (Dec 23, 2026)
* `nullstone iac test` no longer reports a change for an environment variable that already points at the same secret. It reports a change only when the secret reference itself differs.

# 0.0.217 (Dec 17, 2026)
* `nullstone envs new` now creates environments that use a Cloudflare account. Cloudflare accounts are global, so `--region` and `--zone` are not used.
* `nullstone modules generate` now offers `cloudflare` as a provider type.

# 0.0.216 (Dec 16, 2026)
* `nullstone modules generate` no longer writes the deprecated `data.ns_workspace.this.tags`. The generated `nullstone.tf` now uses `aws_tags` for AWS, `gcp_labels` for GCP, `azure_tags` for Azure, and `k8s_labels` when the platform is `k8s`. These attributes need version 0.11.0 or later of the `ns` provider (0.11.1 for `azure_tags`).
* `nullstone modules generate` now offers `azure` as a provider type.
* `nullstone iac test` now reports a change when a block moves to a different module that has the same version number, for example `nullstone/a` 0.1.0 to `nullstone/b` 0.1.0. Before, it compared only the versions and reported no module change.
* `nullstone apply --version=<app-version>` rolls out an app artifact version in the same apply (application blocks only). The run records the deploy without a build or a separate deploy, so an infrastructure change and a new image land together, for example a task definition change that needs an image built for a different CPU architecture.

# 0.0.215 (Dec 14, 2026)
* `nullstone modules publish` and `nullstone workspaces select` are faster for modules with many versions. To find a module version, the CLI now lists versions without their manifests, then fetches only the version it needs.

# 0.0.214 (Dec 7, 2026)
* `nullstone deploy` on a zip-packaged Lambda app now rolls out through the alias that receives traffic when the app module reports one (for example, with SnapStart enabled): it publishes a new version, waits for it to be ready, moves the alias, and removes old versions. Apps without an alias deploy as before.
* Removed the fallback in `nullstone envs apps set` for servers that had not yet moved preview environments to the new model. The move is complete, so the command works the same and makes one less request.

# 0.0.213 (Dec 1, 2026)
* `nullstone run` on a Lambda app now invokes the alias that receives traffic when the app module reports one (for example, with SnapStart enabled), so the run executes the same version as live traffic. Apps without an alias are invoked as before.

# 0.0.212 (Nov 27, 2026)
* `nullstone iac test` now reads `dockerfile` under `build.nullstone` as relative to `docker_context`, like docker compose: `docker_context: web` with `dockerfile: Dockerfile` builds `web/Dockerfile`. A `dockerfile` may sit beside its context (`../Dockerfile`) as long as the resolved path stays inside the repository; `docker_context` itself must stay inside the repository. With the defaults (`.` and `Dockerfile`) nothing changes.

# 0.0.211 (Nov 23, 2026)
* `nullstone iac test` now reads `build:` on an app in `.nullstone/config.yml` and in overrides files (`<env>.yml`, `previews.yml`). `builder` is `manual`, `nullstone`, or `github-actions`, and each builder's settings go under a key named after it (`nullstone:`, `github-actions:`). The package mode is not a setting: it comes from the app's module.
* `nullstone iac test` now reports the build config changes an IaC sync would write for each app that declares `build:`. They are listed apart from workspace changes because a build config applies to the next build with no infra update. An app with no `build:` in any file reports nothing, and its build config is left as it is.
* `nullstone iac test` now fails when a `build:` setting would never be used: settings of a builder other than the one in effect, a `nullstone:` setting that the app's module does not read (for example `dockerfile` on a static site), and the `nullstone` builder on a zip module. Where no file names the builder or the module, the settings are checked against the workspace.
* Fixed `nullstone envs apps set`, which failed after preview environments stopped storing a separate app list.
* Existing scripts that run `nullstone envs apps set --repo=<owner/name>` with `--branch`, `--pull-request`, or `--disabled` need no change. The command works the same way before and after preview environments move to the new model, and it no longer reports success when a change was not accepted.
* Changed `--branch` and `--pull-request` on `nullstone envs apps set` to set what the environment follows for the whole repo, so they can no longer be combined with `--app`. The help now says that `--pull-request` takes the Nullstone pull request id, not the pull request number.
* Changed `nullstone envs apps set --disabled` to turn the matched apps off in the environment instead of removing them, and added `--enabled` to turn them on. `--repo` now matches apps in the stack, so `--enabled` can turn on an app that was not in the environment yet.
* `nullstone envs apps list` now shows `tag` or `release` for an environment that follows tags or releases, instead of `-`.
* Fixed CLI docs generation skipping flags that are not strings, booleans, durations, or lists. `--pull-request` on `nullstone envs apps set`, `--limit` on `nullstone workflows list`, and `--wait` on `nullstone iac sync` are now in the options tables.

# 0.0.210 (Oct 24, 2026)
* `nullstone iac sync` now reports the CI tool it runs under (GitHub Actions, CircleCI, GitLab, and others) so the sync is recorded as automation rather than manual. An environment whose settings disable manual IaC sync rejects a sync run by a person from their machine; the command prints the server's explanation and exits non-zero.
* Fixed CI detection reporting every run with no CI variables as Codeship. `nullstone deploy`, `nullstone launch`, and `nullstone release` from a laptop are now recorded as manual.

# 0.0.209 (Oct 20, 2026)
* Fixed `nullstone status` failing for ECS and Fargate task apps with `Service cannot be empty`. Task apps now report their executions: the summary shows running count, execution count, last run, and last result; the detail view lists each execution with start, stop, status, version, exit code, and failure reason.
* Task execution history is read from the cluster's `<cluster>-executions` log group when the cluster module records it (aws-fargate 0.9.0, aws-ecs 0.4.0), so runs stay visible past ECS's one-hour retention of stopped tasks. Older cluster modules show live tasks only.

# 0.0.208 (Oct 7, 2026)
* Changed the CLI to create profile files (`~/.nullstone/<profile>/`), the API key, and the Terraform credentials file readable only by the owner (`0600`/`0700`). Existing files from older versions are tightened on next use.
* Limited the module archive size that `nullstone modules publish` and `nullstone modules package` will hash to 512 MiB of uncompressed content.

# 0.0.207 (Oct 2, 2026)
* Updated `nullstone modules generate` for app modules: `env_vars.tf` now aggregates environment variables and secrets with the `ns_env_layout`, `ns_env_values`, and `ns_env_platform_data` data sources, so a generated module reports its environment to Nullstone. Set `local.env_platform` in the generated file to the module's runtime platform.

# 0.0.206 (Sep 29, 2026)
* Changed `nullstone workspaces select` to register the selected workspace with the Nullstone state backend after `init`, so that Nullstone can show platform data (such as environment variables) for a workspace that has only been applied locally. A failure to register prints a warning and does not fail the command.

# 0.0.205 (Sep 24, 2026)
* Added `nullstone workflows list` to show the most recent workflows for a block in an environment, with `--active` to find the ones still in progress and `--status` to filter by status.
* Added `nullstone workflows cancel <workflow-id>` to cancel an in-progress workflow. The workflow moves to `cancelling` right away; its run, build, and deploy stop, and a running terraform/opentofu or docker process is interrupted and killed after 5 minutes if it has not exited.

# 0.0.204 (Sep 16, 2026)
* Improved `nullstone iac sync --wait` when the sync fails because another repository owns a block or event: the failure now ends with links to the block and environment settings pages where a stack owner or architect can change the owning repository.

# 0.0.203 (Sep 16, 2026)
* Fixed `nullstone iac test` printing an identical-looking change (e.g. `30 => 30`) when a variable value only changes type. The string side is now quoted (`"30" => 30`), and string-vs-number members inside map and list values are reported as changes instead of unchanged context.

# 0.0.202 (Sep 15, 2026)
* Added `--repo=<owner/name>` to `nullstone iac sync` for checkouts without git metadata (CI runners, exported trees).
* Changed `nullstone iac sync` to require a source repository; it now errors instead of submitting a sync that could not update any block the repository already owns.
* Fixed detection of the origin repository for scp-style remotes without a `git@` user (ssh host aliases, which are resolved through `ssh -G`), `ssh://`, `http://`, and `git://` remotes. Unparseable remotes no longer produce a malformed repository URL.
* Changed `nullstone workspaces select` to sync the effective workspace configuration by default. This includes changes queued in the Nullstone UI that have not been applied yet; previously it used the configuration from the most recent run.
* Added `--config=<effective|latest|current>` to `nullstone workspaces select` to choose which configuration to sync: `effective` (default), `latest` (last applied, run may still be in progress), or `current` (last finished run).
* Fixed `nullstone workspaces select` writing only manually-entered connections to `.nullstone/active-workspace.yml`. Every resolved connection for the workspace and its capabilities is now written, so local `terraform plan` uses the selected configuration instead of falling back to the latest run.
* Improved the connection prompts in `nullstone workspaces select`: each question now names the capability it belongs to, the header shows the capability module and version, and the connection contract is shown instead of the deprecated type.

# 0.0.201 (Sep 11, 2026)
* Added a presence form to `nullstone envs list --tag`: a bare key (`--tag claim`) matches environments that have the tag with any value. `--tag claim=` (unset or empty) is unchanged.

# 0.0.200 (Sep 10, 2026)
* Changed `nullstone iac test` to read blocks through the same IaC block definitions the Nullstone API uses for block sync.
* Removed `is_shared` from `.nullstone/config.yml` parsing; sharing is managed in the Nullstone UI and the key was never applied.

# 0.0.199 (Sep 9, 2026)
* Added `--tag`, `--status`, `--prod`/`--non-prod`, and `--name` filters to `nullstone envs list`; `--type` is now repeatable. Filtering happens in the API.
* Added `nullstone envs update` to set an environment's description and tags (`--description`, `--tag KEY=VALUE`, `--remove-tag KEY`).
* Added `--description` and `--tag` to `nullstone envs new`.
* Added `nullstone envs apps list` and `nullstone envs apps set` to view and update the apps in a preview environment by `--repo` (`--branch`, `--pull-request`, `--disabled`).
* Fixed `--detail=false`, `--preview=false`, and `--force=false` being treated as set.
* Fixed CLI docs generation skipping nested subcommands.

# 0.0.198 (Sep 1, 2026)
* Fixed `nullstone run` and `nullstone exec` failing with "unable to fetch the current user" when authenticated with an organization API key; attribution falls back to `org-api-key`.

# 0.0.197 (Aug 31, 2026)
* Fixed errors occuring in `nullstone wait` command when listing workspace workflows.

# 0.0.196 (Aug 31, 2026)
* Added `--for=deployed` to `nullstone wait` to wait for an app to deploy successfully.
* Added `nullstone preview-apps find` to search a stack's preview apps by `--repo` and `--pull-request`, so CI can discover the preview environment created for a pull request.
* Added `--type` to `nullstone envs list` to filter environments by type (`preview`, `pipeline`, `global`, `previews-shared`).

# 0.0.195 (Aug 28, 2026)
* Added `--field` to `nullstone outputs` to emit a single output value for command substitution; supports Terraform-style traversal (e.g. `endpoint.host`, `hosts[0]`).

# 0.0.194 (Aug 26, 2026)
* Added `app_type` (`generic`|`packaged`) to module manifests to distinguish generic app patterns from packaged apps; `nullstone modules register` sends it to the registry.
* Added an App Type prompt to `nullstone modules generate` for app modules.
* Added `--app-type` filter to `nullstone modules find` and `nullstone modules list`; `nullstone modules describe` displays it.

# 0.0.193 (Aug 25, 2026)
* Fixed `--env-var` and `--var` values containing commas being split into fragments. ([#673](https://github.com/nullstone-io/nullstone/issues/673))

# 0.0.192 (Jul 30, 2026)
* Added support for `nullstone run` for AWS Lambda apps.
* Fixed `nullstone exec` panic when workspace is not supported.
 
# 0.0.191 (Jul 13, 2026)
* Fixed GCP composer deployer updating environment variables.

# 0.0.190 (Jun 25, 2026)
* Added app support for Google Cloud Composer (Managed Airflow).

# 0.0.189 (Jun 25, 2026)
* Improved `iac test` diffs to expand capability variables.
* Improved `iac test` diffs to compare lists/maps better.
* Fixed `iac test` to not show diffs between float and int values.

# 0.0.188 (Jun 24, 2026)
* Added `DataClassification` to workspaces. (support in `workspaces select` and IaC test/sync)

# 0.0.187 (Jun 18, 2026)
* Added `--if=missing` to `nullstone modules register` (alias `new`) to register only when the module does not already exist.
* Fixed getting status of gke jobs where no job executions were returned.

# 0.0.186 (Jun 17, 2026)
* Added `nullstone pull` command that pulls artifacts instead of pushing.
* Fixed env vars missing from `nullstone run` job when no command is specified.

# 0.0.185 (Jun 10, 2026)
* Added `NULLSTONE_TRIGGER=manual` and `NULLSTONE_TRIGGER_NAME=<user-name>` env vars to job when performing `nullstone run`.

# 0.0.184 (Jun 04, 2026)
* Adjusted `nullstone release` and `nullstone deploy` to wait for deployment before streaming deploy logs.

# 0.0.183 (May 29, 2026)
* Added `--wait` flag to `nullstone iac sync` to wait for iac sync to complete.
* Added `nullstone release` command that runs infra-update and/or deploy through a single workflow, letting Nullstone pick the optimal path.
* Removed `--app-version` from `nullstone apply` (it was never wired through); use `nullstone release` to make infra changes and a new app version live together.

# 0.0.182 (May 20, 2026)
* Added NeedsAppInfra to capability metadata so that generating app modules conditionally adds `app_infra` var to the module.

# 0.0.181 (May 20, 2026)
* Added `--env-var` flag to `nullstone launch` and `nullstone deploy` commands to set environment variables for new deployments.

# 0.0.180 (May 18, 2026)
* Changed `nullstone push` command to emit logs to stderr so automation can read the calculated artifact version on stdout.

# 0.0.179 (May 12, 2026)
* Added `--if=checksum-changed` to `nullstone modules publish` to publish only when file contents change.

# 0.0.178 (May 11, 2026)
* Changed commands to use "git" CLI as a fallback to the git library when retrieving commit info or repo info.
* Fixed environment type missing when using `nullstone envs new`.

# 0.0.177 (May 09, 2026)
* Added `nullstone iac sync` command that performs `test` then synchronizes IaC files in repo with Nullstone.

# 0.0.176 (May 07, 2026)
* Added `--app-version` to `nullstone apply` command to update the app's deployed version during apply.
* Added `--if` to `nullstone apply` command to skip creating a run if there are no outstanding changes to the workspace configuration.

# 0.0.175 (May 04, 2026)
* Added filter support for `nullstone logs` for GKE/EKS apps. (`--pod-template-hash`, `--pod`, `--job`).
* Added filter support for `nullstone logs` for ECS/Fargate apps. (`--deployment`, `--task`, `--job`).
* Upgraded kubernetes libraries to `v0.36.0`.

# 0.0.174 (Apr 24, 2026)
* Added `modules describe` CLI command to get info about a module.
* Added `modules find` CLI command to find modules by taxonomy, name, and/or contributor filters.

# 0.0.173 (Apr 02, 2026)
* Added `--publish` flag to `apply` command to package and publish the module in the current directory before running the apply.
* Fixed "Workspace out of changes" errors that periodically occur.
* Fixed streaming of infra logs when performing `plan`|`apply`|`up` commands.

# 0.0.172 (Mar 28, 2026)
* When running `launch`, always deploy even if an artifact already exists.

# 0.0.171 (Mar 27, 2026)
* Added support for reading secret value via stdin (`--value=-`) in `nullstone secrets create` command.

# 0.0.170 (Mar 26, 2026)
* Added support for multiple stacks to `iac test`.

# 0.0.169 (Mar 22, 2026)
* Added Azure platform support.
* Added support for reading secret value via stdin (`--value=-`) in `nullstone secrets create|update` command.
* `workspaces select` configures capability connections in `.nullstone/active-workspace.yml`.

# 0.0.168 (Mar 09, 2026)
* Fixed creation of applications through `blocks new` command.

# 0.0.167 (Mar 02, 2026)
* Added `--dns-template` flag to `blocks new` command that is required when creating subdomains. 

# 0.0.166 (Feb 27, 2026)
* Added `modules list` command to list modules in a Nullstone organization.
* Fixed `nullstone run` usage text to properly show command args syntax (`[-- command [args...]]`).
* Added `apps capabilities list` command to list capabilities in the app's template or app workspace.
* Added `apps capabilities create` command to create capability in the app's template or app workspace.
* Added `apps capabilities remove` command to remove capability in the app's template or app workspace.
* Fixed parsing of remote URLs when using host aliases (e.g. `github-username` -> `github.com`).

# 0.0.165 (Feb 18, 2026)
* Fixed `modules generate` from failing during prompt.

# 0.0.164 (Feb 13, 2026)
* Added `secrets` command group to manage secrets in a Nullstone environment.
* Added `secrets list` command to list secrets in the cloud platform connected to that environment.
* Added `secrets create` command to create a secret in the cloud platform connected to that environment.
* Added `secrets update` command to update a secret in the cloud platform connected to that environment.
* Fixed `nullstone push` for GCP GCS Static Site when pushing an assets directory.

# 0.0.163 (Feb 10, 2026)
* Fixed missing connections when running app workspace commands.

# 0.0.162 (Feb 09, 2026)
* Fixed panic if application is not found by name.

# 0.0.161 (Feb 09, 2026)
* Added support for EKS services and jobs.
* Changed `nullstone push` to emit the artifact version to stdout.
* Added `nullstone pull` command to download an artifact by `--version` for an application workspace.
* Added `ToolName` (e.g. `terraform`, `opentofu`) to `nullstone modules generate`.
* Added support for `includes: []` in `.nullstone/module.yml` to specify additional files to include when packaging a module.
* Added `SourceUrl` to module to allow users to link to the source code of the module.
* Updated `nullstone workspaces select` to detect tool name from module manifest when initializing (e.g. `terraform init`, `tofu init`).
* Fixed packaging of nullstone modules with `--include` on Windows.
* Fixed `nullstone modules generate` to pre-fill answers based on existing module manifest.
* Added `--manifest-only` flag to `nullstone modules generate` to only generate the module manifest file.
* Fixed `nullstone run` when running Cloud Run jobs.

# 0.0.160 (Feb 09, 2026)
* Fixed nil panic when performing `nullstone run` with `--env-var`.

# 0.0.159 (Jan 28, 2026)
* Fixed `--env-var` flag not overriding `--env`.

# 0.0.158 (Jan 27, 2026)
* Added support for adding environment variables to a job/task when using `nullstone run`.

# 0.0.157 (Jan 21, 2026)
* Fixed registration of `cloudrun` for `nullstone run`. 

# 0.0.156 (Jan 21, 2026)
* Added an error message when `nullstone run` is not supported by workspace.
* Fixed registration of `cloudrun` with CLI when performing `nullstone run`.

# 0.0.155 (Jan 07, 2026)
* Fixed an issue where `nullstone apply` failed if `--module-version` was specified.

# 0.0.154 (Jan 07, 2026)
* Fixed initial deployments of Cloud Run apps.

# 0.0.153 (Jan 06, 2026)
* Added app support (`push`, `deploy`, `launch`, `logs`) for GCP Cloud Functions.

# 0.0.152 (Dec 31, 2025)
* Improved `nullstone logs` for kubernetes apps/jobs to handle pods starting/stopping during log streaming. 
* Improved logs when performing `nullstone run` on k8s jobs so logs are flushed before showing exit code.

# 0.0.151 (Dec 19, 2025)
* Fixed issue generating capabilities template in `workspaces select`; missing env/secrets from capabilities.

# 0.0.150 (Dec 19, 2025)
* Added app support (`push`, `deploy`, `launch`, `run`, `logs`) for Cloud Run jobs.

# 0.0.149 (Dec 15, 2025)
* Enable support for GCP service account impersonation when pushing GCP artifacts.

# 0.0.148 (Nov 06, 2025)
* Updated `workspaces select` command to generate `capabilities` with `meta` that contains additional information about the capability.
* Updated generated terraform for `modules generate` to optimize capability outputs.
* Added `capability_outputs.tf` that is generated by `nullstone modules generate` to indicate supported outputs for an app module.

# 0.0.147 (Oct 29, 2025)
* Fixed bug in `nullstone deploy` when a user doesn't specify `--version` flag.

# 0.0.146 (Oct 28, 2025)
* Changed `nullstone push` to skip pushing an artifact if the desired version already exists in the app's registry.
* Added `--unique` flag to `nullstone push` that will always push an image to the app's registry.

# 0.0.145 (Sep 22, 2025)
* Updated `nullstone modules generate` to identify capabilities by `Name` instead of by `Id`.

# 0.0.144 (Sep 18, 2025)
* Added `TfId` for Terraform generation of capabilities.
* Updated Terraform templates to use `TfId` when running `nullstone modules generate`.

# 0.0.143 (Sep 01, 2025)
* Added support for subdomain configuration for `nullstone iac` commands.
* Improved output format for `nullstone iac test`.

# 0.0.142 (Jul 30, 2025)
* Added support for OpenTofu for managing modules.

# 0.0.141 (Jul 10, 2025)
* Record code artifact in Nullstone when performing `nullstone push|launch`.

# 0.0.140 (Mar 18, 2025)
* Added support for environment event actions (`env-launched`, `env-destroyed`) to `iac` commands.

# 0.0.139 (Mar 12, 2025)
* Fixed resolution errors on new blocks when performing `nullstone iac test`.
* Updated API client.

# 0.0.138 (Feb 19, 2025)
* Internal update to add effective and desired values to workspace config.

# 0.0.137 (Feb 17, 2025)
* Internal update to add `name` to capabilities.

# 0.0.136 (Feb 01, 2025)
* Added support for port forwarding when using `nullstone ssh` command. (`--forward <local-port>:<remote-port>`)

# 0.0.135 (Jan 06, 2025)
* Added `nullstone run` command that allows you to a start a new job/task.
* Added support for `nullstone run` to ECS/Fargate tasks and GKE jobs.

# 0.0.134 (Dec 17, 2024)
* Improve reliability of streaming deploy logs when performing a deployment.

# 0.0.133 (Dec 11, 2024)
* Added ability for users with `software_engineer` to access logs, metrics, and status.
* Added support for GCP static sites.

# 0.0.132 (Dec 08, 2024)
* Added support for pushing and deploying using Google Artifact Registry.

# 0.0.131 (Nov 21, 2024)
* Added "Deployment completed." message after streaming deployment logs.

# 0.0.130 (Nov 21, 2024)
* Created fallback when we cannot find app deployment workflow.

# 0.0.129 (Nov 12, 2024)
* Added `nullstone iac generate` command to export workspace config to an IaC file.

# 0.0.128 (Nov 05, 2024)
* Fixed nil panic when performing `nullstone iac test` without any IaC files.

# 0.0.127 (Nov 05, 2024)
* Fixed nil panic when performing `nullstone iac test` in a directory without a git repo.

# 0.0.126 (Nov 04, 2024)
* `nullstone iac test` will find IaC files with `.yml` *or* `.yaml` file extension.
* Added support for `events` in IaC files.

# 0.0.125 (Oct 25, 2024)
* `nullstone iac test` now emits previous and updated values for `module_version`, `env_variable`, `variable`, and `connection` changes.
* Eliminated diffs in `nullstone iac test` for similar values.
  * Variable values set to the same as the default
  * Connections having a missing environment id

# 0.0.124 (Oct 21, 2024)
* Fixed generation of capabilities using `workspaces select` CLI command.

# 0.0.123 (Oct 18, 2024)
* Added `nullstone iac test` command to validate Nullstone IaC files.

# 0.0.122 (Oct 01, 2024)
* Added `commitSha` when created deploy so that Nullstone can add commit info to deploy activity.
* Added detection of automation tool (e.g. CircleCI, Github Actions, Gitlab, etc.) when creating deploy.

# 0.0.121 (Jul 11, 2024)
* Updated CLI commands (`launch`, `deploy`, `plan`, `apply`, `up`, `envs up`, `envs down`) to interop with workflows.

# 0.0.120 (Apr 09, 2024)
* Added `ingress` as an option for category when generating a new module.

# 0.0.119 (Mar 25, 2024)
* Added support for AWS Batch jobs; including pushing images, deploy, and logs.

# 0.0.117 (Feb 23, 2024)
* Fixed issue where `push` and `deploy` did not find existing docker image tag due to ECR paging the image tags.

# 0.0.116 (Feb 20, 2024)
* Fixed link to run activity when running `envs up`, `plan`, `apply`, `up`.
* Added `nullstone wait` command to enable waiting for a workspace to reach `launched`.

# 0.0.115 (Feb 15, 2024)
* Provided a better mechanism for default deploy versions. This allows multiple deploys to be run from the same git commit sha.
* Always record the git commit sha on the deploy.

# 0.0.114 (Feb 15, 2024)
* Sanitizing environment name before creating in `envs new` command.

# 0.0.113 (Feb 14, 2024)
* Restoring `NULLSTONE_API_KEY` usage when running CLI commands.

# 0.0.112 (Feb 14, 2024)
* Fixed panic when user has not configured an API key.

# 0.0.111 (Jan 19, 2024)
* Fixed an issue where a Beanstalk app would sporadically use the EC2 providers for commands. (e.g. `ssh`)

# 0.0.110 (Jan 18, 2024)
* Fixed `error starting ssm session` bug when using `nullstone ssh` against AWS. (Upgraded aws sdk packages)

# 0.0.109 (Jan 17, 2024)
* Fixed bug in registration of beanstalk provider.

# 0.0.108 (Jan 16, 2024)
* Added support for `nullstone ssh` and `nullstone exec` to Elastic Beanstalk apps.

# 0.0.107 (Dec 18, 2023)
* Added log streaming support for multiple cloudwatch log groups. (Use `/*` suffix to look for multiple cloudwatch log groups)
* Moved `LogStreamer` implementations to github.com/nullstone-io/deployment-sdk.

# 0.0.106 (Nov 30, 2023)
* Added log streaming support for AWS Elastic Beanstalk.

# 0.0.105 (Nov 09, 2023)
* Added support for running `nullstone exec` for Fargate and ECS Tasks

# 0.0.104 (Jul 28, 2023)
* Fixed nil panic when specifying `--stack` that does not exist.

# 0.0.103 (Jun 07, 2023)
* Added support for `nullstone ssh` for GKE apps.
* Added support for `nullstone logs` for GKE apps.
* Fixed colorization of logs output on Windows.

# 0.0.102 (May 04, 2023)
* Fixed `nullstone --version` reporting the correct version instead of `dev`.
* Added support for `--container` when using `nullstone ssh|exec` commands for an ECS/Fargate app.

# 0.0.101 (Apr 28, 2023)
* Added `domain_fqdn` local when generating a domain module.
* Renamed `domain_name` local to `domain_dns_name` when generating a domain module.

# 0.0.100 (Apr 17, 2023)
* Added support for `cluster-namespace` on container apps.
* Dropped `service_` prefix from variables generated from `nullstone modules generate`.

# 0.0.99 (Mar 30, 2023)
* Upgraded `deployment-sdk` library to fix GCP GKE deployment support.

# 0.0.98 (Mar 29, 2023)
* Added support for `cluster-namespace` modules to module generation/creation.

# 0.0.97 (Mar 13, 2023)
* Changed `nullstone status` display format for times to emit local times using "Mon Jan _2 15:04:05 MST". 
* Changed `nullstone logs` display format for times to emit local times using "Mon Jan _2 15:04:05 MST". 

# 0.0.96 (Feb 24, 2023)
* Added `Variable.HasValue` helper function when running capability generation (`nullstone workspaces select`).

# 0.0.95 (Feb 23, 2023)
* Provide better error messages when a user is not authorized to perform an action.

# 0.0.94 (Feb 14, 2023)
* Updated the `nullstone modules generate` command to produce an updated module template.
* Support for environment variables has been updated and includes interpolation by adding the `ns_env_variables` data source.

# 0.0.93 (Feb 08, 2023)
* Nullstone modules are packaged with `.terraform.lock.hcl` and `CHANGELOG.md`. 

# 0.0.92 (Feb 02, 2023)
* Nullstone now supports the ability to queue up changes and review them before applying.
* Updated the `apply`, `plan`, and `up` commands to support pending changes.

# 0.0.91 (Jan 11, 2023)
* Added support for unversioned assets in static sites. If unversioned, assets are uploaded to the root directory.  

# 0.0.90 (Jan 06, 2023)
* Improved `nullstone ssh` to forward OS signals (e.g. `Ctrl+C`) so it does not terminate SSH tunnel.

# 0.0.89 (Dec 01, 2022)
* Fixed retrieval of module versions if none exist for a module.

# 0.0.88 (Dec 01, 2022)
* Fixed retrieval of the latest version of a module. This affected:
  * `modules publish --version=next-patch|next-build`
  * `blocks new`

# 0.0.87 (Dec 01, 2022)
* Fixed nil panic when `modules publish --version=next-patch|next-build` happens on a module with no published versions.

# 0.0.86 (Nov 07, 2022)
* Added a new `profile` command to output the current profile configuration for the CLI. Use this to help debug any unexpected results from CLI commands.
* Updated the `envs new` command to accept a new `--preview` parameter. If `--preview` is passed, the default provider and region configured for the stack will be used to configure the new preview environment.
* Added a new command `envs up` that is used to launch and deploy an entire environment.
* Added a new command `envs down` that is used to destroy an entire environment.
* Added a new command `envs delete` that is used to delete an environment once the infrastructure has been destroyed.

# 0.0.85 (Oct 21, 2022)
* Updated to account for changes in environment ordering and preview environments.
* Improved logging for runs (`up` command) and deploys (`launch` and `deploy` commands).
* Increased retry delay to 2 seconds (from 1 second) if log streaming connection fails.
* Added tracing for log streaming (use `NULLSTONE_TRACE=1`).
* Fixed nil panic when cancelling log stream that was never able to connect.

# 0.0.84 (Oct 19, 2022)
* Fixed `ssh` command for ec2 apps.
* Added helpful error message when the CLI does not support SSH for an application.

# 0.0.83 (Oct 15, 2022)
* Fixed issue when `StackName` is blank when finding an application.

# 0.0.82 (Oct 15, 2022)
* Updated `go-api-client` to adjust for changes to the Nullstone APIs.
  * Deprecated `ParentBlocks` in favor of `Connections` on Blocks/Capabilities.
  * Removed `StackName` from Blocks.

# 0.0.81 (Sep 29, 2022)
* CLI no longer prints `context canceled` when a user cancels a command.
* Updated generation of `capabilities.tf.tmpl` in application modules to generate `local.cap_modules`, `local.cap_env_vars`, & `local.cap_secrets`.
* Updated go-api-client to utilize `Namespace` and `EnvPrefix` in generation of `capabilities.tf`.

# 0.0.80 (Sep 21, 2022)
* Updated `outputs` command and deployments to use a new endpoint that references outputs from the state backend. 

# 0.0.79 (Sep 13, 2022)
* Fixed panic when running `nullstone status` on apps that do not have status support in the CLI.
* Added `--include` flag to package additional files when running `nullstone modules publish` or `nullstone modules package`.

# 0.0.78 (Aug 31, 2022)
* Fixed emitted browser URL when a plan needs approval.
* Changed `nullstone modules publish` to include `README.md` in the package.
* Changed `nullstone workspaces select` to print specific error message if unable to initialize Terraform.

# 0.0.77 (Aug 13, 2022)
* Changed deployments to run on the Nullstone servers and stream the logs through the CLI. 

# 0.0.76 (Aug 12, 2022)
* Changed `nullstone outputs` to emit like `terraform output`.
* Added `--plain` to `nullstone outputs` to emit a map of output name and output value.

# 0.0.75 (Aug 04, 2022)
* Fixed nil panic when a `plan`/`apply` received an HTTP 404 when retrieving a run configuration.

# 0.0.74 (Aug 02, 2022)
* Fixed `plan` from exiting with non-zero exit code since the plan is always "disapproved". 

# 0.0.73 (Aug 02, 2022)
* Fixed lack of error handling during `plan`/`apply`/`up` when retrieving a promotion plan.
* Switched to `gopkg.in/nullstone/go-api-client.v0` when resolving module versions by version constraint.

# 0.0.72 (Aug 02, 2022)
* When running a `plan`/`apply` with `--wait`:
  * A failed plan causes the CLI to exit with non-zero code.
  * A failed plan causes the CLI to print the error message.

# 0.0.71 (Aug 02, 2022)
* Fixed comparison of module versions when using `next-build` and `next-patch`.

# 0.0.70 (Aug 02, 2022)
* `modules publish --version=next-build|next-patch` does not consider existing versions that have build components in the version.

# 0.0.69 (Aug 01, 2022)
* Fixed `nullstone Apply` => `nullstone apply`.
* Printed Run URLs to stdout for `plan`, `apply`, and `up`.
* When running `apply`, printed message when run needs approval to proceed.

# 0.0.68 (Aug 01, 2022)
* Added `plan` command to run plans using the Nullstone engine.
* Added `apply` command to run applies (with optional `--auto-approve`) using the Nullstone engine.
* `modules publish` now emits info to stderr and emits only the new module version to stdout (if publish succeeds).
* Replaced `--version=auto` with `--version=next-patch`.
* Added `--version=next-build` that will bump the patch and append the short git commit sha as `+build`.

# 0.0.67 (Jul 29, 2022)
* Added `--wait` flag to `deploy` command that waits for the app to become healthy.
* `launch` command now performs `push`+`deploy`+`wait-healthy` instead of `push`+`deploy`+`logs`.
* Added support for elastic beanstalk apps.
* Rebuilt app providers using [nullstone-io/deployment-sdk](https://github.com/nullstone-io/deployment-sdk).

# 0.0.66 (Jul 22, 2022)
* Fixed sorting of module versions.

# 0.0.65 (Jul 21, 2022)
* Added application support for `app:container/aws/ecs:ec2`.
* Fixed `blocks new` when the selected module is an application module.
* Added `--version=auto` to `modules publish` that uses latest version and bumps the patch component.

# 0.0.64 (Jul 01, 2022)
* Fixed selection of category when running `modules generate`.

# 0.0.63 (Jun 22, 2022)
* Added support for `app:serverless/aws/lambda:container` apps.

# 0.0.62 (Jun 15, 20222)
* Updated module generation and registration to use contract-based module taxonomy.
* Renamed `modules new` to `modules register`.
* Marked `modules new` for deprecation.

# 0.0.61 (Jun 08, 2022)
* Changed `aws/lambda` provider to upload artifacts with `Content-MD5` header to work for S3 Artifacts bucket that has object lock enabled.

# 0.0.60 (Jun 07, 2022)
* Changed `aws/s3` provider to invalidate **all** content when deploying new version.

# 0.0.59 (Jun 07, 2022)
* Fixed CLI panic when `--source` directory does not exist.

# 0.0.58 (Jun 06, 2022)
* Updated terraform generation of `random_string.resource_suffix` to use `numeric` instead of deprecated `number` attribute.

# 0.0.57 (May 30, 2022)
* Added generation for `domain` modules when running `modules generate`.

# 0.0.56 (May 30, 2022)
* Added `ssh` command
  * Supports ssh for `aws-fargate` and `aws-ec2` providers.
  * Support port forwarding `--forward/-L` for `aws-ec2` provider.

# 0.0.54 (May 18, 2022)
* Fixed issue with `nullstone publish` including `v` prefix in version number.

# 0.0.53 (May 10, 2022)
* Improved `nullstone up` to set variable `Value` to `Default` if `nil`.
* Added `--var` to `nullstone up` to specify Terraform variables upon launch.

# 0.0.52 (Apr 01, 2022)
* Fixed usage of `StackId` in Deploys endpoint.

# 0.0.51 (Apr 01, 2022)
* Migrated "Update AppEnvs" endpoint to new "Create Deploy" endpoint. 

# 0.0.50 (Mar 17, 2022)
* Removed use of deprecated public module endpoints.

# 0.0.49 (Mar 01, 2022)
* Fixed `up` command:
  * If an error occurs when creating the run, do not attempt to stream the logs.
  * If we are unable to stream the logs and the user cancels (Ctrl+C/Cmd+C), then kill the process.

# 0.0.48 (Feb 28, 2022)
* Added `up` command for provisioning workspaces.
  * This command will only launch workspaces that have not provisioned yet.
  * This command comes with a `--wait` flag that will stream Terraform logs from the server.

# 0.0.47 (Feb 25, 2022)
* Enhanced `modules generate`
  * `layer` is inferred from `category` unless `category=block`.
  * Added `appCategories` when generating a capability module.
  * Generating `variables.tf` for capability modules.
  * Generating `capabilities.tf`, `capabilities.tf.tmpl`, `outputs.tf` for app modules.
* Fixed `--connection` flags in `blocks new` command.
* Updated `workspaces select` command:
  * Generating `capabilities.tf` from `capabilities.tf.tmpl`.
  * If new `ns_connection` exist locally, will prompt user to select a target for the connection.

# 0.0.46 (Feb 24, 2022)
* Updated CLI to utilize new stack-based API endpoints in Nullstone API.
* Added `connections` to `.nullstone/active-workspace.yml`.

# 0.0.45 (Feb 22, 2022)
* Fixed loading of profile so that address is set to `""` if there is no profile found.

# 0.0.44 (Not released)
* Added `aws-ec2` provider for `app/server` category with support for only `exec` command to SSH into a box.
* Added `stacks new` command.
* Added `envs new` command.
* Added `blocks list` command.
* Added `blocks new` command.
* Added `modules generate` command.
* Added `modules new` command.
* Added `modules publish` command.
* Added `workspaces select` command.

# 0.0.43 (Feb 08 2022)
* Changed all commands to use flags (e.g. `nullstone [command] --app=<app> --env=<env>`) instead of positional args (e.g. `nullstone [command] <app> <env>`).

# 0.0.42 (Jan 28 2022)
* Fixed accessing public modules from a different organization.

# 0.0.41 (Jan 27 2022)
* Added `exec` command allowing user to ssh/exec command against a container for `aws-fargate` provider.

# 0.0.40 (Jan 07 2022)
* Updated `aws-fargate` provider to use `deployer` user from fargate service instead of the cluster.

# 0.0.39 (Nov 04 2021)
* Updated `launch` to tail logs from deploy time.
* Updated `logs` to default `-s` to "now".

# 0.0.35-38 (Nov 04 2021)
* Temporary updates and fixes to allow Nullstone to deploy sensitive outputs update.

# 0.0.34 (Nov 02 2021)
* Updated API client from Nullstone changes to handle sensitive module outputs.

# 0.0.33 (Oct 19 2021)
* Upgrade to go 1.17.

# 0.0.32 (Oct 13 2021)
* Fixed resolution of app module for `status` command.

# 0.0.31 (Sep 29 2021)
* Added `site/aws-s3` provider for `app/static-site` category.

# 0.0.30 (Sep 30 2021)
* Fix panic when detecting git commit sha if there is no commit sha.

# 0.0.29 (Sep 15 2021)
* Fix panic when detecting git commit sha if there is no current git repo.

# 0.0.28 (Sep 13 2021)
* Changed `--version` (`push`, `deploy`, `launch` commands) to detect git commit sha if no version is specified.

# 0.0.27 (Aug 18 2021)
* Updated API client to handle error responses consistently.

# 0.0.26 (Jul 26 2021)
* Added `status` command for app.
* Added `status` command for app+environment.

# 0.0.25 (Jun 15 2021)
* Emitting app, stack, and environment for context when running commands.

# 0.0.24 (Jun 14 2021)
* Fixed `push`/`deploy` when no stack is specified.

# 0.0.23 (Jun 14 2021)
* Added `stacks list` command.
* Added `envs list` command.

# 0.0.22 (Jun 10 2021)
* Added `logs` command to stream logs.
* Added `cloudwatch` log provider.

# 0.0.21 (May 28 2021)
* Added `aws-ecr` provider for `app/container` category that allows `push` command.

# 0.0.20 (May 25 2021)
* Fixed retrieval of environment by name.

# 0.0.19 (May 24 2021)
* Updated retrieval of module outputs to pull the last finished run instead of the last successful run.

# 0.0.18 (May 21 2021)
* Updated API client to use ID-based endpoints.

# 0.0.17 (May 12 2021)
* Added support for `main_container_name` in `aws-fargate` outputs as a way of selecting the primary container.

# 0.0.16 (May 04 2021)
* Fixed interpretation of docker image url when there is an implicit domain.

# 0.0.15 (May 03 2021)
* Added `aws-lambda` provider for `app/serverless` category.

# 0.0.14 (Apr 29 2021)
* Fixed exit code for commands.

# 0.0.13 (Apr 29 2021)
* Use tag from source image if no image tag is specified.

# 0.0.12 (Apr 29 2021)
* Fix image tag when pushing ECR image.

# 0.0.11 (Apr 27 2021)
* Updated app version when deploying app.

# 0.0.10 (Apr 19 2021)
* Initial beta release.
* Added `aws-fargate` provider for `app/container` category.
* Added profile configuration with API key support.
