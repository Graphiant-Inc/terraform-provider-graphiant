# Site-to-site IPsec VPN gateway with one or more remote peers. Each peer gets
# tunnel1 on the first gateway device and tunnel2 on the second. Tunnel inside
# CIDRs, local IKE identity and PSKs are allocated by the API when left unset.
resource "graphiant_gateway" "s2s" {
  region_id = 1
  vrf_id    = 100

  ipsec_gateway_peers = {
    name = "s2s-partner"

    routing = {
      bgp = {
        peer_asn        = 65275
        hold_timer      = 180
        keepalive_timer = 60
        md5_password    = var.bgp_md5_password
        send_community  = true
        address_families = {
          ipv4 = { inbound_policy = "partner-in", outbound_policy = "partner-out" }
        }
      }
    }

    remote_peers = [
      {
        name                     = "peer-1"
        destination_address      = "203.0.113.10"
        mtu                      = 1400
        tcp_mss                  = 1360
        remote_ike_peer_identity = "203.0.113.10"
        ike_initiator            = false
        vpn_profile              = "partner-profile"
        tunnel1                  = { inside_ipv4_cidr = "169.254.0.0/30", psk = var.peer1_tunnel1_psk }
        tunnel2                  = { inside_ipv4_cidr = "169.254.0.4/30", psk = var.peer1_tunnel2_psk }
      },
    ]
  }
}

# Cloud connection gateway (set exactly one of aws, azure, gcp or oci).
resource "graphiant_gateway" "azure" {
  region_id = 1
  vrf_id    = 100
  speed     = "1G"

  azure = {
    service_key        = var.expressroute_service_key
    ms_peering_vlan_id = 200
    routing_policy     = "azure-routes"
  }
}
