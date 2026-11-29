# Look up a subnet by ID
data "kea_dhcp4_subnet" "by_id" {
  id = 1
}

# Look up a subnet by prefix
data "kea_dhcp4_subnet" "by_prefix" {
  subnet = "192.0.2.0/24"
}

output "subnet_pools" {
  value = [for pool in data.kea_dhcp4_subnet.by_id.pools : pool.pool]
}

output "subnet_routers" {
  value = [for option in data.kea_dhcp4_subnet.by_prefix.option_data : option.data if option.name == "routers"]
}
