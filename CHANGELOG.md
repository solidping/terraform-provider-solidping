# Changelog

## [0.5.0](https://github.com/solidping/terraform-provider-solidping/compare/v0.4.0...v0.5.0) (2027-01-01)


### Features

* **check:** add agent_uid, quiet_incidents and slow_auto, track SolidPing v0.80.0 ([#80](https://github.com/solidping/terraform-provider-solidping/issues/80)) ([a154833](https://github.com/solidping/terraform-provider-solidping/commit/a154833c7377d908a720bc6b2548001103070894))

## [0.4.0](https://github.com/solidping/terraform-provider-solidping/compare/v0.3.0...v0.4.0) (2026-12-30)


### Features

Check templates, organization members and tokens, knowledge entries and self-hosted instance settings can now be managed from Terraform and OpenTofu. Most of this release is the work of [@matheusfenolio](https://github.com/matheusfenolio).

#### Checks

* **check-template:** manage check templates with `solidping_check_template`, create a `solidping_check` from one (`template`, `template_linked`), and read the shared ones with the `solidping_shared_check_template` and `solidping_shared_check_templates` data sources, contributed by [@matheusfenolio](https://github.com/matheusfenolio) ([#72](https://github.com/solidping/terraform-provider-solidping/issues/72)) ([9b51c5f](https://github.com/solidping/terraform-provider-solidping/commit/9b51c5fec62c303aaa5e175349ddd1c23614772e))
* **check:** `inverted` on `solidping_check` reports a met condition as down, for a port that must stay closed or a service that must stay off (SolidPing 0.76 or later) ([#73](https://github.com/solidping/terraform-provider-solidping/issues/73)) ([8d600ba](https://github.com/solidping/terraform-provider-solidping/commit/8d600bae28a12dbb0e61e03bebdb7589121f3224))

#### Organization

* **member:** manage members and their roles with `solidping_member`, and pending invitations with `solidping_invitation`, contributed by [@matheusfenolio](https://github.com/matheusfenolio) ([#70](https://github.com/solidping/terraform-provider-solidping/issues/70)) ([f3451a1](https://github.com/solidping/terraform-provider-solidping/commit/f3451a1590caf21e65ccacebef7f2afa7a1b1846))
* **org-profile:** set the organization's display name and logo with `solidping_org_profile`, contributed by [@matheusfenolio](https://github.com/matheusfenolio) ([#69](https://github.com/solidping/terraform-provider-solidping/issues/69)) ([124df1f](https://github.com/solidping/terraform-provider-solidping/commit/124df1fa9d55f9cb2cd60e4b19e05d41f6ded3fb))
* **org-settings:** raise how long the audit log is kept with `audit_retention_days` on `solidping_org_settings`, contributed by [@matheusfenolio](https://github.com/matheusfenolio) ([#61](https://github.com/solidping/terraform-provider-solidping/issues/61)) ([7b3c7b2](https://github.com/solidping/terraform-provider-solidping/commit/7b3c7b22497855ecf86bf603408561ea3424c988))
* **api-token:** create organization API tokens, with optional scopes and expiry, with `solidping_api_token`, contributed by [@matheusfenolio](https://github.com/matheusfenolio) ([#65](https://github.com/solidping/terraform-provider-solidping/issues/65)) ([6952deb](https://github.com/solidping/terraform-provider-solidping/commit/6952deb391b3262f26e54d536b41d5e46cd01843))
* **knowledge:** manage contexts, notes and runbooks with `solidping_knowledge`, contributed by [@matheusfenolio](https://github.com/matheusfenolio) ([#63](https://github.com/solidping/terraform-provider-solidping/issues/63)) ([b19e15a](https://github.com/solidping/terraform-provider-solidping/commit/b19e15a7ad5b358a4ae5dd98da87cbf78c166ea6))

#### Integrations

* **channel:** stream audit events to a `webhook`, `otlp-logs` or `syslog` channel with the `audit_stream` block of `solidping_channel`, contributed by [@matheusfenolio](https://github.com/matheusfenolio) ([#60](https://github.com/solidping/terraform-provider-solidping/issues/60)) ([292b78e](https://github.com/solidping/terraform-provider-solidping/commit/292b78e4dea092ef1446502b0904cdec39bb723b))
* **agent-token:** issue the MCP token of an external AI agent with `solidping_agent_token`, contributed by [@matheusfenolio](https://github.com/matheusfenolio) ([#64](https://github.com/solidping/terraform-provider-solidping/issues/64)) ([5ea13c3](https://github.com/solidping/terraform-provider-solidping/commit/5ea13c3e507bcc8c75b03373fc51d4337a7a1366))
* **integration-identity:** map a member to their identity on an integration, so that they can be mentioned there, with `solidping_integration_identity`, contributed by [@matheusfenolio](https://github.com/matheusfenolio) ([#67](https://github.com/solidping/terraform-provider-solidping/issues/67)) ([d027516](https://github.com/solidping/terraform-provider-solidping/commit/d0275163f967e0e8a453403824f666a80db78e46))

#### Status pages

* **status-page:** hide the recent updates and past incidents sections with `show_recent_updates` and `show_past_incidents`, contributed by [@matheusfenolio](https://github.com/matheusfenolio) ([#62](https://github.com/solidping/terraform-provider-solidping/issues/62)) ([32e6cd6](https://github.com/solidping/terraform-provider-solidping/commit/32e6cd63f931df740e6590601563cb19a78cbb23))
* **status-page:** deliver a page's incidents and notices to a webhook or Slack with `solidping_status_page_endpoint_subscriber`, contributed by [@matheusfenolio](https://github.com/matheusfenolio) ([#68](https://github.com/solidping/terraform-provider-solidping/issues/68)) ([b973cb6](https://github.com/solidping/terraform-provider-solidping/commit/b973cb6dfe2bed96075a8fc1afaa76dd75b1c7b6))
* **status-page:** create and rotate the kiosk (TV mode) token of a page with `solidping_status_page_kiosk_token`, contributed by [@matheusfenolio](https://github.com/matheusfenolio) ([#66](https://github.com/solidping/terraform-provider-solidping/issues/66)) ([4b81eb3](https://github.com/solidping/terraform-provider-solidping/commit/4b81eb36321c4e199eb84cca1bcf17b528975c43))

#### Private regions and self-hosting

* **private-region:** manage the shared key of a region with `solidping_private_region_key`, and mint agent enrollment tokens that never reach the state with the ephemeral `solidping_agent_enrollment_token`, contributed by [@matheusfenolio](https://github.com/matheusfenolio) ([#47](https://github.com/solidping/terraform-provider-solidping/issues/47)) ([e261eee](https://github.com/solidping/terraform-provider-solidping/commit/e261eee8b3c54ad8ea7fab61c276d2360100be44))
* **system:** manage server-wide parameters and the cloud region list of a self-hosted instance with `solidping_system_parameter` and `solidping_system_regions` (super admin only), contributed by [@matheusfenolio](https://github.com/matheusfenolio) ([#71](https://github.com/solidping/terraform-provider-solidping/issues/71)) ([8f7fb82](https://github.com/solidping/terraform-provider-solidping/commit/8f7fb824184c000da00573e2f7018f3014c78469))

## [0.3.0](https://github.com/solidping/terraform-provider-solidping/compare/v0.2.0...v0.3.0) (2026-12-21)


### Features

* add show_subscriptions to solidping_status_page, contributed by [@matheusfenolio](https://github.com/matheusfenolio) ([#24](https://github.com/solidping/terraform-provider-solidping/issues/24)) ([42541e8](https://github.com/solidping/terraform-provider-solidping/commit/42541e86a94d5b02c28a2a84adaa80bd824ebe83))
* **catalog:** severities, teams, event feeds, organization parameters and private regions ([#43](https://github.com/solidping/terraform-provider-solidping/issues/43)) ([d8ae337](https://github.com/solidping/terraform-provider-solidping/commit/d8ae33760ed15084a4b18640a7c5293ffbc93a25))
* check API coverage against the OpenAPI spec and close the attribute gaps ([#44](https://github.com/solidping/terraform-provider-solidping/issues/44)) ([eccd3e3](https://github.com/solidping/terraform-provider-solidping/commit/eccd3e36d81e1c6f4b4e39b82c8078a80c9fc2dc))
* **check:** check-to-channel notification routing ([#39](https://github.com/solidping/terraform-provider-solidping/issues/39)) ([21cb96e](https://github.com/solidping/terraform-provider-solidping/commit/21cb96e5fabadc68ce1eb72c9a97e67ac5453e71))
* **oncall:** escalation policies, on-call schedules and overrides ([#42](https://github.com/solidping/terraform-provider-solidping/issues/42)) ([6d17921](https://github.com/solidping/terraform-provider-solidping/commit/6d17921d232341bd30419be63a2203323aa17f16))
* **slo:** SLO and report schedules ([#41](https://github.com/solidping/terraform-provider-solidping/issues/41)) ([4ec4360](https://github.com/solidping/terraform-provider-solidping/commit/4ec43602f3e40fddca7a7a2ed546d66d8af12be0))
* **status:** status update resource ([#40](https://github.com/solidping/terraform-provider-solidping/issues/40)) ([ae125a4](https://github.com/solidping/terraform-provider-solidping/commit/ae125a4eea377140c4cc2641252d4e5e1c47a6ad))


### Bug Fixes

* don't report unknown-only list elements as duplicate status page resources, contributed by [@matheusfenolio](https://github.com/matheusfenolio) ([#23](https://github.com/solidping/terraform-provider-solidping/issues/23)) ([50c0767](https://github.com/solidping/terraform-provider-solidping/commit/50c07676dfc504c7580d00eb1e65e641daa6b532))
* **status-page:** add refresh_interval_seconds, contributed by [@matheusfenolio](https://github.com/matheusfenolio) ([#36](https://github.com/solidping/terraform-provider-solidping/issues/36)) ([2fc952c](https://github.com/solidping/terraform-provider-solidping/commit/2fc952cfabd20178caedffe94221cbd82dac4151))

## [0.2.0](https://github.com/fclairamb/terraform-provider-solidping/compare/v0.1.0...v0.2.0) (2026-12-05)


### Features

* check groups (`solidping_check_group` resource and data source), contributed by [@matheusfenolio](https://github.com/matheusfenolio) ([#13](https://github.com/fclairamb/terraform-provider-solidping/issues/13)) ([5ac3730](https://github.com/fclairamb/terraform-provider-solidping/commit/5ac37306b3fa6724f89ae215a4e2186a6b121fde))
* check dependencies on solidping_check, contributed by [@matheusfenolio](https://github.com/matheusfenolio) ([#14](https://github.com/fclairamb/terraform-provider-solidping/issues/14)) ([3182450](https://github.com/fclairamb/terraform-provider-solidping/commit/3182450b8a518dc9d3c0878f91162c093f710937))


### Bug Fixes

* **deps:** update module github.com/hashicorp/terraform-plugin-log to v0.11.0 ([#16](https://github.com/fclairamb/terraform-provider-solidping/issues/16)) ([9a38674](https://github.com/fclairamb/terraform-provider-solidping/commit/9a38674e8a56e8979228dcd186500654290c9667))

## 0.1.0 (2026-11-22)


### Features

First release of the Terraform / OpenTofu provider for SolidPing.

* Provider configuration `endpoint` / `org` / `token`, with the `SOLIDPING_ENDPOINT`, `SOLIDPING_ORG` and `SOLIDPING_TOKEN` environment fallbacks
* Resources: `solidping_check`, `solidping_channel` (every type except Slack), `solidping_status_page`, `solidping_status_page_section`, `solidping_maintenance_window`
* Data sources: `solidping_check`, `solidping_channel`, `solidping_status_page`
* `terraform import` with `org/uid` on every resource
* Secrets in `config_sensitive` / `settings_sensitive`, stored encrypted by SolidPing and never read back
