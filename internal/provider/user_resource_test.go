package provider

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"

	"github.com/lareira/ugreen-go/client"
	"github.com/lareira/ugreen-go/users"
)

// testAccProviderFactories wires the in-process provider for acceptance
// tests, so Terraform never downloads it from the Registry.
func testAccProviderFactories() map[string]func() (tfprotov6.ProviderServer, error) {
	return map[string]func() (tfprotov6.ProviderServer, error){
		"ugreen": providerserver.NewProtocol6WithError(New("test")()),
	}
}

// TestAccUserResource exercises the full lifecycle against a real NAS. It is
// opt-in, mirrors the SDK's integration tests, and creates a uniquely
// prefixed account that it deletes again:
//
//	TF_ACC=1 UGREEN_TEST_USERS=1 \
//	UGREEN_HOST=https://nas.local:9443 UGREEN_USER=agent UGREEN_PASSWORD=... \
//	go test ./internal/provider -run TestAccUserResource
func TestAccUserResource(t *testing.T) {
	if os.Getenv("UGREEN_TEST_USERS") != "1" {
		t.Skip("set UGREEN_TEST_USERS=1 (with UGREEN_HOST/UGREEN_USER/UGREEN_PASSWORD and TF_ACC=1) to run against a real NAS")
	}

	username := fmt.Sprintf("tfuser%d", time.Now().Unix())
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProviderFactories(),
		CheckDestroy:             testAccCheckUserDestroyed(username),
		Steps: []resource.TestStep{
			{
				Config: testAccUserConfig(username, "managed by terraform", "10"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("ugreen_user.test", "username", username),
					resource.TestCheckResourceAttr("ugreen_user.test", "role", "users"),
					resource.TestCheckResourceAttr("ugreen_user.test", "description", "managed by terraform"),
					resource.TestCheckResourceAttr("ugreen_user.test", "directory_quota", "10"),
					resource.TestCheckResourceAttrSet("ugreen_user.test", "uid"),
				),
			},
			{
				Config: testAccUserConfig(username, "updated by terraform", "20"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("ugreen_user.test", "description", "updated by terraform"),
					resource.TestCheckResourceAttr("ugreen_user.test", "directory_quota", "20"),
				),
			},
			{
				ResourceName:            "ugreen_user.test",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"password"},
			},
		},
	})
}

func testAccUserConfig(username, description, quota string) string {
	return fmt.Sprintf(`
resource "ugreen_user" "test" {
  username             = %q
  password             = "Terraform-Test-Password-123!"
  description          = %q
  directory_quota      = %s
  directory_quota_unit = "GB"
  enable_home_dir      = false
}
`, username, description, quota)
}

// testAccCheckUserDestroyed reports an error when the account still exists.
func testAccCheckUserDestroyed(username string) resource.TestCheckFunc {
	return func(_ *terraform.State) error {
		c, err := acceptanceClient()
		if err != nil {
			return err
		}
		accounts, err := users.List(context.Background(), c)
		if err != nil {
			return fmt.Errorf("list users: %w", err)
		}
		for _, u := range accounts {
			if u.Username == username {
				return fmt.Errorf("user %q still exists after destroy", username)
			}
		}
		return nil
	}
}

// acceptanceClient builds a client from the same environment the provider
// uses.
func acceptanceClient() (*client.Client, error) {
	opts := []client.Option{}
	if os.Getenv("UGREEN_INSECURE") != "" {
		opts = append(opts, client.WithInsecureSkipVerify())
	}
	c, err := client.New(os.Getenv("UGREEN_HOST"), opts...)
	if err != nil {
		return nil, err
	}
	if _, err := c.Login(context.Background(), os.Getenv("UGREEN_USER"), os.Getenv("UGREEN_PASSWORD")); err != nil {
		return nil, err
	}
	return c, nil
}
