package dhcp4_test

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/wfdewith/terraform-provider-kea/internal/acctest"
)

func TestAccSubnetDataSource_byID(t *testing.T) {
	resourceName := "data.kea_dhcp4_subnet.test"

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccSubnetDataSourceConfig_byID(1),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "id", "1"),
					resource.TestCheckResourceAttr(resourceName, "subnet", "10.67.0.0/24"),
					resource.TestCheckResourceAttr(resourceName, "interface", "dummy0"),
					resource.TestCheckResourceAttrSet(resourceName, "valid_lifetime"),
					resource.TestCheckResourceAttr(resourceName, "relay.ip_addresses.#", "0"),
					resource.TestCheckResourceAttr(resourceName, "pools.#", "1"),
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "pools.*", map[string]string{
						"pool": "10.67.0.100-10.67.0.200",
					}),
					resource.TestCheckResourceAttr(resourceName, "option_data.#", "1"),
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "option_data.*", map[string]string{
						"name": "routers",
						"code": "3",
						"data": "10.67.0.1",
					}),
				),
			},
		},
	})
}

func TestAccSubnetDataSource_byPrefix(t *testing.T) {
	resourceName := "data.kea_dhcp4_subnet.test"

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccSubnetDataSourceConfig_byPrefix("10.67.1.0/24"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "id", "2"),
					resource.TestCheckResourceAttr(resourceName, "subnet", "10.67.1.0/24"),
					resource.TestCheckResourceAttr(resourceName, "interface", "dummy1"),
				),
			},
		},
	})
}

func TestAccSubnetDataSource_notFound(t *testing.T) {
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      testAccSubnetDataSourceConfig_byID(4000000000),
				ExpectError: regexp.MustCompile(`Subnet Not Found`),
			},
		},
	})
}

func testAccSubnetDataSourceConfig_byID(id int) string {
	return fmt.Sprintf(`
data "kea_dhcp4_subnet" "test" {
  id = %d
}
`, id)
}

func testAccSubnetDataSourceConfig_byPrefix(subnet string) string {
	return fmt.Sprintf(`
data "kea_dhcp4_subnet" "test" {
  subnet = %q
}
`, subnet)
}
