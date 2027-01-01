# Slack and Discord bot integrations are created by installing the SolidPing
# app: look them up by name.
data "solidping_channel" "slack_ops" {
  name = "#ops-alerts"
}

resource "solidping_integration_identity" "alice" {
  integration_uid = data.solidping_channel.slack_ops.id
  user_uid        = "0190f3a2-8d2e-7f4c-8b66-3a5a9b2c7d8e"
  external_id     = "U123ABC"
  display_name    = "Alice"
}
