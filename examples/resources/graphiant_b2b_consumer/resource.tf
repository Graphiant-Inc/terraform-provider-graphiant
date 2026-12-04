# No import support: the API has no get-by-consumer-id endpoint (see the
# resource description), so this resource is created via Terraform and
# managed for the lifetime of the config, but cannot be imported.
#
# The consumer usually lives in a different tenant from the producer service,
# customer and match: use a second, aliased provider block for it.
resource "graphiant_b2b_consumer" "partner_accept" {
  provider = graphiant.consumer

  customer_id = graphiant_b2b_customer.partner.id
  match_id    = graphiant_b2b_match.partner_match.id
  service_id  = graphiant_b2b_producer_service.partner_peering.id

  policy = {
    sites = [{ sites = [12345] }]

    consumer_lan_segments = {
      "200" = {
        consumer_prefixes = ["10.50.0.0/16"]
      }
    }

    # Site-to-site IPsec VPN from the Graphiant gateways to the consumer's own
    # VPN devices, built as part of the acceptance.
    site_to_site_vpn = {
      region_id = 1
      emails    = ["noc@partner.example"]

      ipsec_gateway_peers = {
        name = "partner"
        routing = {
          bgp = {
            peer_asn         = 65275
            md5_password     = var.bgp_md5_password
            send_community   = true
            address_families = { ipv4 = {} }
          }
        }
        remote_peers = [{
          name                     = "peer-1"
          destination_address      = "0.0.0.0"
          mtu                      = 1400
          tcp_mss                  = 1360
          remote_ike_peer_identity = "partner"
          ike_initiator            = false
          vpn_profile              = "partner-profile"
          tunnel1                  = { inside_ipv4_cidr = "169.254.0.0/30" }
          tunnel2                  = { inside_ipv4_cidr = "169.254.0.4/30" }
        }]
      }
    }
  }
}
