package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"

	"github.com/solidping/terraform-provider-solidping/internal/client"
)

// Identities are only supported on Slack integrations and on Discord
// integrations in bot mode. Since SolidPing 0.81 both come only from installing
// the app, which a test cannot do: the lifecycle then runs against
// fakeIdentityServer, and TestAccIntegrationIdentityUnsupportedIntegration
// keeps the resource checked against the real API.
func TestAccIntegrationIdentityResource(t *testing.T) {
	if os.Getenv(resource.EnvTfAcc) == "" {
		t.Skipf("acceptance test: set %s=1", resource.EnvTfAcc)
	}

	testAccPreCheck(t)

	userUID := testAccUserUID(t)
	suffix := acctest.RandStringFromCharSet(8, acctest.CharSetAlphaNum)

	// Older servers accept a bot-mode Discord integration made by hand.
	integration := fmt.Sprintf(`
resource "solidping_channel" "test" {
  type     = "discord"
  name     = "TF acc identity %s"
  settings = jsonencode({ guild_id = "111111111111111111", channel_id = "222222222222222222" })
}

locals {
  integration_uid = solidping_channel.test.id
}
`, suffix)

	if serverAtLeast(0, 81) {
		const integrationUID = "0190f3a2-7c1d-7e3b-9a55-2f4f8a1b6c7d"

		t.Setenv(envEndpoint, fakeIdentityServer(t, integrationUID, userUID))

		integration = fmt.Sprintf(`
locals {
  integration_uid = %q
}
`, integrationUID)
	}

	identity := "solidping_integration_identity.test"

	config := func(externalID, displayName string) string {
		display := ""
		if displayName != "" {
			display = fmt.Sprintf("\n  display_name = %q", displayName)
		}

		return testAccProviderConfig + integration + fmt.Sprintf(`
resource "solidping_integration_identity" "test" {
  integration_uid = local.integration_uid
  user_uid        = "%[1]s"
  external_id     = "%[2]s"%[3]s
}
`, userUID, externalID, display)
	}

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckIntegrationIdentityGone(userUID),
		Steps: []resource.TestStep{
			{
				Config: config("U123ABC", "Alice Acme"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet(identity, "integration_uid"),
					resource.TestCheckResourceAttr(identity, "user_uid", userUID),
					resource.TestCheckResourceAttr(identity, "external_id", "U123ABC"),
					resource.TestCheckResourceAttr(identity, "display_name", "Alice Acme"),
					resource.TestCheckResourceAttr(identity, "status", "matched"),
					resource.TestCheckResourceAttr(identity, "source", "manual"),
					resource.TestCheckResourceAttr(identity, "email", "test@test.com"),
					resource.TestCheckResourceAttr(identity, "id", userUID),
				),
			},
			{
				ResourceName:      identity,
				ImportState:       true,
				ImportStateIdFunc: integrationIdentityImportID(identity),
				ImportStateVerify: true,
			},
			{
				// Re-map to another workspace user and drop the display name.
				Config: config("U999XYZ", ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(identity, "external_id", "U999XYZ"),
					resource.TestCheckNoResourceAttr(identity, "display_name"),
					resource.TestCheckResourceAttr(identity, "source", "manual"),
				),
			},
		},
	})
}

// TestAccIntegrationIdentityUnsupportedIntegration checks the real server's
// refusal on a webhook-mode Discord integration reaches the user.
func TestAccIntegrationIdentityUnsupportedIntegration(t *testing.T) {
	suffix := acctest.RandStringFromCharSet(8, acctest.CharSetAlphaNum)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccProviderConfig + fmt.Sprintf(`
resource "solidping_channel" "test" {
  type               = "discord"
  name               = "TF acc identity webhook %[1]s"
  settings_sensitive = jsonencode({ webhook_url = "https://discord.com/api/webhooks/1/acme" })
}

resource "solidping_integration_identity" "test" {
  integration_uid = solidping_channel.test.id
  user_uid        = "%[2]s"
  external_id     = "U123ABC"
}
`, suffix, testAccUserUID(t)),
				ExpectError: regexp.MustCompile(`Could not create the integration identity`),
			},
		},
	})
}

// fakeIdentityServer serves the identities of one bot integration with one
// member, as api/openapi.yaml describes them, and returns its URL.
func fakeIdentityServer(t *testing.T, integrationUID, userUID string) string {
	t.Helper()

	var mu sync.Mutex

	unmapped := client.IntegrationIdentity{UserUID: userUID, Email: "test@test.com", Status: "notFound"}
	current := unmapped
	list := "/api/v1/orgs/" + os.Getenv(envOrg) + "/integrations/" + integrationUID + "/identities"

	reply := func(w http.ResponseWriter, body any) {
		w.Header().Set("Content-Type", "application/json")

		if err := json.NewEncoder(w).Encode(body); err != nil {
			t.Errorf("fake server: %v", err)
		}
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET "+list, func(w http.ResponseWriter, _ *http.Request) {
		mu.Lock()
		defer mu.Unlock()

		reply(w, map[string]any{"data": []client.IntegrationIdentity{current}})
	})
	mux.HandleFunc("PUT "+list+"/"+userUID, func(w http.ResponseWriter, req *http.Request) {
		mu.Lock()
		defer mu.Unlock()

		mapped := unmapped
		if err := json.NewDecoder(req.Body).Decode(&mapped); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)

			return
		}

		mapped.Status, mapped.Source = "matched", "manual"
		current = mapped

		reply(w, current)
	})
	mux.HandleFunc("DELETE "+list+"/"+userUID, func(w http.ResponseWriter, _ *http.Request) {
		mu.Lock()
		defer mu.Unlock()

		current = unmapped

		w.WriteHeader(http.StatusNoContent)
	})

	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)

	return server.URL
}

// integrationIdentityImportID builds the `org/integrationUid/userUid` import
// address of an identity resource in the state.
func integrationIdentityImportID(name string) resource.ImportStateIdFunc {
	return func(s *terraform.State) (string, error) {
		rs, ok := s.RootModule().Resources[name]
		if !ok {
			return "", fmt.Errorf("resource %s not in state", name)
		}

		return fmt.Sprintf("%s/%s/%s",
			os.Getenv(envOrg), rs.Primary.Attributes["integration_uid"], rs.Primary.Attributes["user_uid"]), nil
	}
}

// testAccCheckIntegrationIdentityGone fails when the member still has a
// mapping on any integration of the type.
func testAccCheckIntegrationIdentityGone(userUID string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		api := testAccClient()

		for name, rs := range s.RootModule().Resources {
			if rs.Type != "solidping_integration_identity" {
				continue
			}

			identities, err := api.ListIntegrationIdentities(context.Background(), rs.Primary.Attributes["integration_uid"])
			if client.IsNotFound(err) {
				continue // the integration itself is gone.
			}

			if err != nil {
				return fmt.Errorf("%s: %w", name, err)
			}

			for _, id := range identities {
				if strings.EqualFold(id.UserUID, userUID) && id.Status != "notFound" {
					return fmt.Errorf("%s: mapping to %s still exists", name, id.ExternalID)
				}
			}
		}

		return nil
	}
}
