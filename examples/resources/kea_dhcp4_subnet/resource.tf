# Basic subnet with a single pool
resource "kea_dhcp4_subnet" "office" {
  id     = 10
  subnet = "192.0.2.0/24"

  pools {
    pool = "192.0.2.100-192.0.2.199"
  }

  option_data {
    name = "routers"
    data = "192.0.2.1"
  }
}

# Subnet behind a relay agent with lease timers and per-pool options
resource "kea_dhcp4_subnet" "branch" {
  id             = 20
  subnet         = "198.51.100.0/24"
  valid_lifetime = 3600
  renew_timer    = 1800
  rebind_timer   = 3150

  relay = {
    ip_addresses = ["198.51.100.1"]
  }

  pools {
    pool = "198.51.100.0/25"
  }

  pools {
    pool           = "198.51.100.128/26"
    client_classes = ["voip"]

    option_data {
      name = "tftp-server-name"
      data = "198.51.100.5"
    }
  }

  option_data {
    name = "domain-name-servers"
    data = "198.51.100.2, 198.51.100.3"
  }
}
