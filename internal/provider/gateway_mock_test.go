package provider

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// These tests run the real provider through plan/apply/refresh against an
// in-process mock of the Graphiant API (no credentials or TF_ACC needed). The
// mock behaves the way the real API plausibly does for write-only and
// server-filled fields — it allocates tunnel CIDRs, PSKs and local IKE ids,
// masks configured PSKs, drops MD5 passwords and cloud secrets, fills in
// defaults (speed, mtu) and reorders remote peers — so they check that the
// provider keeps state consistent with the plan and that a second plan is
// empty.

type mockAPI struct {
	mu        sync.Mutex
	gateway   map[string]any // last details written via POST/PUT /v1/gateways
	consumer  map[string]any // last policy written via POST /v1/extranet/b2b/matches/{id}/consumer or PUT
	gwDeleted bool
}

func newMockAPI(t *testing.T) (*mockAPI, *httptest.Server) {
	t.Helper()
	m := &mockAPI{}
	srv := httptest.NewServer(http.HandlerFunc(m.serve))
	t.Cleanup(srv.Close)
	return m, srv
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

func readJSON(r *http.Request) map[string]any {
	b, _ := io.ReadAll(r.Body)
	var out map[string]any
	_ = json.Unmarshal(b, &out)
	return out
}

// deepCopy round-trips v through JSON.
func deepCopy(v map[string]any) map[string]any {
	b, _ := json.Marshal(v)
	var out map[string]any
	_ = json.Unmarshal(b, &out)
	return out
}

var consumerGetPath = regexp.MustCompile(`^/v1/extranet/b2b/consumers/\d+$`)

func (m *mockAPI) serve(w http.ResponseWriter, r *http.Request) {
	m.mu.Lock()
	defer m.mu.Unlock()
	p := r.URL.Path
	switch {
	case r.Method == http.MethodPost && p == "/v1/gateways":
		m.gateway = readJSON(r)["details"].(map[string]any)
		m.gwDeleted = false
		writeJSON(w, map[string]any{"id": 42})
	case r.Method == http.MethodPut && p == "/v1/gateways":
		m.gateway = readJSON(r)["details"].(map[string]any)
		writeJSON(w, map[string]any{})
	case r.Method == http.MethodDelete && p == "/v1/gateways":
		m.gwDeleted = true
		writeJSON(w, map[string]any{})
	case r.Method == http.MethodGet && p == "/v1/gateways/42/details":
		if m.gateway == nil || m.gwDeleted {
			http.NotFound(w, r)
			return
		}
		writeJSON(w, map[string]any{"details": serverView(m.gateway)})
	case r.Method == http.MethodGet && p == "/v1/gateways/summary":
		writeJSON(w, map[string]any{"summaries": []any{map[string]any{
			"id": 42, "name": "gw-42", "status": "ACTIVE", "supportStatus": "SUPPORTED", "type": "ipsec",
		}}})

	case r.Method == http.MethodPost && p == "/v1/extranet/b2b/matches/5/consumer":
		m.consumer = readJSON(r)["policy"].(map[string]any)
		writeJSON(w, map[string]any{"id": 7})
	case r.Method == http.MethodPut && p == "/v1/extranet/b2b/consumers/7":
		m.consumer = readJSON(r)["policy"].(map[string]any)
		writeJSON(w, map[string]any{})
	case r.Method == http.MethodDelete && p == "/v1/extranet/b2b/consumers/7":
		m.consumer = nil
		writeJSON(w, map[string]any{})
	case r.Method == http.MethodGet && consumerGetPath.MatchString(p):
		if m.consumer == nil {
			http.NotFound(w, r)
			return
		}
		policy := deepCopy(m.consumer)
		// Return siteToSiteVpn at the top level only, and drop the
		// write-only globalObjectOps, to exercise the fallbacks.
		s2s := policy["siteToSiteVpn"]
		delete(policy, "siteToSiteVpn")
		delete(policy, "globalObjectOps")
		if s2s != nil {
			s2s = serverView(map[string]any{"ipsecGatewayPeers": s2s.(map[string]any)["ipsecGatewayPeers"],
				"regionId": s2s.(map[string]any)["regionId"], "emails": s2s.(map[string]any)["emails"]})
		}
		writeJSON(w, map[string]any{"id": 7, "matchId": 5, "status": "ACTIVE", "policy": policy, "siteToSiteVpn": s2s})
	default:
		http.Error(w, fmt.Sprintf("unexpected %s %s", r.Method, p), http.StatusNotImplemented)
	}
}

// serverView returns what the mock API reads back for written gateway-style
// details: server-filled and masked fields applied.
func serverView(written map[string]any) map[string]any {
	d := deepCopy(written)
	if _, ok := d["speed"]; !ok && d["regionId"] != nil {
		d["speed"] = "1G"
	}
	fillTunnel := func(t map[string]any, n int) {
		if t == nil {
			return
		}
		if t["insideIpv4Cidr"] == nil {
			t["insideIpv4Cidr"] = fmt.Sprintf("169.254.0.%d/30", n*4)
		}
		if t["localIkePeerIdentity"] == nil {
			t["localIkePeerIdentity"] = "198.51.100.1"
		}
		if t["psk"] == nil {
			t["psk"] = "generated-psk"
		} else {
			t["psk"] = "********"
		}
	}
	if peers, ok := d["ipsecGatewayPeers"].(map[string]any); ok {
		list, _ := peers["remotePeers"].([]any)
		for i, raw := range list {
			peer := raw.(map[string]any)
			if peer["mtu"] == nil {
				peer["mtu"] = 1500
			}
			t1, _ := peer["tunnel1"].(map[string]any)
			t2, _ := peer["tunnel2"].(map[string]any)
			fillTunnel(t1, 2*i)
			fillTunnel(t2, 2*i+1)
		}
		// Reverse the peer order.
		for i, j := 0, len(list)-1; i < j; i, j = i+1, j-1 {
			list[i], list[j] = list[j], list[i]
		}
		if routing, ok := peers["routing"].(map[string]any); ok {
			if bgp, ok := routing["bgp"].(map[string]any); ok {
				delete(bgp, "md5Password")
				if bgp["holdTimer"] == nil {
					bgp["holdTimer"] = 90
				}
			}
		}
	}
	if aws, ok := d["aws"].(map[string]any); ok {
		if tc, ok := aws["transitConnection"].(map[string]any); ok {
			delete(tc, "credentials")
		}
		if adv, ok := aws["advanceSettings"].(map[string]any); ok {
			delete(adv, "bgpAuthKey")
			adv["isJumbo"] = false
		}
	}
	if az, ok := d["azure"].(map[string]any); ok {
		delete(az, "serviceKey")
	}
	return d
}

func mockProviderConfig(url string) string {
	return fmt.Sprintf(`
provider "graphiant" {
  host         = %q
  access_token = "test-token"
}
`, url)
}

func TestMockGatewayIpsecPeers(t *testing.T) {
	skipUnitTestInGitHubActions(t)
	mock, srv := newMockAPI(t)

	cfg := func(mtu int) string {
		return mockProviderConfig(srv.URL) + fmt.Sprintf(`
resource "graphiant_gateway" "s2s" {
  region_id = 3
  vrf_id    = 100

  ipsec_gateway_peers = {
    name = "s2s-partner"
    routing = {
      bgp = {
        peer_asn       = 65275
        md5_password   = "bgp-secret"
        send_community = true
        address_families = {
          ipv4 = { inbound_policy = "in-filter" }
        }
      }
    }
    remote_peers = [
      {
        name                     = "peer-1"
        destination_address      = "0.0.0.0"
        mtu                      = %d
        remote_ike_peer_identity = "partner"
        vpn_profile              = "partner-profile"
        tunnel1 = { psk = "configured-psk" }
        tunnel2 = {}
      },
      {
        name        = "peer-2"
        vpn_profile = "partner-profile"
        tunnel1     = { inside_ipv4_cidr = "169.254.10.0/30" }
      },
    ]
  }
}
`, mtu)
	}

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: cfg(1400),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("graphiant_gateway.s2s", "id", "42"),
					resource.TestCheckNoResourceAttr("graphiant_gateway.s2s", "speed"),
					resource.TestCheckResourceAttr("graphiant_gateway.s2s", "ipsec_gateway_peers.remote_peers.0.name", "peer-1"),
					resource.TestCheckResourceAttr("graphiant_gateway.s2s", "ipsec_gateway_peers.remote_peers.0.tunnel1.psk", "configured-psk"),
					resource.TestCheckResourceAttr("graphiant_gateway.s2s", "ipsec_gateway_peers.remote_peers.0.tunnel1.inside_ipv4_cidr", "169.254.0.0/30"),
					resource.TestCheckResourceAttr("graphiant_gateway.s2s", "ipsec_gateway_peers.remote_peers.0.tunnel2.psk", "generated-psk"),
					resource.TestCheckResourceAttr("graphiant_gateway.s2s", "ipsec_gateway_peers.remote_peers.1.name", "peer-2"),
					resource.TestCheckNoResourceAttr("graphiant_gateway.s2s", "ipsec_gateway_peers.remote_peers.1.mtu"),
					resource.TestCheckResourceAttr("graphiant_gateway.s2s", "ipsec_gateway_peers.remote_peers.1.tunnel1.inside_ipv4_cidr", "169.254.10.0/30"),
					resource.TestCheckResourceAttr("graphiant_gateway.s2s", "ipsec_gateway_peers.routing.bgp.md5_password", "bgp-secret"),
					resource.TestCheckNoResourceAttr("graphiant_gateway.s2s", "ipsec_gateway_peers.routing.bgp.hold_timer"),
					resource.TestCheckResourceAttr("graphiant_gateway.s2s", "ipsec_gateway_peers.routing.bgp.address_families.ipv4.inbound_policy", "in-filter"),
					resource.TestCheckResourceAttr("graphiant_gateway.s2s", "status", "ACTIVE"),
				),
			},
			{
				// Changing one peer's MTU is an in-place update that keeps the
				// API-generated tunnel values.
				Config: cfg(1380),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("graphiant_gateway.s2s", plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("graphiant_gateway.s2s", "ipsec_gateway_peers.remote_peers.0.mtu", "1380"),
					resource.TestCheckResourceAttr("graphiant_gateway.s2s", "ipsec_gateway_peers.remote_peers.0.tunnel2.psk", "generated-psk"),
					func(*terraform.State) error {
						mock.mu.Lock()
						defer mock.mu.Unlock()
						// The update must resend the API-generated values it
						// holds in state rather than leaving them out.
						b, _ := json.Marshal(mock.gateway)
						if !strings.Contains(string(b), `"psk":"generated-psk"`) {
							return fmt.Errorf("update body did not carry the generated PSK: %s", b)
						}
						return nil
					},
				),
			},
			{
				ResourceName:  "graphiant_gateway.s2s",
				ImportState:   true,
				ImportStateId: "42",
				ImportStateCheck: func(states []*terraform.InstanceState) error {
					if len(states) != 1 {
						return fmt.Errorf("expected 1 imported state, got %d", len(states))
					}
					a := states[0].Attributes
					if a["ipsec_gateway_peers.name"] != "s2s-partner" || a["region_id"] != "3" {
						return fmt.Errorf("unexpected imported attributes: %v", a)
					}
					return nil
				},
			},
		},
	})
}

func TestMockGatewayCloud(t *testing.T) {
	skipUnitTestInGitHubActions(t)
	_, srv := newMockAPI(t)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: mockProviderConfig(srv.URL) + `
resource "graphiant_gateway" "aws" {
  region_id = 3
  vrf_id    = 100
  speed     = "1G"

  aws = {
    account_id = "123456789012"
    advance_settings = {
      allowed_prefixes = ["10.0.0.0/16"]
      bgp_auth_key     = "aws-bgp-key"
    }
    transit_connection = {
      access_key_id     = "AKIAEXAMPLE"
      secret_access_key = "aws-secret"
      customer_asn      = 64512
      region            = "us-east-1"
      direct_connect_gateway = {
        id  = "dxgw-1"
        asn = 64513
        transit_gateways = [{
          id = "tgw-1"
          vpcs = [{ id = "vpc-1", subnets = [{ id = "subnet-1", cidr = "10.0.1.0/24" }] }]
        }]
      }
    }
  }
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("graphiant_gateway.aws", "aws.transit_connection.secret_access_key", "aws-secret"),
					resource.TestCheckResourceAttr("graphiant_gateway.aws", "aws.advance_settings.bgp_auth_key", "aws-bgp-key"),
					resource.TestCheckNoResourceAttr("graphiant_gateway.aws", "aws.advance_settings.is_jumbo"),
					resource.TestCheckResourceAttr("graphiant_gateway.aws", "aws.transit_connection.direct_connect_gateway.transit_gateways.0.vpcs.0.subnets.0.cidr", "10.0.1.0/24"),
				),
			},
		},
	})
}

func TestMockGatewayOneTypeOnly(t *testing.T) {
	skipUnitTestInGitHubActions(t)
	_, srv := newMockAPI(t)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: mockProviderConfig(srv.URL) + `
resource "graphiant_gateway" "both" {
  region_id = 3
  vrf_id    = 100
  azure     = { service_key = "k" }
  aws       = { account_id = "1" }
}
`,
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`(?s)Invalid Attribute Combination`),
			},
		},
	})
}

func TestMockB2bConsumerSiteToSiteVpn(t *testing.T) {
	skipUnitTestInGitHubActions(t)
	_, srv := newMockAPI(t)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: mockProviderConfig(srv.URL) + `
resource "graphiant_b2b_consumer" "accept" {
  customer_id = 9
  match_id    = 5
  service_id  = 11

  policy = {
    consumer_lan_segments = {
      "200" = { consumer_prefixes = ["10.130.8.0/21", "10.130.24.0/21"] }
    }
    site_to_site_vpn = {
      region_id = 3
      emails    = ["noc@example.com"]
      ipsec_gateway_peers = {
        name = "partner"
        routing = {
          bgp = {
            peer_asn        = 65275
            hold_timer      = 180
            keepalive_timer = 60
            md5_password    = "bgp-secret"
            send_community  = true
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
          tunnel1 = { inside_ipv4_cidr = "169.254.0.0/30", psk = "psk-1" }
          tunnel2 = { inside_ipv4_cidr = "169.254.0.4/30", psk = "psk-2" }
        }]
      }
    }
    global_object_ops = {
      "1001" = { routing_policy_ops = { "partner-policy" = "Attach" } }
    }
  }
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("graphiant_b2b_consumer.accept", "id", "7"),
					resource.TestCheckResourceAttr("graphiant_b2b_consumer.accept", "policy.site_to_site_vpn.region_id", "3"),
					resource.TestCheckResourceAttr("graphiant_b2b_consumer.accept", "policy.site_to_site_vpn.ipsec_gateway_peers.remote_peers.0.tunnel1.psk", "psk-1"),
					resource.TestCheckResourceAttr("graphiant_b2b_consumer.accept", "policy.site_to_site_vpn.ipsec_gateway_peers.remote_peers.0.tunnel1.local_ike_peer_identity", "198.51.100.1"),
					resource.TestCheckResourceAttr("graphiant_b2b_consumer.accept", "policy.site_to_site_vpn.ipsec_gateway_peers.routing.bgp.md5_password", "bgp-secret"),
					resource.TestCheckResourceAttr("graphiant_b2b_consumer.accept", "policy.global_object_ops.1001.routing_policy_ops.partner-policy", "Attach"),
				),
			},
		},
	})
}

func TestMockGatewayIpsecSinglePeer(t *testing.T) {
	skipUnitTestInGitHubActions(t)
	_, srv := newMockAPI(t)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: mockProviderConfig(srv.URL) + `
resource "graphiant_gateway" "single" {
  region_id = 3
  vrf_id    = 100

  ipsec_gateway = {
    destination_address = "203.0.113.10"
    vpn_profile         = "default"
    routing = {
      static = { destination_prefixes = ["10.101.0.0/24"] }
    }
    tunnel1 = {
      inside_ipv4_cidr = "169.254.0.0/30"
      psk              = "secret"
    }
  }
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("graphiant_gateway.single", "ipsec_gateway.routing.static.destination_prefixes.0", "10.101.0.0/24"),
					resource.TestCheckResourceAttr("graphiant_gateway.single", "ipsec_gateway.tunnel1.psk", "secret"),
					resource.TestCheckNoResourceAttr("graphiant_gateway.single", "ipsec_gateway.tunnel2.psk"),
				),
			},
		},
	})
}
