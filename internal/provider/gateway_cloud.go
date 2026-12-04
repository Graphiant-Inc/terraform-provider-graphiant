package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	sdk "github.com/Graphiant-Inc/graphiant-sdk-go"
)

// Cloud connection gateway types for graphiant_gateway: aws, azure, gcp, oci.
// Each maps onto the matching field of sdk.ManaV2GatewayDetails.

// ---- Azure / GCP / OCI ------------------------------------------------------

type azureGatewayModel struct {
	MsPeeringVlanID types.Int64  `tfsdk:"ms_peering_vlan_id"`
	RoutingPolicy   types.String `tfsdk:"routing_policy"`
	ServiceKey      types.String `tfsdk:"service_key"`
}

var azureGatewayAttrTypes = map[string]attrType{
	"ms_peering_vlan_id": types.Int64Type,
	"routing_policy":     types.StringType,
	"service_key":        types.StringType,
}

type gcpGatewayModel struct {
	Description   types.String `tfsdk:"description"`
	PairingKey    types.String `tfsdk:"pairing_key"`
	RoutingPolicy types.String `tfsdk:"routing_policy"`
}

var gcpGatewayAttrTypes = map[string]attrType{
	"description":    types.StringType,
	"pairing_key":    types.StringType,
	"routing_policy": types.StringType,
}

type ociGatewayModel struct {
	Description     types.String `tfsdk:"description"`
	FastConnectOcid types.String `tfsdk:"fast_connect_ocid"`
	RoutingPolicy   types.String `tfsdk:"routing_policy"`
}

var ociGatewayAttrTypes = map[string]attrType{
	"description":       types.StringType,
	"fast_connect_ocid": types.StringType,
	"routing_policy":    types.StringType,
}

const cloudRoutingPolicyDesc = "Name of the routing policy (Graphiant filter) applied to the cloud connection."

func azureGatewayAttribute() schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Optional:    true,
		Description: "Azure ExpressRoute connection.",
		Attributes: map[string]schema.Attribute{
			"ms_peering_vlan_id": schema.Int64Attribute{Optional: true, Description: "Microsoft peering VLAN id."},
			"routing_policy":     schema.StringAttribute{Optional: true, Description: cloudRoutingPolicyDesc},
			"service_key": schema.StringAttribute{
				Optional:    true,
				Sensitive:   true,
				Description: "ExpressRoute circuit service key. Not refreshed from the API: the configured value is kept.",
			},
		},
	}
}

func gcpGatewayAttribute() schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Optional:    true,
		Description: "Google Cloud Interconnect connection.",
		Attributes: map[string]schema.Attribute{
			"description": schema.StringAttribute{Optional: true},
			"pairing_key": schema.StringAttribute{
				Optional:    true,
				Sensitive:   true,
				Description: "Interconnect pairing key. Not refreshed from the API: the configured value is kept.",
			},
			"routing_policy": schema.StringAttribute{Optional: true, Description: cloudRoutingPolicyDesc},
		},
	}
}

func ociGatewayAttribute() schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Optional:    true,
		Description: "Oracle Cloud FastConnect connection.",
		Attributes: map[string]schema.Attribute{
			"description":       schema.StringAttribute{Optional: true},
			"fast_connect_ocid": schema.StringAttribute{Optional: true, Description: "OCID of the FastConnect virtual circuit."},
			"routing_policy":    schema.StringAttribute{Optional: true, Description: cloudRoutingPolicyDesc},
		},
	}
}

func buildAzureGateway(ctx context.Context, obj types.Object) (*sdk.ManaV2AzureGatewayDetails, diag.Diagnostics) {
	if !objectKnown(obj) {
		return nil, nil
	}
	var m azureGatewayModel
	if diags := obj.As(ctx, &m, objectAsOptions); diags.HasError() {
		return nil, diags
	}
	return &sdk.ManaV2AzureGatewayDetails{
		MsPeeringVlanId: knownInt32Pointer(m.MsPeeringVlanID),
		RoutingPolicy:   knownStringPointer(m.RoutingPolicy),
		ServiceKey:      knownStringPointer(m.ServiceKey),
	}, nil
}

func buildGcpGateway(ctx context.Context, obj types.Object) (*sdk.ManaV2GcpGatewayDetails, diag.Diagnostics) {
	if !objectKnown(obj) {
		return nil, nil
	}
	var m gcpGatewayModel
	if diags := obj.As(ctx, &m, objectAsOptions); diags.HasError() {
		return nil, diags
	}
	return &sdk.ManaV2GcpGatewayDetails{
		Description:   knownStringPointer(m.Description),
		PairingKey:    knownStringPointer(m.PairingKey),
		RoutingPolicy: knownStringPointer(m.RoutingPolicy),
	}, nil
}

func buildOciGateway(ctx context.Context, obj types.Object) (*sdk.ManaV2OciGatewayDetails, diag.Diagnostics) {
	if !objectKnown(obj) {
		return nil, nil
	}
	var m ociGatewayModel
	if diags := obj.As(ctx, &m, objectAsOptions); diags.HasError() {
		return nil, diags
	}
	return &sdk.ManaV2OciGatewayDetails{
		Description:     knownStringPointer(m.Description),
		FastConnectOcid: knownStringPointer(m.FastConnectOcid),
		RoutingPolicy:   knownStringPointer(m.RoutingPolicy),
	}, nil
}

// cloudBlockPresent returns false when the block should be null in state: unset in
// configuration (outside import), or absent from the API on import.
func cloudBlockPresent(apiPresent bool, prior types.Object, importing bool) bool {
	if importing {
		return apiPresent
	}
	return !prior.IsNull()
}

func applyAzureGateway(ctx context.Context, api *sdk.ManaV2AzureGatewayDetails, prior types.Object, importing bool) (types.Object, diag.Diagnostics) {
	if !cloudBlockPresent(api != nil, prior, importing) {
		return types.ObjectNull(azureGatewayAttrTypes), nil
	}
	if api == nil {
		api = &sdk.ManaV2AzureGatewayDetails{}
	}
	var p azureGatewayModel
	if objectKnown(prior) {
		if diags := prior.As(ctx, &p, objectAsOptions); diags.HasError() {
			return types.ObjectNull(azureGatewayAttrTypes), diags
		}
	}
	keepNull := !importing
	return types.ObjectValueFrom(ctx, azureGatewayAttrTypes, azureGatewayModel{
		MsPeeringVlanID: mergeInt32(api.MsPeeringVlanId, p.MsPeeringVlanID, keepNull),
		RoutingPolicy:   mergeString(api.RoutingPolicy, p.RoutingPolicy, keepNull),
		ServiceKey:      mergeOptionalSecret(api.ServiceKey, p.ServiceKey, importing),
	})
}

func applyGcpGateway(ctx context.Context, api *sdk.ManaV2GcpGatewayDetails, prior types.Object, importing bool) (types.Object, diag.Diagnostics) {
	if !cloudBlockPresent(api != nil, prior, importing) {
		return types.ObjectNull(gcpGatewayAttrTypes), nil
	}
	if api == nil {
		api = &sdk.ManaV2GcpGatewayDetails{}
	}
	var p gcpGatewayModel
	if objectKnown(prior) {
		if diags := prior.As(ctx, &p, objectAsOptions); diags.HasError() {
			return types.ObjectNull(gcpGatewayAttrTypes), diags
		}
	}
	keepNull := !importing
	return types.ObjectValueFrom(ctx, gcpGatewayAttrTypes, gcpGatewayModel{
		Description:   mergeString(api.Description, p.Description, keepNull),
		PairingKey:    mergeOptionalSecret(api.PairingKey, p.PairingKey, importing),
		RoutingPolicy: mergeString(api.RoutingPolicy, p.RoutingPolicy, keepNull),
	})
}

func applyOciGateway(ctx context.Context, api *sdk.ManaV2OciGatewayDetails, prior types.Object, importing bool) (types.Object, diag.Diagnostics) {
	if !cloudBlockPresent(api != nil, prior, importing) {
		return types.ObjectNull(ociGatewayAttrTypes), nil
	}
	if api == nil {
		api = &sdk.ManaV2OciGatewayDetails{}
	}
	var p ociGatewayModel
	if objectKnown(prior) {
		if diags := prior.As(ctx, &p, objectAsOptions); diags.HasError() {
			return types.ObjectNull(ociGatewayAttrTypes), diags
		}
	}
	keepNull := !importing
	return types.ObjectValueFrom(ctx, ociGatewayAttrTypes, ociGatewayModel{
		Description:     mergeString(api.Description, p.Description, keepNull),
		FastConnectOcid: mergeString(api.FastConnectOcid, p.FastConnectOcid, keepNull),
		RoutingPolicy:   mergeString(api.RoutingPolicy, p.RoutingPolicy, keepNull),
	})
}

// mergeOptionalSecret is for Optional (non-Computed) secrets: the configured
// value is always kept; on import, whatever the API returns (often nothing).
func mergeOptionalSecret(api *string, prior types.String, importing bool) types.String {
	if importing {
		return types.StringPointerValue(api)
	}
	if prior.IsUnknown() {
		return types.StringNull()
	}
	return prior
}

// ---- AWS ----------------------------------------------------------------------

type awsSubnetModel struct {
	ID   types.String `tfsdk:"id"`
	Cidr types.String `tfsdk:"cidr"`
}

var awsSubnetAttrTypes = map[string]attrType{
	"id":   types.StringType,
	"cidr": types.StringType,
}

type awsVpcModel struct {
	ID      types.String `tfsdk:"id"`
	Subnets types.List   `tfsdk:"subnets"`
}

var awsVpcAttrTypes = map[string]attrType{
	"id":      types.StringType,
	"subnets": types.ListType{ElemType: types.ObjectType{AttrTypes: awsSubnetAttrTypes}},
}

type awsTransitGatewayModel struct {
	ID   types.String `tfsdk:"id"`
	Asn  types.Int64  `tfsdk:"asn"`
	Vpcs types.List   `tfsdk:"vpcs"`
}

var awsTransitGatewayAttrTypes = map[string]attrType{
	"id":   types.StringType,
	"asn":  types.Int64Type,
	"vpcs": types.ListType{ElemType: types.ObjectType{AttrTypes: awsVpcAttrTypes}},
}

type awsDirectConnectGatewayModel struct {
	ID              types.String `tfsdk:"id"`
	Name            types.String `tfsdk:"name"`
	Asn             types.Int64  `tfsdk:"asn"`
	TransitGateways types.List   `tfsdk:"transit_gateways"`
}

var awsDirectConnectGatewayAttrTypes = map[string]attrType{
	"id":               types.StringType,
	"name":             types.StringType,
	"asn":              types.Int64Type,
	"transit_gateways": types.ListType{ElemType: types.ObjectType{AttrTypes: awsTransitGatewayAttrTypes}},
}

type awsTransitConnectionModel struct {
	AccessKeyID          types.String `tfsdk:"access_key_id"`
	SecretAccessKey      types.String `tfsdk:"secret_access_key"`
	CustomerAsn          types.Int64  `tfsdk:"customer_asn"`
	Region               types.String `tfsdk:"region"`
	DirectConnectGateway types.Object `tfsdk:"direct_connect_gateway"`
}

var awsTransitConnectionAttrTypes = map[string]attrType{
	"access_key_id":          types.StringType,
	"secret_access_key":      types.StringType,
	"customer_asn":           types.Int64Type,
	"region":                 types.StringType,
	"direct_connect_gateway": types.ObjectType{AttrTypes: awsDirectConnectGatewayAttrTypes},
}

type awsAdvanceSettingsModel struct {
	AddressFamily       types.String `tfsdk:"address_family"`
	AllowedPrefixes     types.List   `tfsdk:"allowed_prefixes"`
	AmazonBgpRouterIP   types.String `tfsdk:"amazon_bgp_router_ip"`
	CustomerBgpRouterIP types.String `tfsdk:"customer_bgp_router_ip"`
	BgpAuthKey          types.String `tfsdk:"bgp_auth_key"`
	IsJumbo             types.Bool   `tfsdk:"is_jumbo"`
}

var awsAdvanceSettingsAttrTypes = map[string]attrType{
	"address_family":         types.StringType,
	"allowed_prefixes":       types.ListType{ElemType: types.StringType},
	"amazon_bgp_router_ip":   types.StringType,
	"customer_bgp_router_ip": types.StringType,
	"bgp_auth_key":           types.StringType,
	"is_jumbo":               types.BoolType,
}

type awsGatewayModel struct {
	AccountID         types.String `tfsdk:"account_id"`
	AdvanceSettings   types.Object `tfsdk:"advance_settings"`
	TransitConnection types.Object `tfsdk:"transit_connection"`
}

var awsGatewayAttrTypes = map[string]attrType{
	"account_id":         types.StringType,
	"advance_settings":   types.ObjectType{AttrTypes: awsAdvanceSettingsAttrTypes},
	"transit_connection": types.ObjectType{AttrTypes: awsTransitConnectionAttrTypes},
}

func awsGatewayAttribute() schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Optional:    true,
		Description: "AWS Direct Connect connection.",
		Attributes: map[string]schema.Attribute{
			"account_id": schema.StringAttribute{Optional: true, Description: "AWS account id that owns the Direct Connect connection."},
			"advance_settings": schema.SingleNestedAttribute{
				Optional: true,
				Attributes: map[string]schema.Attribute{
					"address_family":         schema.StringAttribute{Optional: true},
					"allowed_prefixes":       schema.ListAttribute{Optional: true, ElementType: types.StringType},
					"amazon_bgp_router_ip":   schema.StringAttribute{Optional: true},
					"customer_bgp_router_ip": schema.StringAttribute{Optional: true},
					"bgp_auth_key": schema.StringAttribute{
						Optional:    true,
						Sensitive:   true,
						Description: "BGP authentication key. Not refreshed from the API: the configured value is kept.",
					},
					"is_jumbo": schema.BoolAttribute{Optional: true, Description: "Use jumbo frames."},
				},
			},
			"transit_connection": schema.SingleNestedAttribute{
				Optional:    true,
				Description: "Direct Connect gateway / Transit Gateway attachment.",
				Attributes: map[string]schema.Attribute{
					"access_key_id": schema.StringAttribute{
						Optional:    true,
						Sensitive:   true,
						Description: "AWS access key id used to set up the attachment. Not refreshed from the API.",
					},
					"secret_access_key": schema.StringAttribute{
						Optional:    true,
						Sensitive:   true,
						Description: "AWS secret access key used to set up the attachment. Not refreshed from the API.",
					},
					"customer_asn": schema.Int64Attribute{Optional: true},
					"region":       schema.StringAttribute{Optional: true, Description: "AWS region, e.g. us-east-1."},
					"direct_connect_gateway": schema.SingleNestedAttribute{
						Optional: true,
						Description: "Direct Connect gateway and its Transit Gateway / VPC associations. transit_gateways " +
							"is not refreshed from the API outside import: the configured value is kept.",
						Attributes: map[string]schema.Attribute{
							"id":   schema.StringAttribute{Optional: true},
							"name": schema.StringAttribute{Optional: true},
							"asn":  schema.Int64Attribute{Optional: true},
							"transit_gateways": schema.ListNestedAttribute{
								Optional: true,
								NestedObject: schema.NestedAttributeObject{
									Attributes: map[string]schema.Attribute{
										"id":  schema.StringAttribute{Optional: true},
										"asn": schema.Int64Attribute{Optional: true},
										"vpcs": schema.ListNestedAttribute{
											Optional: true,
											NestedObject: schema.NestedAttributeObject{
												Attributes: map[string]schema.Attribute{
													"id": schema.StringAttribute{Optional: true},
													"subnets": schema.ListNestedAttribute{
														Optional: true,
														NestedObject: schema.NestedAttributeObject{
															Attributes: map[string]schema.Attribute{
																"id":   schema.StringAttribute{Optional: true},
																"cidr": schema.StringAttribute{Optional: true},
															},
														},
													},
												},
											},
										},
									},
								},
							},
						},
					},
				},
			},
		},
	}
}

func buildAwsGateway(ctx context.Context, obj types.Object) (*sdk.ManaV2AwsGatewayDetails, diag.Diagnostics) {
	var diags diag.Diagnostics
	if !objectKnown(obj) {
		return nil, diags
	}
	var m awsGatewayModel
	diags.Append(obj.As(ctx, &m, objectAsOptions)...)
	if diags.HasError() {
		return nil, diags
	}
	out := &sdk.ManaV2AwsGatewayDetails{AccountId: knownStringPointer(m.AccountID)}

	if objectKnown(m.AdvanceSettings) {
		var a awsAdvanceSettingsModel
		diags.Append(m.AdvanceSettings.As(ctx, &a, objectAsOptions)...)
		prefixes, d := knownStringList(ctx, a.AllowedPrefixes)
		diags.Append(d...)
		out.AdvanceSettings = &sdk.ManaV2AwsAdvanceSettings{
			AddressFamily:       knownStringPointer(a.AddressFamily),
			AllowedPrefixes:     prefixes,
			AmazonBgpRouterIp:   knownStringPointer(a.AmazonBgpRouterIP),
			CustomerBgpRouterIp: knownStringPointer(a.CustomerBgpRouterIP),
			BgpAuthKey:          knownStringPointer(a.BgpAuthKey),
			IsJumbo:             knownBoolPointer(a.IsJumbo),
		}
	}

	if objectKnown(m.TransitConnection) {
		var t awsTransitConnectionModel
		diags.Append(m.TransitConnection.As(ctx, &t, objectAsOptions)...)
		if diags.HasError() {
			return nil, diags
		}
		tc := &sdk.ManaV2AWSGatewayDetailsTransitConnection{
			CustomerAsn: knownInt32Pointer(t.CustomerAsn),
			Region:      knownStringPointer(t.Region),
		}
		if ak, sk := knownStringPointer(t.AccessKeyID), knownStringPointer(t.SecretAccessKey); ak != nil || sk != nil {
			tc.Credentials = &sdk.ManaV2AwsCredentials{AccessKeyId: ak, SecretAccessKey: sk}
		}
		if objectKnown(t.DirectConnectGateway) {
			gw, d := buildAwsDirectConnectGateway(ctx, t.DirectConnectGateway)
			diags.Append(d...)
			tc.Gateway = gw
		}
		out.TransitConnection = tc
	}
	if diags.HasError() {
		return nil, diags
	}
	return out, diags
}

func buildAwsDirectConnectGateway(ctx context.Context, obj types.Object) (*sdk.ManaV2AwsDirectConnectGateway, diag.Diagnostics) {
	var diags diag.Diagnostics
	var g awsDirectConnectGatewayModel
	diags.Append(obj.As(ctx, &g, objectAsOptions)...)
	if diags.HasError() {
		return nil, diags
	}
	out := &sdk.ManaV2AwsDirectConnectGateway{
		Id:   knownStringPointer(g.ID),
		Name: knownStringPointer(g.Name),
		Asn:  knownInt32Pointer(g.Asn),
	}
	if g.TransitGateways.IsNull() || g.TransitGateways.IsUnknown() {
		return out, diags
	}
	var tgws []awsTransitGatewayModel
	diags.Append(g.TransitGateways.ElementsAs(ctx, &tgws, false)...)
	for _, tg := range tgws {
		apiTg := sdk.ManaV2AwsTransitGateway{Id: knownStringPointer(tg.ID), Asn: knownInt32Pointer(tg.Asn)}
		if !tg.Vpcs.IsNull() && !tg.Vpcs.IsUnknown() {
			var vpcs []awsVpcModel
			diags.Append(tg.Vpcs.ElementsAs(ctx, &vpcs, false)...)
			for _, v := range vpcs {
				apiVpc := sdk.ManaV2AWSTransitGatewayVpc{Id: knownStringPointer(v.ID)}
				if !v.Subnets.IsNull() && !v.Subnets.IsUnknown() {
					var subnets []awsSubnetModel
					diags.Append(v.Subnets.ElementsAs(ctx, &subnets, false)...)
					for _, s := range subnets {
						apiVpc.Subnets = append(apiVpc.Subnets, sdk.ManaV2Subnet{Id: knownStringPointer(s.ID), Cidr: knownStringPointer(s.Cidr)})
					}
				}
				apiTg.Vpcs = append(apiTg.Vpcs, apiVpc)
			}
		}
		out.TransitGateways = append(out.TransitGateways, apiTg)
	}
	return out, diags
}

func flattenAwsTransitGateways(ctx context.Context, tgws []sdk.ManaV2AwsTransitGateway) (types.List, diag.Diagnostics) {
	var diags diag.Diagnostics
	tgType := types.ObjectType{AttrTypes: awsTransitGatewayAttrTypes}
	if tgws == nil {
		return types.ListNull(tgType), diags
	}
	out := make([]awsTransitGatewayModel, 0, len(tgws))
	for _, tg := range tgws {
		vpcs := make([]awsVpcModel, 0, len(tg.Vpcs))
		for _, v := range tg.Vpcs {
			subnets := make([]awsSubnetModel, 0, len(v.Subnets))
			for _, s := range v.Subnets {
				subnets = append(subnets, awsSubnetModel{ID: types.StringPointerValue(s.Id), Cidr: types.StringPointerValue(s.Cidr)})
			}
			sl, d := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: awsSubnetAttrTypes}, subnets)
			diags.Append(d...)
			vpcs = append(vpcs, awsVpcModel{ID: types.StringPointerValue(v.Id), Subnets: sl})
		}
		vl, d := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: awsVpcAttrTypes}, vpcs)
		diags.Append(d...)
		asn := types.Int64Null()
		if tg.Asn != nil {
			asn = types.Int64Value(int64(*tg.Asn))
		}
		out = append(out, awsTransitGatewayModel{ID: types.StringPointerValue(tg.Id), Asn: asn, Vpcs: vl})
	}
	l, d := types.ListValueFrom(ctx, tgType, out)
	diags.Append(d...)
	return l, diags
}

func applyAwsGateway(ctx context.Context, api *sdk.ManaV2AwsGatewayDetails, prior types.Object, importing bool) (types.Object, diag.Diagnostics) {
	var diags diag.Diagnostics
	if !cloudBlockPresent(api != nil, prior, importing) {
		return types.ObjectNull(awsGatewayAttrTypes), diags
	}
	if api == nil {
		api = &sdk.ManaV2AwsGatewayDetails{}
	}
	keepNull := !importing
	var p awsGatewayModel
	if objectKnown(prior) {
		diags.Append(prior.As(ctx, &p, objectAsOptions)...)
		if diags.HasError() {
			return types.ObjectNull(awsGatewayAttrTypes), diags
		}
	} else {
		p.AdvanceSettings = types.ObjectNull(awsAdvanceSettingsAttrTypes)
		p.TransitConnection = types.ObjectNull(awsTransitConnectionAttrTypes)
	}

	// advance_settings
	adv := types.ObjectNull(awsAdvanceSettingsAttrTypes)
	if (importing && api.AdvanceSettings != nil) || (!importing && !p.AdvanceSettings.IsNull()) {
		a := api.AdvanceSettings
		if a == nil {
			a = &sdk.ManaV2AwsAdvanceSettings{}
		}
		var pa awsAdvanceSettingsModel
		if objectKnown(p.AdvanceSettings) {
			diags.Append(p.AdvanceSettings.As(ctx, &pa, objectAsOptions)...)
		} else {
			pa.AllowedPrefixes = types.ListNull(types.StringType)
		}
		prefixes, d := mergeStringList(ctx, a.AllowedPrefixes, pa.AllowedPrefixes, keepNull)
		diags.Append(d...)
		obj, d2 := types.ObjectValueFrom(ctx, awsAdvanceSettingsAttrTypes, awsAdvanceSettingsModel{
			AddressFamily:       mergeString(a.AddressFamily, pa.AddressFamily, keepNull),
			AllowedPrefixes:     prefixes,
			AmazonBgpRouterIP:   mergeString(a.AmazonBgpRouterIp, pa.AmazonBgpRouterIP, keepNull),
			CustomerBgpRouterIP: mergeString(a.CustomerBgpRouterIp, pa.CustomerBgpRouterIP, keepNull),
			BgpAuthKey:          mergeOptionalSecret(a.BgpAuthKey, pa.BgpAuthKey, importing),
			IsJumbo:             mergeBool(a.IsJumbo, pa.IsJumbo, keepNull),
		})
		diags.Append(d2...)
		adv = obj
	}

	// transit_connection
	tc := types.ObjectNull(awsTransitConnectionAttrTypes)
	if (importing && api.TransitConnection != nil) || (!importing && !p.TransitConnection.IsNull()) {
		t := api.TransitConnection
		if t == nil {
			t = &sdk.ManaV2AWSGatewayDetailsTransitConnection{}
		}
		var pt awsTransitConnectionModel
		if objectKnown(p.TransitConnection) {
			diags.Append(p.TransitConnection.As(ctx, &pt, objectAsOptions)...)
		} else {
			pt.DirectConnectGateway = types.ObjectNull(awsDirectConnectGatewayAttrTypes)
		}
		var apiAK, apiSK *string
		if t.Credentials != nil {
			apiAK, apiSK = t.Credentials.AccessKeyId, t.Credentials.SecretAccessKey
		}

		dcg := types.ObjectNull(awsDirectConnectGatewayAttrTypes)
		if (importing && t.Gateway != nil) || (!importing && !pt.DirectConnectGateway.IsNull()) {
			g := t.Gateway
			if g == nil {
				g = &sdk.ManaV2AwsDirectConnectGateway{}
			}
			var pg awsDirectConnectGatewayModel
			if objectKnown(pt.DirectConnectGateway) {
				diags.Append(pt.DirectConnectGateway.As(ctx, &pg, objectAsOptions)...)
			}
			var tgws types.List
			if importing {
				l, d := flattenAwsTransitGateways(ctx, g.TransitGateways)
				diags.Append(d...)
				tgws = l
			} else {
				tgws = pg.TransitGateways
				if tgws.IsUnknown() || tgws.IsNull() {
					tgws = types.ListNull(types.ObjectType{AttrTypes: awsTransitGatewayAttrTypes})
				}
			}
			obj, d := types.ObjectValueFrom(ctx, awsDirectConnectGatewayAttrTypes, awsDirectConnectGatewayModel{
				ID:              mergeString(g.Id, pg.ID, keepNull),
				Name:            mergeString(g.Name, pg.Name, keepNull),
				Asn:             mergeInt32(g.Asn, pg.Asn, keepNull),
				TransitGateways: tgws,
			})
			diags.Append(d...)
			dcg = obj
		}

		obj, d := types.ObjectValueFrom(ctx, awsTransitConnectionAttrTypes, awsTransitConnectionModel{
			AccessKeyID:          mergeOptionalSecret(apiAK, pt.AccessKeyID, importing),
			SecretAccessKey:      mergeOptionalSecret(apiSK, pt.SecretAccessKey, importing),
			CustomerAsn:          mergeInt32(t.CustomerAsn, pt.CustomerAsn, keepNull),
			Region:               mergeString(t.Region, pt.Region, keepNull),
			DirectConnectGateway: dcg,
		})
		diags.Append(d...)
		tc = obj
	}

	if diags.HasError() {
		return types.ObjectNull(awsGatewayAttrTypes), diags
	}
	obj, d := types.ObjectValueFrom(ctx, awsGatewayAttrTypes, awsGatewayModel{
		AccountID:         mergeString(api.AccountId, p.AccountID, keepNull),
		AdvanceSettings:   adv,
		TransitConnection: tc,
	})
	diags.Append(d...)
	return obj, diags
}
