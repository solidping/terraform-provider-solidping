package provider

import (
	"context"
	"fmt"
	"os"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"

	"github.com/solidping/terraform-provider-solidping/internal/client"
)

func TestFailQuorumString(t *testing.T) {
	t.Parallel()

	for raw, want := range map[string]string{
		`"majority"`: "majority",
		`2`:          "2",
		`null`:       "default",
		``:           "default",
	} {
		if got := failQuorumString([]byte(raw)); got != want {
			t.Errorf("failQuorumString(%s) = %q, want %q", raw, got, want)
		}
	}
}

// TestAccCheckResource_behaviour covers the incident behaviour attributes: server defaults on
// create, every attribute set, then the optional ones dropped (back to their defaults).
func TestAccCheckResource_behaviour(t *testing.T) {
	suffix := acctest.RandStringFromCharSet(8, acctest.CharSetAlphaNum)
	name := "solidping_check.test"

	region := testAccFirstRegion(t)

	base := func(extra string) string {
		return testAccProviderConfig + fmt.Sprintf(`
resource "solidping_check" "test" {
  name   = "TF acc behaviour %[1]s"
  slug   = "tf-acc-behaviour-%[1]s"
  type   = "http"
  period = "00:05:00"
  config = jsonencode({ url = "https://acme.com/%[1]s" })
%[2]s
}
`, suffix, extra)
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy: checkDestroyed("solidping_check", func(ctx context.Context, api *client.Client, rs *terraform.ResourceState) error {
			_, err := api.GetCheck(ctx, rs.Primary.ID)

			return err
		}),
		Steps: []resource.TestStep{
			{
				// Nothing set: the server defaults are read back.
				Config: base(""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "degraded_enabled", "true"),
					resource.TestCheckResourceAttrSet(name, "degraded_failures"),
					resource.TestCheckResourceAttrSet(name, "flapping_window_seconds"),
					resource.TestCheckResourceAttr(name, "fail_quorum", "default"),
					resource.TestCheckResourceAttr(name, "traceroute_on_failure", "inherit"),
					resource.TestCheckNoResourceAttr(name, "region_pool"),
					resource.TestCheckNoResourceAttr(name, "region_spread"),
					resource.TestCheckNoResourceAttr(name, "reminder_interval_seconds"),
				),
			},
			{
				Config: base(fmt.Sprintf(`
  degraded_enabled         = true
  degraded_failures        = 3
  degraded_failures_window = 10
  degraded_slow            = 2
  degraded_slow_window     = 4
  slow_threshold_ms        = 1500
  fail_quorum              = "1"
  flap_backoff_factor      = 3
  flapping_window_seconds  = 3600
  max_recovery_multiplier  = 4
  region_pool              = [%q]
  region_spread            = "00:00:20"
  reminder_interval_seconds = 900
  traceroute_on_failure    = "off"
`, region)),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "degraded_failures", "3"),
					resource.TestCheckResourceAttr(name, "degraded_failures_window", "10"),
					resource.TestCheckResourceAttr(name, "degraded_slow", "2"),
					resource.TestCheckResourceAttr(name, "degraded_slow_window", "4"),
					resource.TestCheckResourceAttr(name, "slow_threshold_ms", "1500"),
					resource.TestCheckResourceAttr(name, "fail_quorum", "1"),
					resource.TestCheckResourceAttr(name, "flap_backoff_factor", "3"),
					resource.TestCheckResourceAttr(name, "flapping_window_seconds", "3600"),
					resource.TestCheckResourceAttr(name, "max_recovery_multiplier", "4"),
					resource.TestCheckResourceAttr(name, "region_pool.0", region),
					resource.TestCheckResourceAttr(name, "placement", "auto"),
					resource.TestCheckResourceAttr(name, "region_spread", "00:00:20"),
					resource.TestCheckResourceAttr(name, "reminder_interval_seconds", "900"),
					resource.TestCheckResourceAttr(name, "traceroute_on_failure", "off"),
				),
			},
			{
				ResourceName:            name,
				ImportState:             true,
				ImportStateIdFunc:       importID(name),
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"config_sensitive"},
			},
			{
				// Dropped from the configuration: the optional ones go back to their default, the
				// server-defaulted ones keep their value.
				Config: base(`
  degraded_enabled = false
  fail_quorum      = "majority"
`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "degraded_enabled", "false"),
					resource.TestCheckResourceAttr(name, "degraded_failures", "3"),
					resource.TestCheckResourceAttr(name, "fail_quorum", "majority"),
					resource.TestCheckResourceAttr(name, "traceroute_on_failure", "off"),
					resource.TestCheckNoResourceAttr(name, "region_pool"),
					resource.TestCheckNoResourceAttr(name, "region_spread"),
					resource.TestCheckNoResourceAttr(name, "reminder_interval_seconds"),
				),
			},
		},
	})
}

// TestAccCheckResource_inverted covers the inverted result: off by default, set, imported, kept when
// the configuration drops it, then turned off.
func TestAccCheckResource_inverted(t *testing.T) {
	suffix := acctest.RandStringFromCharSet(8, acctest.CharSetAlphaNum)
	name := "solidping_check.test"

	config := func(extra string) string {
		return testAccProviderConfig + fmt.Sprintf(`
resource "solidping_check" "test" {
  name   = "TF acc inverted %[1]s"
  slug   = "tf-acc-inverted-%[1]s"
  type   = "tcp"
  period = "00:05:00"
  config = jsonencode({ host = "acme.com", port = 23 })
%[2]s
}
`, suffix, extra)
	}

	skip := func() (bool, error) { return !serverAtLeast(0, 76), nil }

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy: checkDestroyed("solidping_check", func(ctx context.Context, api *client.Client, rs *terraform.ResourceState) error {
			_, err := api.GetCheck(ctx, rs.Primary.ID)

			return err
		}),
		Steps: []resource.TestStep{
			{
				Config: config(""),
				Check:  resource.TestCheckResourceAttr(name, "inverted", "false"),
			},
			{
				SkipFunc: skip,
				Config:   config("  inverted = true"),
				Check:    resource.TestCheckResourceAttr(name, "inverted", "true"),
			},
			{
				SkipFunc:                skip,
				ResourceName:            name,
				ImportState:             true,
				ImportStateIdFunc:       importID(name),
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"config_sensitive"},
			},
			{
				SkipFunc: skip,
				Config:   config(""),
				Check:    resource.TestCheckResourceAttr(name, "inverted", "true"),
			},
			{
				SkipFunc: skip,
				Config:   config("  inverted = false"),
				Check:    resource.TestCheckResourceAttr(name, "inverted", "false"),
			},
		},
	})
}

// TestAccCheckResource_slowRule covers the two exclusive forms of the slow rule: each one set after
// the other resets it on the server, and the plan has to say so.
func TestAccCheckResource_slowRule(t *testing.T) {
	name := "solidping_check.test"
	config := testAccBehaviourConfig("slow", acctest.RandStringFromCharSet(8, acctest.CharSetAlphaNum))
	skip := func() (bool, error) { return !serverAtLeast(0, 79), nil }

	rule := func(threshold, auto string) resource.TestCheckFunc {
		return resource.ComposeAggregateTestCheckFunc(
			resource.TestCheckResourceAttr(name, "slow_threshold_ms", threshold),
			resource.TestCheckResourceAttr(name, "slow_auto", auto),
		)
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckDestroyed(),
		Steps: []resource.TestStep{
			{
				Config:      config("  slow_threshold_ms = 1500\n  slow_auto = true"),
				ExpectError: regexp.MustCompile("Conflicting slow rules"),
			},
			{SkipFunc: skip, Config: config(""), Check: rule("0", "true")},
			{SkipFunc: skip, Config: config("  slow_threshold_ms = 1500"), Check: rule("1500", "false")},
			{SkipFunc: skip, Config: config(""), Check: rule("1500", "false")},
			{SkipFunc: skip, Config: config("  slow_auto = true"), Check: rule("0", "true")},
			{
				SkipFunc:                skip,
				ResourceName:            name,
				ImportState:             true,
				ImportStateIdFunc:       importID(name),
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"config_sensitive"},
			},
			{SkipFunc: skip, Config: config("  slow_threshold_ms = 0"), Check: rule("0", "true")},
			{SkipFunc: skip, Config: config("  slow_auto = false"), Check: rule("0", "false")},
		},
	})
}

// TestAccCheckResource_quietIncidents covers the quiet incidents: off by default, set, imported, kept
// when the configuration drops it, then turned off.
func TestAccCheckResource_quietIncidents(t *testing.T) {
	name := "solidping_check.test"
	config := testAccBehaviourConfig("quiet", acctest.RandStringFromCharSet(8, acctest.CharSetAlphaNum))
	skip := func() (bool, error) { return !serverAtLeast(0, 80), nil }
	quiet := func(value string) resource.TestCheckFunc {
		return resource.TestCheckResourceAttr(name, "quiet_incidents", value)
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckDestroyed(),
		Steps: []resource.TestStep{
			{Config: config(""), Check: quiet("false")},
			{SkipFunc: skip, Config: config("  quiet_incidents = true"), Check: quiet("true")},
			{
				SkipFunc:                skip,
				ResourceName:            name,
				ImportState:             true,
				ImportStateIdFunc:       importID(name),
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"config_sensitive"},
			},
			{SkipFunc: skip, Config: config(""), Check: quiet("true")},
			{SkipFunc: skip, Config: config("  quiet_incidents = false"), Check: quiet("false")},
		},
	})
}

// TestPutBehaviour_agentUID covers the payload of agent_uid: an acceptance test would need an
// enrolled agent. Dropping it sends null, which puts the check back to any agent.
func TestPutBehaviour_agentUID(t *testing.T) {
	const agent = "0b0e1c52-4d3a-4f0e-9d57-2f1f6a3c9b11"

	set := &checkBehaviourModel{AgentUID: types.StringValue(agent)}
	unset := &checkBehaviourModel{}

	tests := map[string]struct {
		config, state *checkBehaviourModel
		sent          bool
		want          any
	}{
		"create without":  {config: unset},
		"create with":     {config: set, sent: true, want: agent},
		"update to set":   {config: set, state: unset, sent: true, want: agent},
		"update to unset": {config: unset, state: set, sent: true, want: nil},
		"never set":       {config: unset, state: unset},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			var diags diag.Diagnostics

			body := client.Payload{}
			putBehaviour(context.Background(), body, tt.config, tt.state, &diags)

			got, sent := body["agentUid"]
			if diags.HasError() || sent != tt.sent || got != tt.want {
				t.Errorf("agentUid = %v (sent %t), want %v (sent %t), diagnostics %v", got, sent, tt.want, tt.sent, diags)
			}
		})
	}

	var (
		diags diag.Diagnostics
		model checkBehaviourModel
	)

	uid := agent
	model.applyBehaviour(context.Background(), &client.Check{AgentUID: &uid}, &diags)

	if model.AgentUID.ValueString() != agent {
		t.Errorf("agent_uid = %v, want %s", model.AgentUID, agent)
	}

	model.applyBehaviour(context.Background(), &client.Check{}, &diags)

	if !model.AgentUID.IsNull() {
		t.Errorf("agent_uid = %v, want null", model.AgentUID)
	}
}

// testAccBehaviourConfig returns a function that renders a TCP check with extra attributes.
func testAccBehaviourConfig(kind, suffix string) func(extra string) string {
	return func(extra string) string {
		return testAccProviderConfig + fmt.Sprintf(`
resource "solidping_check" "test" {
  name   = "TF acc %[1]s %[2]s"
  slug   = "tf-acc-%[1]s-%[2]s"
  type   = "tcp"
  period = "00:05:00"
  config = jsonencode({ host = "acme.com", port = 23 })
%[3]s
}
`, kind, suffix, extra)
	}
}

func testAccCheckDestroyed() resource.TestCheckFunc {
	return checkDestroyed("solidping_check", func(ctx context.Context, api *client.Client, rs *terraform.ResourceState) error {
		_, err := api.GetCheck(ctx, rs.Primary.ID)

		return err
	})
}

// testAccFirstRegion returns the slug of a cloud region of the test server.
func testAccFirstRegion(t *testing.T) string {
	t.Helper()

	if os.Getenv("TF_ACC") == "" {
		t.Skip("acceptance test: TF_ACC is not set")
	}

	testAccPreCheck(t)

	regions, err := testAccClient().ListRegions(context.Background())
	if err != nil {
		t.Fatalf("listing the regions: %v", err)
	}

	for _, r := range regions {
		if r.Slug != "" && r.Slug[0] != '@' {
			return r.Slug
		}
	}

	t.Skip("the test server has no cloud region")

	return ""
}
