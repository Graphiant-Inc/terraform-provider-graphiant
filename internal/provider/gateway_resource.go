package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework-validators/resourcevalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

	sdk "github.com/Graphiant-Inc/graphiant-sdk-go"
)

var (
	_ resource.Resource                     = &gatewayResource{}
	_ resource.ResourceWithConfigure        = &gatewayResource{}
	_ resource.ResourceWithImportState      = &gatewayResource{}
	_ resource.ResourceWithConfigValidators = &gatewayResource{}
)

func NewGatewayResource() resource.Resource {
	return &gatewayResource{}
}

type gatewayResource struct {
	pd *providerData
}

type ipsecGatewayModel struct {
	DestinationAddress    types.String `tfsdk:"destination_address"`
	IkeInitiator          types.Bool   `tfsdk:"ike_initiator"`
	Mtu                   types.Int64  `tfsdk:"mtu"`
	Name                  types.String `tfsdk:"name"`
	RemoteIkePeerIdentity types.String `tfsdk:"remote_ike_peer_identity"`
	TcpMss                types.Int64  `tfsdk:"tcp_mss"`
	VpnProfile            types.String `tfsdk:"vpn_profile"`
	Routing               types.Object `tfsdk:"routing"`
	Tunnel1               types.Object `tfsdk:"tunnel1"`
	Tunnel2               types.Object `tfsdk:"tunnel2"`
}

var ipsecGatewayAttrTypes = map[string]attrType{
	"destination_address":      types.StringType,
	"ike_initiator":            types.BoolType,
	"mtu":                      types.Int64Type,
	"name":                     types.StringType,
	"remote_ike_peer_identity": types.StringType,
	"tcp_mss":                  types.Int64Type,
	"vpn_profile":              types.StringType,
	"routing":                  types.ObjectType{AttrTypes: ipsecRoutingAttrTypes},
	"tunnel1":                  types.ObjectType{AttrTypes: ipsecTunnelAttrTypes},
	"tunnel2":                  types.ObjectType{AttrTypes: ipsecTunnelAttrTypes},
}

type gatewayResourceModel struct {
	ID                types.String `tfsdk:"id"`
	RegionID          types.Int64  `tfsdk:"region_id"`
	VrfID             types.Int64  `tfsdk:"vrf_id"`
	Speed             types.String `tfsdk:"speed"`
	Description       types.String `tfsdk:"description"`
	IpsecGateway      types.Object `tfsdk:"ipsec_gateway"`
	IpsecGatewayPeers types.Object `tfsdk:"ipsec_gateway_peers"`
	Aws               types.Object `tfsdk:"aws"`
	Azure             types.Object `tfsdk:"azure"`
	Gcp               types.Object `tfsdk:"gcp"`
	Oci               types.Object `tfsdk:"oci"`
	Name              types.String `tfsdk:"name"`
	Status            types.String `tfsdk:"status"`
	SupportStatus     types.String `tfsdk:"support_status"`
	Type              types.String `tfsdk:"type"`
}

func (r *gatewayResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_gateway"
}

func (r *gatewayResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "A Graphiant gateway service: a site-to-site IPsec VPN gateway (ipsec_gateway_peers, or the " +
			"single-peer ipsec_gateway) or a cloud connection gateway (aws, azure, gcp or oci). Set at most one of " +
			"those blocks. Secrets (PSKs, BGP MD5 password, cloud keys and credentials) are write-only on the API " +
			"side, so the configured values are kept in state rather than refreshed; tunnel inside CIDRs, local IKE " +
			"identity and PSK are filled in by the API when left unset.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"region_id": schema.Int64Attribute{
				Required: true,
			},
			"vrf_id": schema.Int64Attribute{
				Required:    true,
				Description: "Segment (VRF) this gateway is associated with.",
			},
			"speed": schema.StringAttribute{
				Optional: true,
			},
			"description": schema.StringAttribute{
				Optional: true,
			},
			"name": schema.StringAttribute{
				Computed: true,
			},
			"status": schema.StringAttribute{
				Computed: true,
			},
			"support_status": schema.StringAttribute{
				Computed: true,
			},
			"type": schema.StringAttribute{
				Computed: true,
			},
			"ipsec_gateway": schema.SingleNestedAttribute{
				Optional:    true,
				Description: "Single-peer site-to-site IPsec VPN. For new configurations prefer ipsec_gateway_peers.",
				Attributes: map[string]schema.Attribute{
					"destination_address":      schema.StringAttribute{Optional: true},
					"ike_initiator":            schema.BoolAttribute{Optional: true},
					"mtu":                      schema.Int64Attribute{Optional: true},
					"name":                     schema.StringAttribute{Optional: true},
					"remote_ike_peer_identity": schema.StringAttribute{Optional: true},
					"tcp_mss":                  schema.Int64Attribute{Optional: true},
					"vpn_profile":              schema.StringAttribute{Optional: true},
					"routing":                  ipsecRoutingAttribute(),
					"tunnel1":                  ipsecTunnelAttribute(),
					"tunnel2":                  ipsecTunnelAttribute(),
				},
			},
			"ipsec_gateway_peers": ipsecGatewayPeersAttribute("Site-to-site IPsec VPN with one or more remote peers " +
				"(the Portal's multi-peer IPsec gateway). Routing is shared across all peers."),
			"aws":   awsGatewayAttribute(),
			"azure": azureGatewayAttribute(),
			"gcp":   gcpGatewayAttribute(),
			"oci":   ociGatewayAttribute(),
		},
	}
}

func (r *gatewayResource) ConfigValidators(ctx context.Context) []resource.ConfigValidator {
	return []resource.ConfigValidator{
		resourcevalidator.Conflicting(
			path.MatchRoot("ipsec_gateway"),
			path.MatchRoot("ipsec_gateway_peers"),
			path.MatchRoot("aws"),
			path.MatchRoot("azure"),
			path.MatchRoot("gcp"),
			path.MatchRoot("oci"),
		),
	}
}

func (r *gatewayResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.pd = configurePD(req.ProviderData, &resp.Diagnostics)
}

func (m *gatewayResourceModel) buildDetails(ctx context.Context) (*sdk.ManaV2GatewayDetails, diag.Diagnostics) {
	var diags diag.Diagnostics
	details := &sdk.ManaV2GatewayDetails{
		RegionId:    int32PtrFromInt64(m.RegionID),
		VrfId:       m.VrfID.ValueInt64Pointer(),
		Speed:       m.Speed.ValueStringPointer(),
		Description: m.Description.ValueStringPointer(),
	}

	if objectKnown(m.IpsecGateway) {
		var ig ipsecGatewayModel
		diags.Append(m.IpsecGateway.As(ctx, &ig, objectAsOptions)...)
		if diags.HasError() {
			return nil, diags
		}
		tunnel1, d1 := buildIpsecTunnel(ctx, ig.Tunnel1)
		diags.Append(d1...)
		tunnel2, d2 := buildIpsecTunnel(ctx, ig.Tunnel2)
		diags.Append(d2...)
		routing, d3 := buildIpsecRouting(ctx, ig.Routing)
		diags.Append(d3...)
		if diags.HasError() {
			return nil, diags
		}
		details.IpsecGateway = &sdk.ManaV2IPsecGatewayDetails{
			DestinationAddress:    ig.DestinationAddress.ValueStringPointer(),
			IkeInitiator:          ig.IkeInitiator.ValueBoolPointer(),
			Mtu:                   int32PtrFromInt64(ig.Mtu),
			Name:                  ig.Name.ValueStringPointer(),
			RemoteIkePeerIdentity: ig.RemoteIkePeerIdentity.ValueStringPointer(),
			TcpMss:                int32PtrFromInt64(ig.TcpMss),
			VpnProfile:            ig.VpnProfile.ValueStringPointer(),
			Routing:               routing,
			Tunnel1:               tunnel1,
			Tunnel2:               tunnel2,
		}
	}

	peers, d := buildIpsecGatewayPeers(ctx, m.IpsecGatewayPeers)
	diags.Append(d...)
	details.IpsecGatewayPeers = peers

	aws, d := buildAwsGateway(ctx, m.Aws)
	diags.Append(d...)
	details.Aws = aws

	azure, d := buildAzureGateway(ctx, m.Azure)
	diags.Append(d...)
	details.Azure = azure

	gcp, d := buildGcpGateway(ctx, m.Gcp)
	diags.Append(d...)
	details.Gcp = gcp

	oci, d := buildOciGateway(ctx, m.Oci)
	diags.Append(d...)
	details.Oci = oci

	if diags.HasError() {
		return nil, diags
	}
	return details, diags
}

// applyDetails refreshes the model from the API. The model's current values
// are the prior values (plan after Create/Update, state on Read); importing is
// true when there is no prior configuration to reconcile against.
func (m *gatewayResourceModel) applyDetails(ctx context.Context, details *sdk.ManaV2GatewayDetails, importing bool) diag.Diagnostics {
	var diags diag.Diagnostics
	if details.RegionId != nil {
		m.RegionID = types.Int64Value(int64(*details.RegionId))
	}
	m.VrfID = mergeInt64(details.VrfId, m.VrfID, false)
	m.Speed = mergeString(details.Speed, m.Speed, !importing)
	m.Description = mergeString(details.Description, m.Description, !importing)

	ig, d := applyIpsecGateway(ctx, details.IpsecGateway, m.IpsecGateway, importing)
	diags.Append(d...)
	m.IpsecGateway = ig

	peers, d := applyIpsecGatewayPeers(ctx, details.IpsecGatewayPeers, nullIfUnknown(m.IpsecGatewayPeers, ipsecGatewayPeersAttrTypes), importing)
	diags.Append(d...)
	m.IpsecGatewayPeers = peers

	aws, d := applyAwsGateway(ctx, details.Aws, nullIfUnknown(m.Aws, awsGatewayAttrTypes), importing)
	diags.Append(d...)
	m.Aws = aws

	azure, d := applyAzureGateway(ctx, details.Azure, nullIfUnknown(m.Azure, azureGatewayAttrTypes), importing)
	diags.Append(d...)
	m.Azure = azure

	gcp, d := applyGcpGateway(ctx, details.Gcp, nullIfUnknown(m.Gcp, gcpGatewayAttrTypes), importing)
	diags.Append(d...)
	m.Gcp = gcp

	oci, d := applyOciGateway(ctx, details.Oci, nullIfUnknown(m.Oci, ociGatewayAttrTypes), importing)
	diags.Append(d...)
	m.Oci = oci

	return diags
}

// nullIfUnknown maps an unknown object (e.g. a whole block that is unknown in
// the plan) to null so the apply helpers treat it as not configured.
func nullIfUnknown(o types.Object, attrTypes map[string]attrType) types.Object {
	if o.IsUnknown() {
		return types.ObjectNull(attrTypes)
	}
	return o
}

func applyIpsecGateway(ctx context.Context, api *sdk.ManaV2IPsecGatewayDetails, prior types.Object, importing bool) (types.Object, diag.Diagnostics) {
	var diags diag.Diagnostics
	prior = nullIfUnknown(prior, ipsecGatewayAttrTypes)
	if !importing && prior.IsNull() {
		return types.ObjectNull(ipsecGatewayAttrTypes), diags
	}
	if api == nil {
		if importing {
			return types.ObjectNull(ipsecGatewayAttrTypes), diags
		}
		api = &sdk.ManaV2IPsecGatewayDetails{}
	}
	keepNull := !importing
	var p ipsecGatewayModel
	if objectKnown(prior) {
		diags.Append(prior.As(ctx, &p, objectAsOptions)...)
		if diags.HasError() {
			return types.ObjectNull(ipsecGatewayAttrTypes), diags
		}
	} else {
		p.Routing = types.ObjectNull(ipsecRoutingAttrTypes)
		p.Tunnel1 = types.ObjectNull(ipsecTunnelAttrTypes)
		p.Tunnel2 = types.ObjectNull(ipsecTunnelAttrTypes)
	}

	routing, d := applyIpsecRouting(ctx, api.Routing, nullIfUnknown(p.Routing, ipsecRoutingAttrTypes), importing)
	diags.Append(d...)
	tunnel1, d := applyIpsecTunnel(ctx, api.Tunnel1, nullIfUnknown(p.Tunnel1, ipsecTunnelAttrTypes), importing)
	diags.Append(d...)
	tunnel2, d := applyIpsecTunnel(ctx, api.Tunnel2, nullIfUnknown(p.Tunnel2, ipsecTunnelAttrTypes), importing)
	diags.Append(d...)
	if diags.HasError() {
		return types.ObjectNull(ipsecGatewayAttrTypes), diags
	}

	obj, d := types.ObjectValueFrom(ctx, ipsecGatewayAttrTypes, ipsecGatewayModel{
		DestinationAddress:    mergeString(api.DestinationAddress, p.DestinationAddress, keepNull),
		IkeInitiator:          mergeBool(api.IkeInitiator, p.IkeInitiator, keepNull),
		Mtu:                   mergeInt32(api.Mtu, p.Mtu, keepNull),
		Name:                  mergeString(api.Name, p.Name, keepNull),
		RemoteIkePeerIdentity: mergeString(api.RemoteIkePeerIdentity, p.RemoteIkePeerIdentity, keepNull),
		TcpMss:                mergeInt32(api.TcpMss, p.TcpMss, keepNull),
		VpnProfile:            mergeString(api.VpnProfile, p.VpnProfile, keepNull),
		Routing:               routing,
		Tunnel1:               tunnel1,
		Tunnel2:               tunnel2,
	})
	diags.Append(d...)
	return obj, diags
}

func int32PtrFromInt64(v types.Int64) *int32 {
	p := v.ValueInt64Pointer()
	if p == nil {
		return nil
	}
	i := int32(*p)
	return &i
}

func (r *gatewayResource) findSummary(ctx context.Context, id string) (*sdk.ManaV2GatewaySummary, bool, diag.Diagnostics) {
	var diags diag.Diagnostics
	out, httpResp, err := r.pd.api.DefaultAPI.V1GatewaysSummaryGet(ctx).Authorization(r.pd.token).Execute()
	closeBody(httpResp)
	if err != nil {
		diags.AddError("Unable to list gateways", apiErrorDetail(err))
		return nil, false, diags
	}
	if out == nil {
		return nil, false, diags
	}
	for i := range out.Summaries {
		if int64PtrID(out.Summaries[i].Id) == id {
			return &out.Summaries[i], true, diags
		}
	}
	return nil, false, diags
}

func (m *gatewayResourceModel) applySummary(s *sdk.ManaV2GatewaySummary) {
	m.Name = types.StringPointerValue(s.Name)
	m.Status = types.StringPointerValue(s.Status)
	m.SupportStatus = types.StringPointerValue(s.SupportStatus)
	m.Type = types.StringPointerValue(s.Type)
}

// clearUnknownComputed nulls the computed summary fields when the summary
// listing doesn't include the gateway, so no unknown value is left in state.
func (m *gatewayResourceModel) clearUnknownComputed() {
	if m.Name.IsUnknown() {
		m.Name = types.StringNull()
	}
	if m.Status.IsUnknown() {
		m.Status = types.StringNull()
	}
	if m.SupportStatus.IsUnknown() {
		m.SupportStatus = types.StringNull()
	}
	if m.Type.IsUnknown() {
		m.Type = types.StringNull()
	}
}

func (r *gatewayResource) readByID(ctx context.Context, id int64) (*sdk.ManaV2GatewayDetails, bool, diag.Diagnostics) {
	var diags diag.Diagnostics
	out, httpResp, err := r.pd.api.DefaultAPI.V1GatewaysIdDetailsGet(ctx, id).Authorization(r.pd.token).Execute()
	if err != nil {
		if isNotFound(httpResp) {
			closeBody(httpResp)
			return nil, false, diags
		}
		closeBody(httpResp)
		diags.AddError("Unable to read gateway", apiErrorDetail(err))
		return nil, false, diags
	}
	closeBody(httpResp)
	if out == nil || out.Details == nil {
		return nil, false, diags
	}
	return out.Details, true, diags
}

// refresh reads the gateway's details and summary into m. It's used after
// Create and Update so values the API fills in (tunnel CIDRs, PSKs) land in
// state.
func (r *gatewayResource) refresh(ctx context.Context, m *gatewayResourceModel, id int64, importing bool) (bool, diag.Diagnostics) {
	var diags diag.Diagnostics
	details, found, d := r.readByID(ctx, id)
	diags.Append(d...)
	if diags.HasError() || !found {
		return found, diags
	}
	diags.Append(m.applyDetails(ctx, details, importing)...)
	if diags.HasError() {
		return true, diags
	}
	summary, found2, d2 := r.findSummary(ctx, m.ID.ValueString())
	diags.Append(d2...)
	if diags.HasError() {
		return true, diags
	}
	if found2 {
		m.applySummary(summary)
	}
	m.clearUnknownComputed()
	return true, diags
}

func (r *gatewayResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan gatewayResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	details, diags := plan.buildDetails(ctx)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	body := sdk.V1GatewaysPostRequest{Details: details}
	out, httpResp, err := r.pd.api.DefaultAPI.V1GatewaysPost(ctx).
		Authorization(r.pd.token).
		V1GatewaysPostRequest(body).
		Execute()
	closeBody(httpResp)
	if err != nil {
		resp.Diagnostics.AddError("Unable to create gateway", apiErrorDetail(err))
		return
	}
	if out == nil || out.Id == nil {
		resp.Diagnostics.AddError("Unable to create gateway", "API returned an empty response")
		return
	}

	plan.ID = types.StringValue(int64ID(*out.Id))

	found, diags2 := r.refresh(ctx, &plan, *out.Id, false)
	resp.Diagnostics.Append(diags2...)
	if resp.Diagnostics.HasError() {
		return
	}
	if !found {
		resp.Diagnostics.AddError("Unable to read created gateway", "gateway was created but could not be read back")
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *gatewayResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state gatewayResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id, err := parseInt64ID(state.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Invalid gateway id", err.Error())
		return
	}

	// After import only the id is in state: take every value from the API.
	importing := state.RegionID.IsNull()

	found, diags := r.refresh(ctx, &state, id, importing)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	if !found {
		resp.State.RemoveResource(ctx)
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *gatewayResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan gatewayResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	details, diags := plan.buildDetails(ctx)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	id, err := parseInt64ID(plan.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Invalid gateway id", err.Error())
		return
	}

	body := sdk.V1GatewaysPutRequest{Id: &id, Details: details}
	_, httpResp, err := r.pd.api.DefaultAPI.V1GatewaysPut(ctx).
		Authorization(r.pd.token).
		V1GatewaysPutRequest(body).
		Execute()
	closeBody(httpResp)
	if err != nil {
		resp.Diagnostics.AddError("Unable to update gateway", apiErrorDetail(err))
		return
	}

	found, diags2 := r.refresh(ctx, &plan, id, false)
	resp.Diagnostics.Append(diags2...)
	if resp.Diagnostics.HasError() {
		return
	}
	if !found {
		resp.Diagnostics.AddError("Unable to update gateway", "gateway no longer exists")
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *gatewayResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state gatewayResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id, err := parseInt64ID(state.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Invalid gateway id", err.Error())
		return
	}

	_, httpResp, err := r.pd.api.DefaultAPI.V1GatewaysDelete(ctx).Id(id).Authorization(r.pd.token).Execute()
	closeBody(httpResp)
	if err != nil {
		resp.Diagnostics.AddError("Unable to delete gateway", apiErrorDetail(err))
	}
}

func (r *gatewayResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
