package dhcp4_test

import (
	"context"
	"fmt"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/wfdewith/terraform-provider-kea/internal/acctest"
	"github.com/wfdewith/terraform-provider-kea/kea/keaquery"
)

func TestAccSubnet_basic(t *testing.T) {
	resourceName := "kea_dhcp4_subnet.test"

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckSubnetDestroyed(t, 100),
		Steps: []resource.TestStep{
			{
				Config: testAccSubnetConfig_basic(100, "10.68.0.0/24"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "id", "100"),
					resource.TestCheckResourceAttr(resourceName, "subnet", "10.68.0.0/24"),
					resource.TestCheckNoResourceAttr(resourceName, "valid_lifetime"),
					resource.TestCheckNoResourceAttr(resourceName, "min_valid_lifetime"),
					resource.TestCheckNoResourceAttr(resourceName, "allocator"),
					resource.TestCheckNoResourceAttr(resourceName, "interface"),
					resource.TestCheckNoResourceAttr(resourceName, "relay.%"),
				),
				PostApplyFunc: testAccCheckSubnetExists(t, 100),
			},
			{
				Config: testAccSubnetConfig_basic(100, "10.68.0.0/24"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
			},
		},
	})
}

func TestAccSubnet_parameters(t *testing.T) {
	resourceName := "kea_dhcp4_subnet.test"
	body := `
  valid_lifetime           = 3600
  min_valid_lifetime       = 1800
  max_valid_lifetime       = 7200
  renew_timer              = 900
  rebind_timer             = 1800
  match_client_id          = false
  authoritative            = true
  next_server              = "10.68.1.5"
  server_hostname          = "boot"
  boot_file_name           = "pxelinux.0"
  reservations_global      = false
  reservations_in_subnet   = true
  reservations_out_of_pool = false
  calculate_tee_times      = true
  t1_percent               = 0.4
  t2_percent               = 0.8
  cache_threshold          = 0.3
  cache_max_age            = 600
  store_extended_info      = true
  allocator                = "random"
  offer_lifetime           = 60
  ddns_send_updates        = true
  ddns_qualifying_suffix   = "example.com."
  ddns_ttl_percent         = 0.5
  hostname_char_set        = "[^A-Za-z0-9.-]"
  hostname_char_replacement = "x"
  user_context = jsonencode({
    owner = "network-team"
  })
`

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckSubnetDestroyed(t, 101),
		Steps: []resource.TestStep{
			{
				Config: testAccSubnetConfig_withBody(101, "10.68.1.0/24", body),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "valid_lifetime", "3600"),
					resource.TestCheckResourceAttr(resourceName, "min_valid_lifetime", "1800"),
					resource.TestCheckResourceAttr(resourceName, "max_valid_lifetime", "7200"),
					resource.TestCheckResourceAttr(resourceName, "t1_percent", "0.4"),
					resource.TestCheckResourceAttr(resourceName, "allocator", "random"),
					resource.TestCheckResourceAttr(resourceName, "next_server", "10.68.1.5"),
					resource.TestCheckResourceAttr(resourceName, "ddns_qualifying_suffix", "example.com."),
				),
				PostApplyFunc: testAccCheckSubnetExists(t, 101),
			},
			{
				Config: testAccSubnetConfig_withBody(101, "10.68.1.0/24", body),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
			},
		},
	})
}

func TestAccSubnet_unsetParameter(t *testing.T) {
	resourceName := "kea_dhcp4_subnet.test"

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckSubnetDestroyed(t, 102),
		Steps: []resource.TestStep{
			{
				Config: testAccSubnetConfig_withBody(102, "10.68.2.0/24", `
  valid_lifetime = 3600
`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "valid_lifetime", "3600"),
					resource.TestCheckNoResourceAttr(resourceName, "min_valid_lifetime"),
				),
			},
			{
				Config: testAccSubnetConfig_basic(102, "10.68.2.0/24"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckNoResourceAttr(resourceName, "valid_lifetime"),
				),
			},
			{
				Config: testAccSubnetConfig_basic(102, "10.68.2.0/24"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
			},
		},
	})
}

func TestAccSubnet_relay(t *testing.T) {
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckSubnetDestroyed(t, 103),
		Steps: subnetSteps(103, "10.68.3.0/24",
			`
  relay = {
    ip_addresses = ["10.68.3.1", "10.68.3.2"]
  }
`,
			`
  relay = {
    ip_addresses = []
  }
`,
			``,
		),
	})
}

func TestAccSubnet_pools(t *testing.T) {
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckSubnetDestroyed(t, 104),
		Steps: subnetSteps(104, "10.68.4.0/24",
			`
  pools {
    pool = "10.68.4.0-10.68.4.127"
  }
`,
			`
  pools {
    pool = "10.68.4.0-10.68.4.127"
  }

  pools {
    pool           = "10.68.4.128/26"
    pool_id        = 7
    client_classes = []

    option_data {
      name       = "domain-name-servers"
      data       = "0a:00:00:01"
      csv_format = false
    }

    option_data {
      name           = "routers"
      data           = "10.68.4.129"
      client_classes = []
    }
  }
`,
			`
  pools {
    pool = "10.68.4.200 - 10.68.4.210"
  }
`,
		),
	})
}

func TestAccSubnet_optionData(t *testing.T) {
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckSubnetDestroyed(t, 105),
		Steps: subnetSteps(105, "10.68.5.0/24",
			`
  client_classes = []

  option_data {
    name       = "domain-name-servers"
    data       = "0a 00 00 01"
    csv_format = false
  }

  option_data {
    name = "domain-name"
    data = "example.com"
  }

  option_data {
    code       = 224
    csv_format = false
  }
`,
			`
  client_classes              = ["a", "b"]
  evaluate_additional_classes = ["c"]

  option_data {
    name = "routers"
    data = "10.68.5.1"
  }
`,
		),
	})
}

func TestAccSubnet_optionDataClientClasses(t *testing.T) {
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckSubnetDestroyed(t, 106),
		Steps: subnetSteps(106, "10.68.6.0/24", `
  option_data {
    name           = "routers"
    data           = "10.68.6.1"
    client_classes = ["a"]
  }

  pools {
    pool = "10.68.6.100-10.68.6.110"

    option_data {
      name           = "routers"
      data           = "10.68.6.2"
      client_classes = ["b"]
    }
  }
`),
	})
}

func TestAccSubnet_update(t *testing.T) {
	resourceName := "kea_dhcp4_subnet.test"

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckSubnetDestroyed(t, 107),
		Steps: []resource.TestStep{
			{
				Config:        testAccSubnetConfig_basic(107, "10.68.7.0/24"),
				PostApplyFunc: testAccCheckSubnetExists(t, 107),
			},
			{
				Config: testAccSubnetConfig_basic(107, "10.68.8.0/24"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.TestCheckResourceAttr(resourceName, "subnet", "10.68.8.0/24"),
			},
			{
				Config: testAccSubnetConfig_basic(108, "10.68.8.0/24"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionDestroyBeforeCreate),
					},
				},
				PostApplyFunc: func() {
					testAccCheckSubnetGone(t, 107)()
					testAccCheckSubnetExists(t, 108)()
				},
			},
		},
	})
}

func TestAccSubnet_disappears(t *testing.T) {
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckSubnetDestroyed(t, 109),
		Steps: []resource.TestStep{
			{
				Config:        testAccSubnetConfig_basic(109, "10.68.9.0/24"),
				PostApplyFunc: testAccDeleteSubnet(t, 109),
			},
			{
				RefreshState:       true,
				ExpectNonEmptyPlan: true,
			},
		},
	})
}

func TestAccSubnet_import(t *testing.T) {
	resourceName := "kea_dhcp4_subnet.test"

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckSubnetDestroyed(t, 110),
		Steps: []resource.TestStep{
			{
				Config: testAccSubnetConfig_withBody(110, "10.68.10.0/24", `
  pools {
    pool = "10.68.10.0/25"
  }

  option_data {
    name = "routers"
    data = "10.68.10.1"
  }
`),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateId:     "110",
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccSubnet_invalidAtPlan(t *testing.T) {
	testCases := map[string]struct {
		id     int
		prefix string
		body   string
		err    string
	}{
		"ipv6_prefix": {
			id:     111,
			prefix: "2001:db8::/64",
			err:    "Invalid IPv4 CIDR String Value",
		},
		"id_zero": {
			id:     0,
			prefix: "10.68.11.0/24",
			err:    "Invalid Attribute Value",
		},
		"id_max": {
			id:     4294967295,
			prefix: "10.68.11.0/24",
			err:    "Invalid Attribute Value",
		},
		"negative_lifetime": {
			id:     111,
			prefix: "10.68.11.0/24",
			body: `
  valid_lifetime = -1
`,
			err: "Invalid Attribute Value",
		},
		"pool_id_zero": {
			id:     111,
			prefix: "10.68.11.0/24",
			body: `
  pools {
    pool    = "10.68.11.0/25"
    pool_id = 0
  }
`,
			err: "Invalid Attribute Value",
		},
		"pool_ddns_ttl_too_large": {
			id:     111,
			prefix: "10.68.11.0/24",
			body: `
  pools {
    pool     = "10.68.11.0/25"
    ddns_ttl = 4294967296
  }
`,
			err: "Invalid Attribute Value",
		},
		"invalid_pool": {
			id:     111,
			prefix: "10.68.11.0/24",
			body: `
  pools {
    pool = "10.68.11.0"
  }
`,
			err: "Invalid Pool Range",
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			resource.Test(t, resource.TestCase{
				ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
				Steps: []resource.TestStep{{
					Config:      testAccSubnetConfig_withBody(tc.id, tc.prefix, tc.body),
					PlanOnly:    true,
					ExpectError: regexp.MustCompile(tc.err),
				}},
			})
		})
	}
}

// subnetSteps applies each body, then re-applies it and asserts an empty
// plan, guarding against representation churn.
func subnetSteps(id int, prefix string, bodies ...string) []resource.TestStep {
	var steps []resource.TestStep
	for _, body := range bodies {
		cfg := testAccSubnetConfig_withBody(id, prefix, body)
		steps = append(steps,
			resource.TestStep{Config: cfg},
			resource.TestStep{
				Config: cfg,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
		)
	}
	return steps
}

func testAccCheckSubnetExists(t *testing.T, id uint32) func() {
	return func() {
		client := acctest.NewClient(t)

		subnet, err := client.GetSubnet(context.Background(), keaquery.SubnetByID(id))
		if err != nil {
			t.Fatalf("failed to get subnet: %v", err)
		}

		if subnet == nil {
			t.Fatal("subnet does not exist in Kea")
		}
	}
}

func testAccCheckSubnetGone(t *testing.T, id uint32) func() {
	return func() {
		client := acctest.NewClient(t)

		subnet, err := client.GetSubnet(context.Background(), keaquery.SubnetByID(id))
		if err != nil {
			t.Fatalf("failed to check subnet: %v", err)
		}

		if subnet != nil {
			t.Fatal("subnet still exists")
		}
	}
}

func testAccCheckSubnetDestroyed(t *testing.T, id uint32) func(*terraform.State) error {
	return func(*terraform.State) error {
		testAccCheckSubnetGone(t, id)()
		return nil
	}
}

func testAccDeleteSubnet(t *testing.T, id uint32) func() {
	return func() {
		client := acctest.NewClient(t)
		if err := client.DeleteSubnet(context.Background(), id); err != nil {
			t.Fatalf("failed to delete subnet: %v", err)
		}
	}
}

func testAccSubnetConfig_basic(id int, prefix string) string {
	return testAccSubnetConfig_withBody(id, prefix, "")
}

func testAccSubnetConfig_withBody(id int, prefix, body string) string {
	return fmt.Sprintf(`
%s

resource "kea_dhcp4_subnet" "test" {
  id     = %d
  subnet = %q
%s
}
`, acctest.ProviderConfig(), id, prefix, body)
}
