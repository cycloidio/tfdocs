package openstack

import (
	"fmt"

	"github.com/cycloidio/tfdocs/resource"
)

var (
	Resources = []*resource.Resource{

		&resource.Resource{
			Name:             "",
			Type:             "openstack_bgpvpn_network_associate_v2",
			Category:         "BGP VPN / Neutron",
			ShortDescription: `Manages a V2 BGP VPN network association resource within OpenStack.`,
			Description:      ``,
			Keywords: []string{
				"bgp",
				"vpn",
				"neutron",
				"bgpvpn",
				"network",
				"associate",
				"v2",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V2 Networking client. A Networking client is needed to create a BGP VPN network association. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used. Changing this creates a new BGP VPN network association.`,
				},
				resource.Attribute{
					Name:        "bgpvpn_id",
					Description: `(Required) The ID of the BGP VPN to which the network will be associated. Changing this creates a new BGP VPN network association`,
				},
				resource.Attribute{
					Name:        "network_id",
					Description: `(Required) The ID of the network to be associated with the BGP VPN. Changing this creates a new BGP VPN network association.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `(Optional) The ID of the project that owns the BGP VPN network association. Only administrative and users with ` + "`" + `advsvc` + "`" + ` role can specify a project ID other than their own. Changing this creates a new BGP VPN network association. ## Attributes Reference The following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "id",
					Description: `The ID of the BGP VPN network association.`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "bgpvpn_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "network_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `See Argument Reference above. ## Import BGP VPN network associations can be imported using the BGP VPN ID and BGP VPN network association ID separated by a slash, e.g.: ` + "`" + `` + "`" + `` + "`" + `hcl $ terraform import openstack_bgpvpn_network_associate_v2.association_1 2145aaa9-edaa-44fb-9815-e47a96677a72/67bb952a-f9d1-4fc8-ae84-082253a879d4 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "id",
					Description: `The ID of the BGP VPN network association.`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "bgpvpn_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "network_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `See Argument Reference above. ## Import BGP VPN network associations can be imported using the BGP VPN ID and BGP VPN network association ID separated by a slash, e.g.: ` + "`" + `` + "`" + `` + "`" + `hcl $ terraform import openstack_bgpvpn_network_associate_v2.association_1 2145aaa9-edaa-44fb-9815-e47a96677a72/67bb952a-f9d1-4fc8-ae84-082253a879d4 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_bgpvpn_port_associate_v2",
			Category:         "BGP VPN / Neutron",
			ShortDescription: `Manages a V2 BGP VPN port association resource within OpenStack.`,
			Description:      ``,
			Keywords: []string{
				"bgp",
				"vpn",
				"neutron",
				"bgpvpn",
				"port",
				"associate",
				"v2",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V2 Networking client. A Networking client is needed to create a BGP VPN port association. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used. Changing this creates a new BGP VPN port association.`,
				},
				resource.Attribute{
					Name:        "bgpvpn_id",
					Description: `(Required) The ID of the BGP VPN to which the port will be associated. Changing this creates a new BGP VPN port association.`,
				},
				resource.Attribute{
					Name:        "port_id",
					Description: `(Required) The ID of the port to be associated with the BGP VPN. Changing this creates a new BGP VPN port association.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `(Optional) The ID of the project that owns the port association. Only administrative and users with ` + "`" + `advsvc` + "`" + ` role can specify a project ID other than their own. Changing this creates a new BGP VPN port association.`,
				},
				resource.Attribute{
					Name:        "advertise_fixed_ips",
					Description: `(Optional) A boolean flag indicating whether fixed IPs should be advertised. Defaults to true.`,
				},
				resource.Attribute{
					Name:        "routes",
					Description: `(Optional) A list of dictionaries containing the following keys:`,
				},
				resource.Attribute{
					Name:        "type",
					Description: `(Required) Can be ` + "`" + `prefix` + "`" + ` or ` + "`" + `bgpvpn` + "`" + `. For the ` + "`" + `prefix` + "`" + ` type, the CIDR prefix (v4 or v6) must be specified in the ` + "`" + `prefix` + "`" + ` key. For the ` + "`" + `bgpvpn` + "`" + ` type, the BGP VPN ID must be specified in the ` + "`" + `bgpvpn_id` + "`" + ` key.`,
				},
				resource.Attribute{
					Name:        "prefix",
					Description: `(Optional) The CIDR prefix (v4 or v6) to be advertised. Required if ` + "`" + `type` + "`" + ` is ` + "`" + `prefix` + "`" + `. Conflicts with ` + "`" + `bgpvpn_id` + "`" + `.`,
				},
				resource.Attribute{
					Name:        "bgpvpn_id",
					Description: `(Optional) The ID of the BGP VPN to be advertised. Required if ` + "`" + `type` + "`" + ` is ` + "`" + `bgpvpn` + "`" + `. Conflicts with ` + "`" + `prefix` + "`" + `.`,
				},
				resource.Attribute{
					Name:        "local_pref",
					Description: `(Optional) The BGP LOCAL\_PREF value of the routes that will be advertised. ## Attributes Reference The following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "id",
					Description: `The ID of the BGP VPN port association.`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "bgpvpn_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "port_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "advertise_fixed_ips",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "routes",
					Description: `See Argument Reference above. ## Import BGP VPN port associations can be imported using the BGP VPN ID and BGP VPN port association ID separated by a slash, e.g.: ` + "`" + `` + "`" + `` + "`" + `hcl $ terraform import openstack_bgpvpn_port_associate_v2.association_1 5bb44ecf-f8fe-4d75-8fc5-313f96ee2696/8f8fc660-3f28-414e-896a-0c7c51162fcf ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "id",
					Description: `The ID of the BGP VPN port association.`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "bgpvpn_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "port_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "advertise_fixed_ips",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "routes",
					Description: `See Argument Reference above. ## Import BGP VPN port associations can be imported using the BGP VPN ID and BGP VPN port association ID separated by a slash, e.g.: ` + "`" + `` + "`" + `` + "`" + `hcl $ terraform import openstack_bgpvpn_port_associate_v2.association_1 5bb44ecf-f8fe-4d75-8fc5-313f96ee2696/8f8fc660-3f28-414e-896a-0c7c51162fcf ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_bgpvpn_router_associate_v2",
			Category:         "BGP VPN / Neutron",
			ShortDescription: `Manages a V2 BGP VPN router association resource within OpenStack.`,
			Description:      ``,
			Keywords: []string{
				"bgp",
				"vpn",
				"neutron",
				"bgpvpn",
				"router",
				"associate",
				"v2",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V2 Networking client. A Networking client is needed to create a BGP VPN router association. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used. Changing this creates a new BGP VPN router association.`,
				},
				resource.Attribute{
					Name:        "bgpvpn_id",
					Description: `(Required) The ID of the BGP VPN to which the router will be associated. Changing this creates a new BGP VPN router association.`,
				},
				resource.Attribute{
					Name:        "router_id",
					Description: `(Required) The ID of the router to be associated with the BGP VPN. Changing this creates a new BGP VPN router association.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `(Optional) The ID of the project that owns the BGP VPN router association. Only administrative and users with ` + "`" + `advsvc` + "`" + ` role can specify a project ID other than their own. Changing this creates a new BGP VPN router association.`,
				},
				resource.Attribute{
					Name:        "advertise_extra_routes",
					Description: `(Optional) A boolean flag indicating whether extra routes should be advertised. Defaults to true. ## Attributes Reference The following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "id",
					Description: `The ID of the BGP VPN router association.`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "bgpvpn_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "router_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "advertise_extra_routes",
					Description: `See Argument Reference above. ## Import BGP VPN router associations can be imported using the BGP VPN ID and BGP VPN router association ID separated by a slash, e.g.: ` + "`" + `` + "`" + `` + "`" + `hcl $ terraform import openstack_bgpvpn_router_associate_v2.association_1 e26d509e-fc2d-4fb5-8562-619911a9a6bc/3cc9df2d-80db-4536-8ba6-295d1d0f723f ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "id",
					Description: `The ID of the BGP VPN router association.`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "bgpvpn_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "router_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "advertise_extra_routes",
					Description: `See Argument Reference above. ## Import BGP VPN router associations can be imported using the BGP VPN ID and BGP VPN router association ID separated by a slash, e.g.: ` + "`" + `` + "`" + `` + "`" + `hcl $ terraform import openstack_bgpvpn_router_associate_v2.association_1 e26d509e-fc2d-4fb5-8562-619911a9a6bc/3cc9df2d-80db-4536-8ba6-295d1d0f723f ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_bgpvpn_v2",
			Category:         "BGP VPN / Neutron",
			ShortDescription: `Manages a V2 BGP VPN service resource within OpenStack.`,
			Description:      ``,
			Keywords: []string{
				"bgp",
				"vpn",
				"neutron",
				"bgpvpn",
				"v2",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V2 Networking client. A Networking client is needed to create a BGP VPN service. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used. Changing this creates a new BGP VPN.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Optional) The name of the BGP VPN. Changing this updates the name of the existing BGP VPN.`,
				},
				resource.Attribute{
					Name:        "type",
					Description: `(Optional) The type of the BGP VPN (either ` + "`" + `l2` + "`" + ` or ` + "`" + `l3` + "`" + `). Changing this creates a new BGP VPN. Defaults to ` + "`" + `l3` + "`" + `.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `(Optional) The ID of the project that owns the BGPVPN. Only administrative and users with ` + "`" + `advsvc` + "`" + ` role can specify a project ID other than their own. Changing this creates a new BGP VPN.`,
				},
				resource.Attribute{
					Name:        "vni",
					Description: `(Optional) The globally-assigned VXLAN VNI for the BGP VPN. Changing this creates a new BGP VPN.`,
				},
				resource.Attribute{
					Name:        "local_pref",
					Description: `(Optional) The default BGP LOCAL\_PREF of routes that will be advertised to the BGP VPN, unless overridden per-route.`,
				},
				resource.Attribute{
					Name:        "route_distinguishers",
					Description: `(Optional) A list of route distinguisher strings. If specified, one of these RDs will be used to advertise VPN routes.`,
				},
				resource.Attribute{
					Name:        "route_targets",
					Description: `(Optional) A list of Route Targets that will be both imported and used for export.`,
				},
				resource.Attribute{
					Name:        "import_targets",
					Description: `(Optional) A list of additional Route Targets that will be imported.`,
				},
				resource.Attribute{
					Name:        "export_targets",
					Description: `(Optional) A list of additional Route Targets that will be used for export. ## Attributes Reference The following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "id",
					Description: `The ID of the BGP VPN.`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "type",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "vni",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "local_pref",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "route_distinguishers",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "route_targets",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "import_targets",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "export_targets",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "networks",
					Description: `A list of network IDs that are associated with the BGP VPN.`,
				},
				resource.Attribute{
					Name:        "routers",
					Description: `A list of router IDs that are associated with the BGP VPN.`,
				},
				resource.Attribute{
					Name:        "ports",
					Description: `A list of port IDs that are associated with the BGP VPN.`,
				},
				resource.Attribute{
					Name:        "shared",
					Description: `Indicates whether the BGP VPN is shared across projects. ## Import BGP VPNs can be imported using the ` + "`" + `id` + "`" + `, e.g. ` + "`" + `` + "`" + `` + "`" + `hcl $ terraform import openstack_bgpvpn_v2.bgpvpn_1 1eec2c66-6be2-4305-af3f-354c9b81f18c ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "id",
					Description: `The ID of the BGP VPN.`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "type",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "vni",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "local_pref",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "route_distinguishers",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "route_targets",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "import_targets",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "export_targets",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "networks",
					Description: `A list of network IDs that are associated with the BGP VPN.`,
				},
				resource.Attribute{
					Name:        "routers",
					Description: `A list of router IDs that are associated with the BGP VPN.`,
				},
				resource.Attribute{
					Name:        "ports",
					Description: `A list of port IDs that are associated with the BGP VPN.`,
				},
				resource.Attribute{
					Name:        "shared",
					Description: `Indicates whether the BGP VPN is shared across projects. ## Import BGP VPNs can be imported using the ` + "`" + `id` + "`" + `, e.g. ` + "`" + `` + "`" + `` + "`" + `hcl $ terraform import openstack_bgpvpn_v2.bgpvpn_1 1eec2c66-6be2-4305-af3f-354c9b81f18c ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_blockstorage_qos_association_v3",
			Category:         "Block Storage / Cinder",
			ShortDescription: `Manages a V3 Qos association resource within OpenStack.`,
			Description:      ``,
			Keywords: []string{
				"block",
				"storage",
				"cinder",
				"blockstorage",
				"qos",
				"association",
				"v3",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to create the qos association. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used. Changing this creates a new qos association.`,
				},
				resource.Attribute{
					Name:        "qos_id",
					Description: `(Required) ID of the qos to associate. Changing this creates a new qos association.`,
				},
				resource.Attribute{
					Name:        "volume_type_id",
					Description: `(Required) ID of the volume_type to associate. Changing this creates a new qos association. ## Attributes Reference The following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "qos_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "volume_type_id",
					Description: `See Argument Reference above. ## Import Qos association can be imported using the ` + "`" + `qos_id/volume_type_id` + "`" + `, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_blockstorage_qos_association_v3.qos_association 941793f0-0a34-4bc4-b72e-a6326ae58283/ea257959-eeb1-4c10-8d33-26f0409a755d ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "qos_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "volume_type_id",
					Description: `See Argument Reference above. ## Import Qos association can be imported using the ` + "`" + `qos_id/volume_type_id` + "`" + `, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_blockstorage_qos_association_v3.qos_association 941793f0-0a34-4bc4-b72e-a6326ae58283/ea257959-eeb1-4c10-8d33-26f0409a755d ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_blockstorage_qos_v3",
			Category:         "Block Storage / Cinder",
			ShortDescription: `Manages a V3 Quality-Of-Servirce (qos) resource within OpenStack.`,
			Description:      ``,
			Keywords: []string{
				"block",
				"storage",
				"cinder",
				"blockstorage",
				"qos",
				"v3",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to create the qos. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used. Changing this creates a new qos.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Required) Name of the qos. Changing this creates a new qos.`,
				},
				resource.Attribute{
					Name:        "consumer",
					Description: `(Optional) The consumer of qos. Can be one of ` + "`" + `front-end` + "`" + `, ` + "`" + `back-end` + "`" + ` or ` + "`" + `both` + "`" + `. Changing this updates the ` + "`" + `consumer` + "`" + ` of an existing qos.`,
				},
				resource.Attribute{
					Name:        "specs",
					Description: `(Optional) Key/Value pairs of specs for the qos. ## Attributes Reference The following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "consumer",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "specs",
					Description: `See Argument Reference above. ## Import Qos can be imported using the ` + "`" + `qos_id` + "`" + `, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_blockstorage_qos_v3.qos 941793f0-0a34-4bc4-b72e-a6326ae58283 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "consumer",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "specs",
					Description: `See Argument Reference above. ## Import Qos can be imported using the ` + "`" + `qos_id` + "`" + `, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_blockstorage_qos_v3.qos 941793f0-0a34-4bc4-b72e-a6326ae58283 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_blockstorage_quotaset_v3",
			Category:         "Block Storage / Cinder",
			ShortDescription: `Manages a V3 quotaset resource within OpenStack.`,
			Description:      ``,
			Keywords: []string{
				"block",
				"storage",
				"cinder",
				"blockstorage",
				"quotaset",
				"v3",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to create the volume. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used. Changing this creates a new quotaset.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `(Required) ID of the project to manage quotas. Changing this creates a new quotaset.`,
				},
				resource.Attribute{
					Name:        "volumes",
					Description: `(Optional) Quota value for volumes. Changing this updates the existing quotaset.`,
				},
				resource.Attribute{
					Name:        "snapshots",
					Description: `(Optional) Quota value for snapshots. Changing this updates the existing quotaset.`,
				},
				resource.Attribute{
					Name:        "gigabytes",
					Description: `(Optional) Quota value for gigabytes. Changing this updates the existing quotaset.`,
				},
				resource.Attribute{
					Name:        "per_volume_gigabytes",
					Description: `(Optional) Quota value for gigabytes per volume . Changing this updates the existing quotaset.`,
				},
				resource.Attribute{
					Name:        "backups",
					Description: `(Optional) Quota value for backups. Changing this updates the existing quotaset.`,
				},
				resource.Attribute{
					Name:        "backup_gigabytes",
					Description: `(Optional) Quota value for backup gigabytes. Changing this updates the existing quotaset.`,
				},
				resource.Attribute{
					Name:        "groups",
					Description: `(Optional) Quota value for groups. Changing this updates the existing quotaset.`,
				},
				resource.Attribute{
					Name:        "volume_type_quota",
					Description: `(Optional) Key/Value pairs for setting quota for volumes types. Possible keys are ` + "`" + `snapshots_<volume_type_name>` + "`" + `, ` + "`" + `volumes_<volume_type_name>` + "`" + ` and ` + "`" + `gigabytes_<volume_type_name>` + "`" + `. ## Attributes Reference The following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "volumes",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "snapshots",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "gigabytes",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "per_volume_gigabytes",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "backups",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "backup_gigabytes",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "groups",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "volume_type_quota",
					Description: `See Argument Reference above. ## Import Quotasets can be imported using the ` + "`" + `project_id/region` + "`" + `, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_blockstorage_quotaset_v3.quotaset_1 2a0f2240-c5e6-41de-896d-e80d97428d6b/region_1 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "volumes",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "snapshots",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "gigabytes",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "per_volume_gigabytes",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "backups",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "backup_gigabytes",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "groups",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "volume_type_quota",
					Description: `See Argument Reference above. ## Import Quotasets can be imported using the ` + "`" + `project_id/region` + "`" + `, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_blockstorage_quotaset_v3.quotaset_1 2a0f2240-c5e6-41de-896d-e80d97428d6b/region_1 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_blockstorage_volume_attach_v3",
			Category:         "Block Storage / Cinder",
			ShortDescription: `Creates an attachment connection to a Block Storage volume`,
			Description:      ``,
			Keywords: []string{
				"block",
				"storage",
				"cinder",
				"blockstorage",
				"volume",
				"attach",
				"v3",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V3 Block Storage client. A Block Storage client is needed to create a volume attachment. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used. Changing this creates a new volume attachment.`,
				},
				resource.Attribute{
					Name:        "attach_mode",
					Description: `(Optional) Specify whether to attach the volume as Read-Only (` + "`" + `ro` + "`" + `) or Read-Write (` + "`" + `rw` + "`" + `). Only values of ` + "`" + `ro` + "`" + ` and ` + "`" + `rw` + "`" + ` are accepted. If left unspecified, the Block Storage API will apply a default of ` + "`" + `rw` + "`" + `.`,
				},
				resource.Attribute{
					Name:        "device",
					Description: `(Optional) The device to tell the Block Storage service this volume will be attached as. This is purely for informational purposes. You can specify ` + "`" + `auto` + "`" + ` or a device such as ` + "`" + `/dev/vdc` + "`" + `.`,
				},
				resource.Attribute{
					Name:        "host_name",
					Description: `(Required) The host to attach the volume to.`,
				},
				resource.Attribute{
					Name:        "initiator",
					Description: `(Optional) The iSCSI initiator string to make the connection.`,
				},
				resource.Attribute{
					Name:        "ip_address",
					Description: `(Optional) The IP address of the ` + "`" + `host_name` + "`" + ` above.`,
				},
				resource.Attribute{
					Name:        "multipath",
					Description: `(Optional) Whether to connect to this volume via multipath.`,
				},
				resource.Attribute{
					Name:        "os_type",
					Description: `(Optional) The iSCSI initiator OS type.`,
				},
				resource.Attribute{
					Name:        "platform",
					Description: `(Optional) The iSCSI initiator platform.`,
				},
				resource.Attribute{
					Name:        "volume_id",
					Description: `(Required) The ID of the Volume to attach to an Instance.`,
				},
				resource.Attribute{
					Name:        "wwpn",
					Description: `(Optional) An array of wwpn strings. Used for Fibre Channel connections.`,
				},
				resource.Attribute{
					Name:        "wwnn",
					Description: `(Optional) A wwnn name. Used for Fibre Channel connections. ## Attributes Reference In addition to the above, the following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "data",
					Description: `This is a map of key/value pairs that contain the connection information. You will want to pass this information to a provisioner script to finalize the connection. See below for more information.`,
				},
				resource.Attribute{
					Name:        "driver_volume_type",
					Description: `The storage driver that the volume is based on.`,
				},
				resource.Attribute{
					Name:        "mount_point_base",
					Description: `A mount point base name for shared storage. ## Volume Connection Data Upon creation of this resource, a ` + "`" + `data` + "`" + ` exported attribute will be available. This attribute is a set of key/value pairs that contains the information required to complete the block storage connection. As an example, creating an iSCSI-based volume will return the following: ` + "`" + `` + "`" + `` + "`" + ` data.access_mode = rw data.auth_method = CHAP data.auth_password = xUhbGKQ8QCwKmHQ2 data.auth_username = Sphn5X4EoyFUUMYVYSA4 data.target_iqn = iqn.2010-10.org.openstack:volume-2d87ed25-c312-4f42-be1d-3b36b014561d data.target_portal = 192.168.255.10:3260 data.volume_id = 2d87ed25-c312-4f42-be1d-3b36b014561d ` + "`" + `` + "`" + `` + "`" + ` This information can then be fed into a provisioner or a template shell script, where the final result would look something like: ` + "`" + `` + "`" + `` + "`" + ` iscsiadm -m node -T ${self.data.target_iqn} -p ${self.data.target_portal} --interface default --op new iscsiadm -m node -T ${self.data.target_iqn} -p ${self.data.target_portal} --op update -n node.session.auth.authmethod -v ${self.data.auth_method} iscsiadm -m node -T ${self.data.target_iqn} -p ${self.data.target_portal} --op update -n node.session.auth.username -v ${self.data.auth_username} iscsiadm -m node -T ${self.data.target_iqn} -p ${self.data.target_portal} --op update -n node.session.auth.password -v ${self.data.auth_password} iscsiadm -m node -T ${self.data.target_iqn} -p ${self.data.target_portal} --login iscsiadm -m node -T ${self.data.target_iqn} -p ${self.data.target_portal} --op update -n node.startup -v automatic iscsiadm -m node -T ${self.data.target_iqn} -p ${self.data.target_portal} --rescan ` + "`" + `` + "`" + `` + "`" + ` The contents of ` + "`" + `data` + "`" + ` will vary from each Block Storage service. You must have a good understanding of how the service is configured and how to make the appropriate final connection. However, if used correctly, this has the flexibility to be able to attach OpenStack Block Storage volumes to non-OpenStack resources. ## Import It is not possible to import this resource.`,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "data",
					Description: `This is a map of key/value pairs that contain the connection information. You will want to pass this information to a provisioner script to finalize the connection. See below for more information.`,
				},
				resource.Attribute{
					Name:        "driver_volume_type",
					Description: `The storage driver that the volume is based on.`,
				},
				resource.Attribute{
					Name:        "mount_point_base",
					Description: `A mount point base name for shared storage. ## Volume Connection Data Upon creation of this resource, a ` + "`" + `data` + "`" + ` exported attribute will be available. This attribute is a set of key/value pairs that contains the information required to complete the block storage connection. As an example, creating an iSCSI-based volume will return the following: ` + "`" + `` + "`" + `` + "`" + ` data.access_mode = rw data.auth_method = CHAP data.auth_password = xUhbGKQ8QCwKmHQ2 data.auth_username = Sphn5X4EoyFUUMYVYSA4 data.target_iqn = iqn.2010-10.org.openstack:volume-2d87ed25-c312-4f42-be1d-3b36b014561d data.target_portal = 192.168.255.10:3260 data.volume_id = 2d87ed25-c312-4f42-be1d-3b36b014561d ` + "`" + `` + "`" + `` + "`" + ` This information can then be fed into a provisioner or a template shell script, where the final result would look something like: ` + "`" + `` + "`" + `` + "`" + ` iscsiadm -m node -T ${self.data.target_iqn} -p ${self.data.target_portal} --interface default --op new iscsiadm -m node -T ${self.data.target_iqn} -p ${self.data.target_portal} --op update -n node.session.auth.authmethod -v ${self.data.auth_method} iscsiadm -m node -T ${self.data.target_iqn} -p ${self.data.target_portal} --op update -n node.session.auth.username -v ${self.data.auth_username} iscsiadm -m node -T ${self.data.target_iqn} -p ${self.data.target_portal} --op update -n node.session.auth.password -v ${self.data.auth_password} iscsiadm -m node -T ${self.data.target_iqn} -p ${self.data.target_portal} --login iscsiadm -m node -T ${self.data.target_iqn} -p ${self.data.target_portal} --op update -n node.startup -v automatic iscsiadm -m node -T ${self.data.target_iqn} -p ${self.data.target_portal} --rescan ` + "`" + `` + "`" + `` + "`" + ` The contents of ` + "`" + `data` + "`" + ` will vary from each Block Storage service. You must have a good understanding of how the service is configured and how to make the appropriate final connection. However, if used correctly, this has the flexibility to be able to attach OpenStack Block Storage volumes to non-OpenStack resources. ## Import It is not possible to import this resource.`,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_blockstorage_volume_type_access_v3",
			Category:         "Block Storage / Cinder",
			ShortDescription: `Manages a V3 volume type access resource within OpenStack.`,
			Description:      ``,
			Keywords: []string{
				"block",
				"storage",
				"cinder",
				"blockstorage",
				"volume",
				"type",
				"access",
				"v3",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to create the volume. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used. Changing this creates a new quotaset.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `(Required) ID of the project to give access to. Changing this creates a new resource.`,
				},
				resource.Attribute{
					Name:        "volume_type_id",
					Description: `(Required) ID of the volume type to give access to. Changing this creates a new resource. ## Attributes Reference The following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "volume_type_id",
					Description: `See Argument Reference above. ## Import Volume types access can be imported using the ` + "`" + `volume_type_id/project_id` + "`" + `, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_blockstorage_volume_type_access_v3.volume_type_access 941793f0-0a34-4bc4-b72e-a6326ae58283/ed498e81f0cc448bae0ad4f8f21bf67f ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "volume_type_id",
					Description: `See Argument Reference above. ## Import Volume types access can be imported using the ` + "`" + `volume_type_id/project_id` + "`" + `, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_blockstorage_volume_type_access_v3.volume_type_access 941793f0-0a34-4bc4-b72e-a6326ae58283/ed498e81f0cc448bae0ad4f8f21bf67f ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_blockstorage_volume_type_v3",
			Category:         "Block Storage / Cinder",
			ShortDescription: `Manages a V3 volume type resource within OpenStack.`,
			Description:      ``,
			Keywords: []string{
				"block",
				"storage",
				"cinder",
				"blockstorage",
				"volume",
				"type",
				"v3",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to create the volume. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used. Changing this creates a new quotaset.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Required) Name of the volume type. Changing this updates the ` + "`" + `name` + "`" + ` of an existing volume type.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `(Optional) Human-readable description of the port. Changing this updates the ` + "`" + `description` + "`" + ` of an existing volume type.`,
				},
				resource.Attribute{
					Name:        "is_public",
					Description: `(Optional) Whether the volume type is public. Changing this updates the ` + "`" + `is_public` + "`" + ` of an existing volume type.`,
				},
				resource.Attribute{
					Name:        "extra_specs",
					Description: `(Optional) Key/Value pairs of metadata for the volume type. ## Attributes Reference The following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "is_public",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "extra_specs",
					Description: `See Argument Reference above. ## Import Volume types can be imported using the ` + "`" + `volume_type_id` + "`" + `, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_blockstorage_volume_type_v3.volume_type_1 941793f0-0a34-4bc4-b72e-a6326ae58283 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "is_public",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "extra_specs",
					Description: `See Argument Reference above. ## Import Volume types can be imported using the ` + "`" + `volume_type_id` + "`" + `, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_blockstorage_volume_type_v3.volume_type_1 941793f0-0a34-4bc4-b72e-a6326ae58283 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_blockstorage_volume_v3",
			Category:         "Block Storage / Cinder",
			ShortDescription: `Manages a V3 volume resource within OpenStack.`,
			Description:      ``,
			Keywords: []string{
				"block",
				"storage",
				"cinder",
				"blockstorage",
				"volume",
				"v3",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to create the volume. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used. Changing this creates a new volume.`,
				},
				resource.Attribute{
					Name:        "size",
					Description: `(Required) The size of the volume to create (in gigabytes).`,
				},
				resource.Attribute{
					Name:        "enable_online_resize",
					Description: `(Optional) When this option is set it allows extending attached volumes. Note: updating size of an attached volume requires Cinder support for version 3.42 and a compatible storage driver.`,
				},
				resource.Attribute{
					Name:        "availability_zone",
					Description: `(Optional) The availability zone for the volume. Changing this creates a new volume.`,
				},
				resource.Attribute{
					Name:        "consistency_group_id",
					Description: `(Optional) The consistency group to place the volume in.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `(Optional) A description of the volume. Changing this updates the volume's description.`,
				},
				resource.Attribute{
					Name:        "metadata",
					Description: `(Optional) Metadata key/value pairs to associate with the volume. Changing this updates the existing volume metadata.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Optional) A unique name for the volume. Changing this updates the volume's name.`,
				},
				resource.Attribute{
					Name:        "source_replica",
					Description: `(Optional) The volume ID to replicate with.`,
				},
				resource.Attribute{
					Name:        "snapshot_id",
					Description: `(Optional) The snapshot ID from which to create the volume. Conflicts with ` + "`" + `source_vol_id` + "`" + `, ` + "`" + `image_id` + "`" + `, ` + "`" + `backup_id` + "`" + `. Changing this creates a new volume.`,
				},
				resource.Attribute{
					Name:        "source_vol_id",
					Description: `(Optional) The volume ID from which to create the volume. Conflicts with ` + "`" + `snapshot_id` + "`" + `, ` + "`" + `image_id` + "`" + `, ` + "`" + `backup_id` + "`" + `. Changing this creates a new volume.`,
				},
				resource.Attribute{
					Name:        "image_id",
					Description: `(Optional) The image ID from which to create the volume. Conflicts with ` + "`" + `snapshot_id` + "`" + `, ` + "`" + `source_vol_id` + "`" + `, ` + "`" + `backup_id` + "`" + `. Changing this creates a new volume.`,
				},
				resource.Attribute{
					Name:        "backup_id",
					Description: `(Optional) The backup ID from which to create the volume. Conflicts with ` + "`" + `snapshot_id` + "`" + `, ` + "`" + `source_vol_id` + "`" + `, ` + "`" + `image_id` + "`" + `. Changing this creates a new volume. Requires microversion >= 3.47.`,
				},
				resource.Attribute{
					Name:        "volume_type",
					Description: `(Optional) The type of volume to create or update. Changing this will attempt an in-place retype operation; migration depends on ` + "`" + `volume_retype_policy` + "`" + `.`,
				},
				resource.Attribute{
					Name:        "volume_retype_policy",
					Description: `(Optional) Migration policy when changing ` + "`" + `volume_type` + "`" + `. ` + "`" + `"never"` + "`" + ``,
				},
				resource.Attribute{
					Name:        "scheduler_hints",
					Description: `(Optional) Provide the Cinder scheduler with hints on where to instantiate a volume in the OpenStack cloud. The available hints are described below. The ` + "`" + `scheduler_hints` + "`" + ` block supports:`,
				},
				resource.Attribute{
					Name:        "different_host",
					Description: `(Optional) The volume should be scheduled on a different host from the set of volumes specified in the list provided.`,
				},
				resource.Attribute{
					Name:        "same_host",
					Description: `(Optional) A list of volume UUIDs. The volume should be scheduled on the same host as another volume specified in the list provided.`,
				},
				resource.Attribute{
					Name:        "local_to_instance",
					Description: `(Optional) An instance UUID. The volume should be scheduled on the same host as the instance.`,
				},
				resource.Attribute{
					Name:        "query",
					Description: `(Optional) A conditional query that a back-end must pass in order to host a volume. The query must use the ` + "`" + `JsonFilter` + "`" + ` syntax which is described [here](https://docs.openstack.org/cinder/latest/configuration/block-storage/scheduler-filters.html#jsonfilter). At this time, only simple queries are supported. Compound queries using ` + "`" + `and` + "`" + `, ` + "`" + `or` + "`" + `, or ` + "`" + `not` + "`" + ` are not supported. An example of a simple query is: ` + "`" + `` + "`" + `` + "`" + ` [“=”, “$backend_id”, “rbd:vol@ceph#cloud”] ` + "`" + `` + "`" + `` + "`" + ``,
				},
				resource.Attribute{
					Name:        "additional_properties",
					Description: `(Optional) Arbitrary key/value pairs of additional properties to pass to the scheduler. ## Attributes Reference The following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "size",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "availability_zone",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "image_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "source_vol_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "snapshot_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "backup_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "metadata",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "volume_type",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "attachment",
					Description: `If a volume is attached to an instance, this attribute will display the Attachment ID, Instance ID, and the Device as the Instance sees it. ## Import Volumes can be imported using the ` + "`" + `id` + "`" + `, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_blockstorage_volume_v3.volume_1 ea257959-eeb1-4c10-8d33-26f0409a755d ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "size",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "availability_zone",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "image_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "source_vol_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "snapshot_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "backup_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "metadata",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "volume_type",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "attachment",
					Description: `If a volume is attached to an instance, this attribute will display the Attachment ID, Instance ID, and the Device as the Instance sees it. ## Import Volumes can be imported using the ` + "`" + `id` + "`" + `, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_blockstorage_volume_v3.volume_1 ea257959-eeb1-4c10-8d33-26f0409a755d ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_compute_aggregate_v2",
			Category:         "Compute / Nova",
			ShortDescription: `Manages a Host Aggregate within Openstack Nova`,
			Description:      ``,
			Keywords: []string{
				"compute",
				"nova",
				"aggregate",
				"v2",
			},
			Arguments:  []resource.Attribute{},
			Attributes: []resource.Attribute{},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_compute_flavor_access_v2",
			Category:         "Compute / Nova",
			ShortDescription: `Manages a project access for flavor V2 resource within OpenStack.`,
			Description:      ``,
			Keywords: []string{
				"compute",
				"nova",
				"flavor",
				"access",
				"v2",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V2 Compute client. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used. Changing this creates a new flavor access.`,
				},
				resource.Attribute{
					Name:        "flavor_id",
					Description: `(Required) The UUID of flavor to use. Changing this creates a new flavor access.`,
				},
				resource.Attribute{
					Name:        "tenant_id",
					Description: `(Required) The UUID of tenant which is allowed to use the flavor. Changing this creates a new flavor access. ## Attributes Reference The following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "flavor_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "tenant_id",
					Description: `See Argument Reference above. ## Import This resource can be imported by specifying all two arguments, separated by a forward slash: ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_compute_flavor_access_v2.access_1 flavor_id/tenant_id ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "flavor_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "tenant_id",
					Description: `See Argument Reference above. ## Import This resource can be imported by specifying all two arguments, separated by a forward slash: ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_compute_flavor_access_v2.access_1 flavor_id/tenant_id ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_compute_flavor_v2",
			Category:         "Compute / Nova",
			ShortDescription: `Manages a V2 flavor resource within OpenStack.`,
			Description:      ``,
			Icon:             "flavor-gray.svg",
			Keywords: []string{
				"compute",
				"nova",
				"flavor",
				"v2",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V2 Compute client. Flavors are associated with accounts, but a Compute client is needed to create one. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used. Changing this creates a new flavor.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Required) A unique name for the flavor. Changing this creates a new flavor.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `(Optional) The description of the flavor. Changing this updates the description of the flavor. Requires microversion >= 2.55.`,
				},
				resource.Attribute{
					Name:        "ram",
					Description: `(Required) The amount of RAM to use, in megabytes. Changing this creates a new flavor.`,
				},
				resource.Attribute{
					Name:        "flavor_id",
					Description: `(Optional) Unique ID (integer or UUID) of flavor to create. Changing this creates a new flavor.`,
				},
				resource.Attribute{
					Name:        "vcpus",
					Description: `(Required) The number of virtual CPUs to use. Changing this creates a new flavor.`,
				},
				resource.Attribute{
					Name:        "disk",
					Description: `(Required) The amount of disk space in GiB to use for the root (/) partition. Changing this creates a new flavor.`,
				},
				resource.Attribute{
					Name:        "ephemeral",
					Description: `(Optional) The amount of ephemeral in GiB. If unspecified, the default is 0. Changing this creates a new flavor.`,
				},
				resource.Attribute{
					Name:        "swap",
					Description: `(Optional) The amount of disk space in megabytes to use. If unspecified, the default is 0. Changing this creates a new flavor.`,
				},
				resource.Attribute{
					Name:        "rx_tx_factor",
					Description: `(Optional) RX/TX bandwith factor. The default is 1. Changing this creates a new flavor.`,
				},
				resource.Attribute{
					Name:        "is_public",
					Description: `(Optional) Whether the flavor is public. Changing this creates a new flavor.`,
				},
				resource.Attribute{
					Name:        "extra_specs",
					Description: `(Optional) Key/Value pairs of metadata for the flavor. ## Attributes Reference The following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "ram",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "vcpus",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "disk",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "ephemeral",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "swap",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "rx_tx_factor",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "is_public",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "extra_specs",
					Description: `See Argument Reference above. ## Import Flavors can be imported using the ` + "`" + `ID` + "`" + `, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_compute_flavor_v2.my-flavor 4142e64b-1b35-44a0-9b1e-5affc7af1106 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "ram",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "vcpus",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "disk",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "ephemeral",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "swap",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "rx_tx_factor",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "is_public",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "extra_specs",
					Description: `See Argument Reference above. ## Import Flavors can be imported using the ` + "`" + `ID` + "`" + `, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_compute_flavor_v2.my-flavor 4142e64b-1b35-44a0-9b1e-5affc7af1106 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_compute_instance_v2",
			Category:         "Compute / Nova",
			ShortDescription: `Manages a V2 VM instance resource within OpenStack.`,
			Description:      ``,
			Icon:             "server-gray.svg",
			Keywords: []string{
				"compute",
				"nova",
				"instance",
				"v2",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to create the server instance. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used. Changing this creates a new server.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Required) A unique name for the resource.`,
				},
				resource.Attribute{
					Name:        "image_id",
					Description: `(Optional; Required if ` + "`" + `image_name` + "`" + ` is empty and not booting from a volume. Do not specify if booting from a volume.) The image ID of the desired image for the server. Changing this rebuilds the existing server.`,
				},
				resource.Attribute{
					Name:        "image_name",
					Description: `(Optional; Required if ` + "`" + `image_id` + "`" + ` is empty and not booting from a volume. Do not specify if booting from a volume.) The name of the desired image for the server. Changing this rebuilds the existing server.`,
				},
				resource.Attribute{
					Name:        "flavor_id",
					Description: `(Optional; Required if ` + "`" + `flavor_name` + "`" + ` is empty) The flavor ID of the desired flavor for the server. Changing this resizes the existing server.`,
				},
				resource.Attribute{
					Name:        "flavor_name",
					Description: `(Optional; Required if ` + "`" + `flavor_id` + "`" + ` is empty) The name of the desired flavor for the server. Changing this resizes the existing server.`,
				},
				resource.Attribute{
					Name:        "user_data",
					Description: `(Optional) The user data to provide when launching the instance. Changing this creates a new server.`,
				},
				resource.Attribute{
					Name:        "security_groups",
					Description: `(Optional) An array of one or more security group names to associate with the server. Changing this results in adding/removing security groups from the existing server.`,
				},
				resource.Attribute{
					Name:        "availability_zone_hints",
					Description: `(Optional) The availability zone in which to create the server. This argument is preferred to ` + "`" + `availability_zone` + "`" + `, when scheduling the server on a [particular](https://docs.openstack.org/nova/latest/admin/availability-zones.html) host or node. Conflicts with ` + "`" + `availability_zone` + "`" + `. Changing this creates a new server.`,
				},
				resource.Attribute{
					Name:        "availability_zone",
					Description: `(Optional) The availability zone in which to create the server. Conflicts with ` + "`" + `availability_zone_hints` + "`" + `. Changing this creates a new server.`,
				},
				resource.Attribute{
					Name:        "network",
					Description: `(Optional) An array of one or more networks to attach to the instance. The network object structure is documented below. Changing this creates a new server.`,
				},
				resource.Attribute{
					Name:        "network_mode",
					Description: `(Optional) Special string for ` + "`" + `network` + "`" + ` option to create the server. ` + "`" + `network_mode` + "`" + ` can be ` + "`" + `"auto"` + "`" + ` or ` + "`" + `"none"` + "`" + `. Please see the following [reference](https://docs.openstack.org/api-ref/compute/?expanded=create-server-detail#id11) for more information. Conflicts with ` + "`" + `network` + "`" + `.`,
				},
				resource.Attribute{
					Name:        "metadata",
					Description: `(Optional) Metadata key/value pairs to make available from within the instance. Changing this updates the existing server metadata.`,
				},
				resource.Attribute{
					Name:        "config_drive",
					Description: `(Optional) Whether to use the config_drive feature to configure the instance. Changing this creates a new server.`,
				},
				resource.Attribute{
					Name:        "admin_pass",
					Description: `(Optional) The administrative password to assign to the server. Changing this changes the root password on the existing server.`,
				},
				resource.Attribute{
					Name:        "key_pair",
					Description: `(Optional) The name of a key pair to put on the server. The key pair must already be created and associated with the tenant's account. Changing this creates a new server.`,
				},
				resource.Attribute{
					Name:        "block_device",
					Description: `(Optional) Configuration of block devices. The block_device structure is documented below. Changing this creates a new server. You can specify multiple block devices which will create an instance with multiple disks. This configuration is very flexible, so please see the following [reference](https://docs.openstack.org/nova/latest/user/block-device-mapping.html) for more information.`,
				},
				resource.Attribute{
					Name:        "scheduler_hints",
					Description: `(Optional) Provide the Nova scheduler with hints on how the instance should be launched. The available hints are described below.`,
				},
				resource.Attribute{
					Name:        "personality",
					Description: `(Optional) Customize the personality of an instance by defining one or more files and their contents. The personality structure is described below. Conflicts with ` + "`" + `hypervisor_hostname` + "`" + `. Changing this rebuilds the existing server.`,
				},
				resource.Attribute{
					Name:        "stop_before_destroy",
					Description: `(Optional) Whether to try stop instance gracefully before destroying it, thus giving chance for guest OS daemons to stop correctly. If instance doesn't stop within timeout, it will be destroyed anyway.`,
				},
				resource.Attribute{
					Name:        "force_delete",
					Description: `(Optional) Whether to force the OpenStack instance to be forcefully deleted. This is useful for environments that have reclaim / soft deletion enabled.`,
				},
				resource.Attribute{
					Name:        "power_state",
					Description: `(Optional) Provide the VM state. Only 'active', 'shutoff', 'paused' and 'shelved_offloaded' are supported values.`,
				},
				resource.Attribute{
					Name:        "tags",
					Description: `(Optional) A set of string tags for the instance. Changing this updates the existing instance tags.`,
				},
				resource.Attribute{
					Name:        "vendor_options",
					Description: `(Optional) Map of additional vendor-specific options. Supported options are described below.`,
				},
				resource.Attribute{
					Name:        "hypervisor_hostname",
					Description: `(Optional) Specifies the exact hypervisor hostname on which to create the instance. When provided, this parameter is included in the request to Nova, directing the scheduler to launch the instance on the specified host. Note: This option requires administrative privileges and a Nova microversion of 2.74 or later. Conflicts with ` + "`" + `personality` + "`" + `. Changing this value forces a new instance to be created. The ` + "`" + `network` + "`" + ` block supports:`,
				},
				resource.Attribute{
					Name:        "uuid",
					Description: `(Required unless ` + "`" + `port` + "`" + ` or ` + "`" + `name` + "`" + ` is provided) The network UUID to attach to the server. Changing this creates a new server.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Required unless ` + "`" + `uuid` + "`" + ` or ` + "`" + `port` + "`" + ` is provided) The human-readable name of the network. Changing this creates a new server.`,
				},
				resource.Attribute{
					Name:        "port",
					Description: `(Required unless ` + "`" + `uuid` + "`" + ` or ` + "`" + `name` + "`" + ` is provided) The port UUID of a network to attach to the server. Changing this creates a new server.`,
				},
				resource.Attribute{
					Name:        "fixed_ip_v4",
					Description: `(Optional) Specifies a fixed IPv4 address to be used on this network. Changing this creates a new server.`,
				},
				resource.Attribute{
					Name:        "access_network",
					Description: `(Optional) Specifies if this network should be used for provisioning access. Accepts true or false. Defaults to false. The ` + "`" + `block_device` + "`" + ` block supports:`,
				},
				resource.Attribute{
					Name:        "uuid",
					Description: `(Required unless ` + "`" + `source_type` + "`" + ` is set to ` + "`" + `"blank"` + "`" + ` ) The UUID of the image, volume, or snapshot. Changing this creates a new server.`,
				},
				resource.Attribute{
					Name:        "source_type",
					Description: `(Required) The source type of the device. Must be one of "blank", "image", "volume", or "snapshot". Changing this creates a new server.`,
				},
				resource.Attribute{
					Name:        "volume_size",
					Description: `The size of the volume to create (in gigabytes). Required in the following combinations: source=image and destination=volume, source=blank and destination=local, and source=blank and destination=volume. Changing this creates a new server.`,
				},
				resource.Attribute{
					Name:        "guest_format",
					Description: `(Optional) Specifies the guest server disk file system format, such as ` + "`" + `ext2` + "`" + `, ` + "`" + `ext3` + "`" + `, ` + "`" + `ext4` + "`" + `, ` + "`" + `xfs` + "`" + ` or ` + "`" + `swap` + "`" + `. Swap block device mappings have the following restrictions: source_type must be blank and destination_type must be local and only one swap disk per server and the size of the swap disk must be less than or equal to the swap size of the flavor. Changing this creates a new server.`,
				},
				resource.Attribute{
					Name:        "boot_index",
					Description: `(Optional) The boot index of the volume. It defaults to 0. Changing this creates a new server.`,
				},
				resource.Attribute{
					Name:        "destination_type",
					Description: `(Optional) The type that gets created. Possible values are "volume" and "local". Changing this creates a new server.`,
				},
				resource.Attribute{
					Name:        "delete_on_termination",
					Description: `(Optional) Delete the volume / block device upon termination of the instance. Defaults to false. Changing this creates a new server.`,
				},
				resource.Attribute{
					Name:        "volume_type",
					Description: `(Optional) The volume type that will be used, for example SSD or HDD storage. The available options depend on how your specific OpenStack cloud is configured and what classes of storage are provided. Changing this creates a new server.`,
				},
				resource.Attribute{
					Name:        "device_type",
					Description: `(Optional) The low-level device type that will be used. Most common thing is to leave this empty. Changing this creates a new server.`,
				},
				resource.Attribute{
					Name:        "disk_bus",
					Description: `(Optional) The low-level disk bus that will be used. Most common thing is to leave this empty. Changing this creates a new server.`,
				},
				resource.Attribute{
					Name:        "multiattach",
					Description: `(Optional) Enable the attachment of multiattach-capable volumes. The ` + "`" + `scheduler_hints` + "`" + ` block supports:`,
				},
				resource.Attribute{
					Name:        "group",
					Description: `(Optional) A UUID of a Server Group. The instance will be placed into that group. See [reference](https://registry.terraform.io/providers/terraform-provider-openstack/openstack/latest/docs/resources/compute_servergroup_v2) for details on managing servergroup resources`,
				},
				resource.Attribute{
					Name:        "different_host",
					Description: `(Optional) A list of instance UUIDs. The instance will be scheduled on a different host than all other instances.`,
				},
				resource.Attribute{
					Name:        "same_host",
					Description: `(Optional) A list of instance UUIDs. The instance will be scheduled on the same host of those specified.`,
				},
				resource.Attribute{
					Name:        "query",
					Description: `(Optional) A conditional query that a compute node must pass in order to host an instance. The query must use the ` + "`" + `JsonFilter` + "`" + ` syntax which is described [here](https://docs.openstack.org/nova/latest/admin/configuration/schedulers.html#jsonfilter). At this time, only simple queries are supported. Compound queries using ` + "`" + `and` + "`" + `, ` + "`" + `or` + "`" + `, or ` + "`" + `not` + "`" + ` are not supported. An example of a simple query is: ` + "`" + `` + "`" + `` + "`" + ` [">=", "$free_ram_mb", "1024"] ` + "`" + `` + "`" + `` + "`" + ``,
				},
				resource.Attribute{
					Name:        "target_cell",
					Description: `(Optional) The name of a cell to host the instance.`,
				},
				resource.Attribute{
					Name:        "different_cell",
					Description: `(Optional) The names of cells where not to build the instance.`,
				},
				resource.Attribute{
					Name:        "build_near_host_ip",
					Description: `(Optional) An IP Address in CIDR form. The instance will be placed on a compute node that is in the same subnet.`,
				},
				resource.Attribute{
					Name:        "additional_properties",
					Description: `(Optional) Arbitrary key/value pairs of additional properties to pass to the scheduler. The ` + "`" + `personality` + "`" + ` block supports:`,
				},
				resource.Attribute{
					Name:        "file",
					Description: `(Required) The absolute path of the destination file.`,
				},
				resource.Attribute{
					Name:        "content",
					Description: `(Required) The contents of the file. Limited to 255 bytes. The ` + "`" + `vendor_options` + "`" + ` block supports:`,
				},
				resource.Attribute{
					Name:        "ignore_resize_confirmation",
					Description: `(Optional) Boolean to control whether to ignore manual confirmation of the instance resizing. This can be helpful to work with some OpenStack clouds which automatically confirm resizing of instances after some timeout.`,
				},
				resource.Attribute{
					Name:        "detach_ports_before_destroy",
					Description: `(Optional) Whether to try to detach all attached ports to the vm before destroying it to make sure the port state is correct after the vm destruction. This is helpful when the port is not deleted. ## Attributes Reference The following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "access_ip_v4",
					Description: `The first detected Fixed IPv4 address.`,
				},
				resource.Attribute{
					Name:        "access_ip_v6",
					Description: `The first detected Fixed IPv6 address.`,
				},
				resource.Attribute{
					Name:        "metadata",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "security_groups",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "flavor_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "flavor_name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "network/uuid",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "network/name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "network/port",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "network/fixed_ip_v4",
					Description: `The Fixed IPv4 address of the Instance on that network.`,
				},
				resource.Attribute{
					Name:        "network/fixed_ip_v6",
					Description: `The Fixed IPv6 address of the Instance on that network.`,
				},
				resource.Attribute{
					Name:        "network/mac",
					Description: `The MAC address of the NIC on that network.`,
				},
				resource.Attribute{
					Name:        "all_metadata",
					Description: `Contains all instance metadata, even metadata not set by Terraform.`,
				},
				resource.Attribute{
					Name:        "tags",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "all_tags",
					Description: `The collection of tags assigned on the instance, which have been explicitly and implicitly added.`,
				},
				resource.Attribute{
					Name:        "created",
					Description: `The creation time of the instance.`,
				},
				resource.Attribute{
					Name:        "updated",
					Description: `The time when the instance was last updated. ## Notes ### Multiple Ephemeral Disks It's possible to specify multiple ` + "`" + `block_device` + "`" + ` entries to create an instance with multiple ephemeral (local) disks. In order to create multiple ephemeral disks, the sum of the total amount of ephemeral space must be less than or equal to what the chosen flavor supports. The following example shows how to create an instance with multiple ephemeral disks: ` + "`" + `` + "`" + `` + "`" + `hcl resource "openstack_compute_instance_v2" "foo" { name = "terraform-test" security_groups = ["default"] block_device { boot_index = 0 delete_on_termination = true destination_type = "local" source_type = "image" uuid = "<image uuid>" } block_device { boot_index = -1 delete_on_termination = true destination_type = "local" source_type = "blank" volume_size = 1 } block_device { boot_index = -1 delete_on_termination = true destination_type = "local" source_type = "blank" volume_size = 1 } } ` + "`" + `` + "`" + `` + "`" + ` ### Instances and Security Groups When referencing a security group resource in an instance resource, always use the _name_ of the security group. If you specify the ID of the security group, Terraform will remove and reapply the security group upon each call. This is because the OpenStack Compute API returns the names of the associated security groups and not their IDs. Note the following example: ` + "`" + `` + "`" + `` + "`" + `hcl resource "openstack_networking_secgroup_v2" "sg_1" { name = "sg_1" } resource "openstack_compute_instance_v2" "foo" { name = "terraform-test" security_groups = [openstack_networking_secgroup_v2.sg_1.name] } ` + "`" + `` + "`" + `` + "`" + ` ### Instances and Ports Neutron Ports are a great feature and provide a lot of functionality. However, there are some notes to be aware of when mixing Instances and Ports:`,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "access_ip_v4",
					Description: `The first detected Fixed IPv4 address.`,
				},
				resource.Attribute{
					Name:        "access_ip_v6",
					Description: `The first detected Fixed IPv6 address.`,
				},
				resource.Attribute{
					Name:        "metadata",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "security_groups",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "flavor_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "flavor_name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "network/uuid",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "network/name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "network/port",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "network/fixed_ip_v4",
					Description: `The Fixed IPv4 address of the Instance on that network.`,
				},
				resource.Attribute{
					Name:        "network/fixed_ip_v6",
					Description: `The Fixed IPv6 address of the Instance on that network.`,
				},
				resource.Attribute{
					Name:        "network/mac",
					Description: `The MAC address of the NIC on that network.`,
				},
				resource.Attribute{
					Name:        "all_metadata",
					Description: `Contains all instance metadata, even metadata not set by Terraform.`,
				},
				resource.Attribute{
					Name:        "tags",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "all_tags",
					Description: `The collection of tags assigned on the instance, which have been explicitly and implicitly added.`,
				},
				resource.Attribute{
					Name:        "created",
					Description: `The creation time of the instance.`,
				},
				resource.Attribute{
					Name:        "updated",
					Description: `The time when the instance was last updated. ## Notes ### Multiple Ephemeral Disks It's possible to specify multiple ` + "`" + `block_device` + "`" + ` entries to create an instance with multiple ephemeral (local) disks. In order to create multiple ephemeral disks, the sum of the total amount of ephemeral space must be less than or equal to what the chosen flavor supports. The following example shows how to create an instance with multiple ephemeral disks: ` + "`" + `` + "`" + `` + "`" + `hcl resource "openstack_compute_instance_v2" "foo" { name = "terraform-test" security_groups = ["default"] block_device { boot_index = 0 delete_on_termination = true destination_type = "local" source_type = "image" uuid = "<image uuid>" } block_device { boot_index = -1 delete_on_termination = true destination_type = "local" source_type = "blank" volume_size = 1 } block_device { boot_index = -1 delete_on_termination = true destination_type = "local" source_type = "blank" volume_size = 1 } } ` + "`" + `` + "`" + `` + "`" + ` ### Instances and Security Groups When referencing a security group resource in an instance resource, always use the _name_ of the security group. If you specify the ID of the security group, Terraform will remove and reapply the security group upon each call. This is because the OpenStack Compute API returns the names of the associated security groups and not their IDs. Note the following example: ` + "`" + `` + "`" + `` + "`" + `hcl resource "openstack_networking_secgroup_v2" "sg_1" { name = "sg_1" } resource "openstack_compute_instance_v2" "foo" { name = "terraform-test" security_groups = [openstack_networking_secgroup_v2.sg_1.name] } ` + "`" + `` + "`" + `` + "`" + ` ### Instances and Ports Neutron Ports are a great feature and provide a lot of functionality. However, there are some notes to be aware of when mixing Instances and Ports:`,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_compute_interface_attach_v2",
			Category:         "Compute / Nova",
			ShortDescription: `Attaches a Network Interface to an Instance.`,
			Description:      ``,
			Keywords: []string{
				"compute",
				"nova",
				"interface",
				"attach",
				"v2",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to create the interface attachment. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used. Changing this creates a new attachment.`,
				},
				resource.Attribute{
					Name:        "instance_id",
					Description: `(Required) The ID of the Instance to attach the Port or Network to.`,
				},
				resource.Attribute{
					Name:        "port_id",
					Description: `(Optional) The ID of the Port to attach to an Instance. _NOTE_: This option and ` + "`" + `network_id` + "`" + ` are mutually exclusive.`,
				},
				resource.Attribute{
					Name:        "network_id",
					Description: `(Optional) The ID of the Network to attach to an Instance. A port will be created automatically. _NOTE_: This option and ` + "`" + `port_id` + "`" + ` are mutually exclusive.`,
				},
				resource.Attribute{
					Name:        "fixed_ip",
					Description: `(Optional) An IP address to assosciate with the port. _NOTE_: This option cannot be used with port_id. You must specifiy a network_id. The IP address must lie in a range on the supplied network. ## Attributes Reference The following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "instance_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "port_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "network_id",
					Description: `See Argument Reference above.`,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "instance_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "port_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "network_id",
					Description: `See Argument Reference above.`,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_compute_keypair_v2",
			Category:         "Compute / Nova",
			ShortDescription: `Manages a V2 keypair resource within OpenStack.`,
			Description:      ``,
			Icon:             "keypair-gray.svg",
			Keywords: []string{
				"compute",
				"nova",
				"keypair",
				"v2",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V2 Compute client. Keypairs are associated with accounts, but a Compute client is needed to create one. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used. Changing this creates a new keypair.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Required) A unique name for the keypair. Changing this creates a new keypair.`,
				},
				resource.Attribute{
					Name:        "public_key",
					Description: `(Optional) A pregenerated OpenSSH-formatted public key. Changing this creates a new keypair. If a public key is not specified, then a public/private key pair will be automatically generated. If a pair is created, then destroying this resource means you will lose access to that keypair forever.`,
				},
				resource.Attribute{
					Name:        "user_id",
					Description: `(Optional) This allows administrative users to operate key-pairs of specified user ID. For this feature your need to have openstack microversion 2.10 (Liberty) or later.`,
				},
				resource.Attribute{
					Name:        "value_specs",
					Description: `(Optional) Map of additional options. ## Attributes Reference The following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "public_key",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "fingerprint",
					Description: `The fingerprint of the public key.`,
				},
				resource.Attribute{
					Name:        "private_key",
					Description: `The generated private key when no public key is specified. ## Import Keypairs can be imported using the ` + "`" + `name` + "`" + `, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_compute_keypair_v2.my-keypair test-keypair ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "public_key",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "fingerprint",
					Description: `The fingerprint of the public key.`,
				},
				resource.Attribute{
					Name:        "private_key",
					Description: `The generated private key when no public key is specified. ## Import Keypairs can be imported using the ` + "`" + `name` + "`" + `, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_compute_keypair_v2.my-keypair test-keypair ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_compute_quotaset_v2",
			Category:         "Compute / Nova",
			ShortDescription: `Manages a V2 compute quotaset resource within OpenStack.`,
			Description:      ``,
			Keywords: []string{
				"compute",
				"nova",
				"quotaset",
				"v2",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to create the volume. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used. Changing this creates a new quotaset.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `(Required) ID of the project to manage quotas. Changing this creates a new quotaset.`,
				},
				resource.Attribute{
					Name:        "fixed_ips",
					Description: `(Optional) Quota value for fixed IPs. Changing this updates the existing quotaset.`,
				},
				resource.Attribute{
					Name:        "floating_ips",
					Description: `(Optional) Quota value for floating IPs. Changing this updates the existing quotaset.`,
				},
				resource.Attribute{
					Name:        "injected_file_content_bytes",
					Description: `(Optional) Quota value for content bytes of injected files. Changing this updates the existing quotaset.`,
				},
				resource.Attribute{
					Name:        "injected_file_path_bytes",
					Description: `(Optional) Quota value for path bytes of injected files. Changing this updates the existing quotaset.`,
				},
				resource.Attribute{
					Name:        "injected_files",
					Description: `(Optional) Quota value for injected files. Changing this updates the existing quotaset.`,
				},
				resource.Attribute{
					Name:        "key_pairs",
					Description: `(Optional) Quota value for key pairs. Changing this updates the existing quotaset.`,
				},
				resource.Attribute{
					Name:        "metadata_items",
					Description: `(Optional) Quota value for metadata items. Changing this updates the existing quotaset.`,
				},
				resource.Attribute{
					Name:        "ram",
					Description: `(Optional) Quota value for RAM. Changing this updates the existing quotaset.`,
				},
				resource.Attribute{
					Name:        "security_group_rules",
					Description: `(Optional) Quota value for security group rules. Changing this updates the existing quotaset.`,
				},
				resource.Attribute{
					Name:        "security_groups",
					Description: `(Optional) Quota value for security groups. Changing this updates the existing quotaset.`,
				},
				resource.Attribute{
					Name:        "cores",
					Description: `(Optional) Quota value for cores. Changing this updates the existing quotaset.`,
				},
				resource.Attribute{
					Name:        "instances",
					Description: `(Optional) Quota value for instances. Changing this updates the existing quotaset.`,
				},
				resource.Attribute{
					Name:        "server_groups",
					Description: `(Optional) Quota value for server groups. Changing this updates the existing quotaset.`,
				},
				resource.Attribute{
					Name:        "server_group_members",
					Description: `(Optional) Quota value for server groups members. Changing this updates the existing quotaset. ## Attributes Reference The following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "fixed_ips",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "floating_ips",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "injected_file_content_bytes",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "injected_file_path_bytes",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "injected_files",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "key_pairs",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "metadata_items",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "ram",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "security_group_rules",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "security_groups",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "cores",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "instances",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "server_groups",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "server_group_members",
					Description: `See Argument Reference above. ## Import Quotasets can be imported using the ` + "`" + `project_id/region_name` + "`" + `, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_compute_quotaset_v2.quotaset_1 2a0f2240-c5e6-41de-896d-e80d97428d6b/region_1 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "fixed_ips",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "floating_ips",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "injected_file_content_bytes",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "injected_file_path_bytes",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "injected_files",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "key_pairs",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "metadata_items",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "ram",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "security_group_rules",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "security_groups",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "cores",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "instances",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "server_groups",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "server_group_members",
					Description: `See Argument Reference above. ## Import Quotasets can be imported using the ` + "`" + `project_id/region_name` + "`" + `, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_compute_quotaset_v2.quotaset_1 2a0f2240-c5e6-41de-896d-e80d97428d6b/region_1 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_compute_servergroup_v2",
			Category:         "Compute / Nova",
			ShortDescription: `Manages a V2 Server Group resource within OpenStack.`,
			Description:      ``,
			Icon:             "stack-gray.svg",
			Keywords: []string{
				"compute",
				"nova",
				"servergroup",
				"v2",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V2 Compute client. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used. Changing this creates a new server group.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Required) A unique name for the server group. Changing this creates a new server group.`,
				},
				resource.Attribute{
					Name:        "policies",
					Description: `(Optional) A list of exactly one policy name to associate with the server group. See the Policies section for more information. Changing this creates a new server group.`,
				},
				resource.Attribute{
					Name:        "value_specs",
					Description: `(Optional) Map of additional options.`,
				},
				resource.Attribute{
					Name:        "rules",
					Description: `(Optional) The rules which are applied to specified ` + "`" + `policy` + "`" + `. Currently, only the ` + "`" + `max_server_per_host` + "`" + ` rule is supported for the ` + "`" + `anti-affinity` + "`" + ` policy. ## Policies`,
				},
				resource.Attribute{
					Name:        "affinity",
					Description: `All instances/servers launched in this group will be hosted on the same compute node.`,
				},
				resource.Attribute{
					Name:        "anti-affinity",
					Description: `All instances/servers launched in this group will be hosted on different compute nodes.`,
				},
				resource.Attribute{
					Name:        "soft-affinity",
					Description: `All instances/servers launched in this group will be hosted on the same compute node if possible, but if not possible they still will be scheduled instead of failure. To use this policy your OpenStack environment should support Compute service API 2.15 or above.`,
				},
				resource.Attribute{
					Name:        "soft-anti-affinity",
					Description: `All instances/servers launched in this group will be hosted on different compute nodes if possible, but if not possible they still will be scheduled instead of failure. To use this policy your OpenStack environment should support Compute service API 2.15 or above. ## Attributes Reference The following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "policies",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "members",
					Description: `The instances that are part of this server group.`,
				},
				resource.Attribute{
					Name:        "rules",
					Description: `See Argument Reference above. ## Import Server Groups can be imported using the ` + "`" + `id` + "`" + `, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_compute_servergroup_v2.test-sg 1bc30ee9-9d5b-4c30-bdd5-7f1e663f5edf ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "policies",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "members",
					Description: `The instances that are part of this server group.`,
				},
				resource.Attribute{
					Name:        "rules",
					Description: `See Argument Reference above. ## Import Server Groups can be imported using the ` + "`" + `id` + "`" + `, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_compute_servergroup_v2.test-sg 1bc30ee9-9d5b-4c30-bdd5-7f1e663f5edf ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_compute_volume_attach_v2",
			Category:         "Compute / Nova",
			ShortDescription: `Attaches a Block Storage Volume to an Instance.`,
			Description:      ``,
			Icon:             "volume-gray.svg",
			Keywords: []string{
				"compute",
				"nova",
				"volume",
				"attach",
				"v2",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V2 Compute client. A Compute client is needed to create a volume attachment. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used. Changing this creates a new volume attachment.`,
				},
				resource.Attribute{
					Name:        "instance_id",
					Description: `(Required) The ID of the Instance to attach the Volume to.`,
				},
				resource.Attribute{
					Name:        "volume_id",
					Description: `(Required) The ID of the Volume to attach to an Instance.`,
				},
				resource.Attribute{
					Name:        "device",
					Description: `(Optional) The device of the volume attachment (ex: ` + "`" + `/dev/vdc` + "`" + `). _NOTE_: Being able to specify a device is dependent upon the hypervisor in use. There is a chance that the device specified in Terraform will not be the same device the hypervisor chose. If this happens, Terraform will wish to update the device upon subsequent applying which will cause the volume to be detached and reattached indefinitely. Please use with caution.`,
				},
				resource.Attribute{
					Name:        "multiattach",
					Description: `(Optional) Enable attachment of multiattach-capable volumes.`,
				},
				resource.Attribute{
					Name:        "tag",
					Description: `(Optional) Add a device role tag that is applied to the volume when attaching it to the VM. Changing this creates a new volume attachment with the new tag. Requires microversion >= 2.49.`,
				},
				resource.Attribute{
					Name:        "vendor_options",
					Description: `(Optional) Map of additional vendor-specific options. Supported options are described below. The ` + "`" + `vendor_options` + "`" + ` block supports:`,
				},
				resource.Attribute{
					Name:        "ignore_volume_confirmation",
					Description: `(Optional) Boolean to control whether to ignore volume status confirmation of the attached volume. This can be helpful to work with some OpenStack clouds which don't have the Block Storage V3 API available. ## Attributes Reference The following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "instance_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "volume_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "device",
					Description: `See Argument Reference above. _NOTE_: The correctness of this information is dependent upon the hypervisor in use. In some cases, this should not be used as an authoritative piece of information.`,
				},
				resource.Attribute{
					Name:        "multiattach",
					Description: `See Argument Reference above. ## Import Volume Attachments can be imported using the Instance ID and Volume ID separated by a slash, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_compute_volume_attach_v2.va_1 89c60255-9bd6-460c-822a-e2b959ede9d2/45670584-225f-46c3-b33e-6707b589b666 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "instance_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "volume_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "device",
					Description: `See Argument Reference above. _NOTE_: The correctness of this information is dependent upon the hypervisor in use. In some cases, this should not be used as an authoritative piece of information.`,
				},
				resource.Attribute{
					Name:        "multiattach",
					Description: `See Argument Reference above. ## Import Volume Attachments can be imported using the Instance ID and Volume ID separated by a slash, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_compute_volume_attach_v2.va_1 89c60255-9bd6-460c-822a-e2b959ede9d2/45670584-225f-46c3-b33e-6707b589b666 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_containerinfra_cluster_v1",
			Category:         "Container Infra / Magnum",
			ShortDescription: `Manages a V1 Magnum cluster resource within OpenStack.`,
			Description:      ``,
			Keywords: []string{
				"container",
				"infra",
				"magnum",
				"containerinfra",
				"cluster",
				"v1",
			},
			Arguments:  []resource.Attribute{},
			Attributes: []resource.Attribute{},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_containerinfra_clustertemplate_v1",
			Category:         "Container Infra / Magnum",
			ShortDescription: `Manages a V1 Magnum cluster template resource within OpenStack.`,
			Description:      ``,
			Keywords: []string{
				"container",
				"infra",
				"magnum",
				"containerinfra",
				"clustertemplate",
				"v1",
			},
			Arguments:  []resource.Attribute{},
			Attributes: []resource.Attribute{},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_containerinfra_nodegroup_v1",
			Category:         "Container Infra / Magnum",
			ShortDescription: `Manages a V1 Magnum node group resource within OpenStack.`,
			Description:      ``,
			Keywords: []string{
				"container",
				"infra",
				"magnum",
				"containerinfra",
				"nodegroup",
				"v1",
			},
			Arguments:  []resource.Attribute{},
			Attributes: []resource.Attribute{},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_db_configuration_v1",
			Category:         "Databases / Trove",
			ShortDescription: `Manages a V1 DB configuration resource within OpenStack.`,
			Description:      ``,
			Icon:             "db-gray.svg",
			Keywords: []string{
				"databases",
				"trove",
				"db",
				"configuration",
				"v1",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Required) The region in which to create the db instance. Changing this creates a new instance.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Required) A unique name for the resource.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `(Optional) Description of the resource.`,
				},
				resource.Attribute{
					Name:        "datastore",
					Description: `(Required) An array of database engine type and version. The datastore object structure is documented below. Changing this creates resource.`,
				},
				resource.Attribute{
					Name:        "configuration",
					Description: `(Optional) An array of configuration parameter name and value. Can be specified multiple times. The configuration object structure is documented below. The ` + "`" + `datastore` + "`" + ` block supports:`,
				},
				resource.Attribute{
					Name:        "type",
					Description: `(Required) Database engine type to be used with this configuration. Changing this creates a new resource.`,
				},
				resource.Attribute{
					Name:        "version",
					Description: `(Required) Version of database engine type to be used with this configuration. Changing this creates a new resource. The ` + "`" + `configuration` + "`" + ` block supports:`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Optional) Configuration parameter name. Changing this creates a new resource.`,
				},
				resource.Attribute{
					Name:        "value",
					Description: `(Optional) Configuration parameter value. Changing this creates a new resource.`,
				},
				resource.Attribute{
					Name:        "string_type",
					Description: `(Optional) Whether or not to store configuration parameter value as string. Changing this creates a new resource. See the below note for more information. ## Attributes Reference The following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "datastore/type",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "datastore/version",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "configuration/name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "configuration/value",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "configuration/string_type",
					Description: `See Argument Reference above. ## Types of configuration parameter values Openstack API requires to store some database configuration parameter's values as strings, even if they contain numbers. To force store their values as strings set ` + "`" + `string_type` + "`" + ` to ` + "`" + `true` + "`" + `. Otherwise Terraform will try to store them as number what can cause error from Openstack API like below: ` + "`" + `` + "`" + `` + "`" + ` "The value provided for the configuration parameter log_min_duration_statement is not of type string." ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "datastore/type",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "datastore/version",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "configuration/name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "configuration/value",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "configuration/string_type",
					Description: `See Argument Reference above. ## Types of configuration parameter values Openstack API requires to store some database configuration parameter's values as strings, even if they contain numbers. To force store their values as strings set ` + "`" + `string_type` + "`" + ` to ` + "`" + `true` + "`" + `. Otherwise Terraform will try to store them as number what can cause error from Openstack API like below: ` + "`" + `` + "`" + `` + "`" + ` "The value provided for the configuration parameter log_min_duration_statement is not of type string." ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_db_database_v1",
			Category:         "Databases / Trove",
			ShortDescription: `Manages a V1 database resource within OpenStack.`,
			Description:      ``,
			Icon:             "db-gray.svg",
			Keywords: []string{
				"databases",
				"trove",
				"db",
				"database",
				"v1",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to create the database. Changing this creates a new database.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Required) A unique name for the resource.`,
				},
				resource.Attribute{
					Name:        "instance_id",
					Description: `(Required) The ID for the database instance. ## Attributes Reference The following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "instance_id",
					Description: `See Argument Reference above. ## Import Databases can be imported by using ` + "`" + `instance-id/db-name` + "`" + `, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_db_database_v1.mydb 7b9e3cd3-00d9-449c-b074-8439f8e274fa/mydb ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "instance_id",
					Description: `See Argument Reference above. ## Import Databases can be imported by using ` + "`" + `instance-id/db-name` + "`" + `, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_db_database_v1.mydb 7b9e3cd3-00d9-449c-b074-8439f8e274fa/mydb ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_db_instance_v1",
			Category:         "Databases / Trove",
			ShortDescription: `Manages a V1 DB instance resource within OpenStack.`,
			Description:      ``,
			Icon:             "db-gray.svg",
			Keywords: []string{
				"databases",
				"trove",
				"db",
				"instance",
				"v1",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to create the db instance. Changing this creates a new instance.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Required) A unique name for the resource.`,
				},
				resource.Attribute{
					Name:        "flavor_id",
					Description: `(Required) The flavor ID of the desired flavor for the instance. Changing this creates new instance.`,
				},
				resource.Attribute{
					Name:        "configuration_id",
					Description: `(Optional) Configuration ID to be attached to the instance. Database instance will be rebooted when configuration is detached.`,
				},
				resource.Attribute{
					Name:        "size",
					Description: `(Required) Specifies the volume size in GB. Changing this creates new instance.`,
				},
				resource.Attribute{
					Name:        "volume_type",
					Description: `(Optional) Specifies the volume type to use. If you want to specify a volume type, you must also specify a volume size. Changing this creates new instance.`,
				},
				resource.Attribute{
					Name:        "datastore",
					Description: `(Required) An array of database engine type and version. The datastore object structure is documented below. Changing this creates a new instance.`,
				},
				resource.Attribute{
					Name:        "network",
					Description: `(Optional) An array of one or more networks to attach to the instance. The network object structure is documented below. Changing this creates a new instance.`,
				},
				resource.Attribute{
					Name:        "user",
					Description: `(Optional) An array of username, password, host and databases. The user object structure is documented below.`,
				},
				resource.Attribute{
					Name:        "database",
					Description: `(Optional) An array of database name, charset and collate. The database object structure is documented below. The ` + "`" + `datastore` + "`" + ` block supports:`,
				},
				resource.Attribute{
					Name:        "type",
					Description: `(Required) Database engine type to be used in new instance. Changing this creates a new instance.`,
				},
				resource.Attribute{
					Name:        "version",
					Description: `(Required) Version of database engine type to be used in new instance. Changing this creates a new instance. The ` + "`" + `network` + "`" + ` block supports:`,
				},
				resource.Attribute{
					Name:        "uuid",
					Description: `(Required unless ` + "`" + `port` + "`" + ` is provided) The network UUID to attach to the instance. Changing this creates a new instance.`,
				},
				resource.Attribute{
					Name:        "port",
					Description: `(Required unless ` + "`" + `uuid` + "`" + ` is provided) The port UUID of a network to attach to the instance. Changing this creates a new instance.`,
				},
				resource.Attribute{
					Name:        "fixed_ip_v4",
					Description: `(Optional) Specifies a fixed IPv4 address to be used on this network. Changing this creates a new instance.`,
				},
				resource.Attribute{
					Name:        "fixed_ip_v6",
					Description: `(Optional) Specifies a fixed IPv6 address to be used on this network. Changing this creates a new instance. The ` + "`" + `user` + "`" + ` block supports:`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Optional) Username to be created on new instance. Changing this creates a new instance.`,
				},
				resource.Attribute{
					Name:        "password",
					Description: `(Optional) User's password. Changing this creates a new instance.`,
				},
				resource.Attribute{
					Name:        "host",
					Description: `(Optional) An ip address or % sign indicating what ip addresses can connect with this user credentials. Changing this creates a new instance.`,
				},
				resource.Attribute{
					Name:        "databases",
					Description: `(Optional) A list of databases that user will have access to. If not specified, user has access to all databases on th einstance. Changing this creates a new instance. The ` + "`" + `database` + "`" + ` block supports:`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Optional) Database to be created on new instance. Changing this creates a new instance.`,
				},
				resource.Attribute{
					Name:        "collate",
					Description: `(Optional) Database collation. Changing this creates a new instance.`,
				},
				resource.Attribute{
					Name:        "charset",
					Description: `(Optional) Database character set. Changing this creates a new instance. ## Attributes Reference The following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "size",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "volume_type",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "flavor_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "configuration_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "datastore/type",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "datastore/version",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "network/uuid",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "network/port",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "network/fixed_ip_v4",
					Description: `The Fixed IPv4 address of the Instance on that network.`,
				},
				resource.Attribute{
					Name:        "network/fixed_ip_v6",
					Description: `The Fixed IPv6 address of the Instance on that`,
				},
				resource.Attribute{
					Name:        "database/name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "database/collate",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "database/charset",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "user/name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "user/password",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "user/databases",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "user/host",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "addresses",
					Description: `A list of IP addresses assigned to the instance.`,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "size",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "volume_type",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "flavor_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "configuration_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "datastore/type",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "datastore/version",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "network/uuid",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "network/port",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "network/fixed_ip_v4",
					Description: `The Fixed IPv4 address of the Instance on that network.`,
				},
				resource.Attribute{
					Name:        "network/fixed_ip_v6",
					Description: `The Fixed IPv6 address of the Instance on that`,
				},
				resource.Attribute{
					Name:        "database/name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "database/collate",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "database/charset",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "user/name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "user/password",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "user/databases",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "user/host",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "addresses",
					Description: `A list of IP addresses assigned to the instance.`,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_db_user_v1",
			Category:         "Databases / Trove",
			ShortDescription: `Manages a V1 database user resource within OpenStack.`,
			Description:      ``,
			Icon:             "db-gray.svg",
			Keywords: []string{
				"databases",
				"trove",
				"db",
				"user",
				"v1",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to create the db user. Changing this creates a new user.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Required) A unique name for the resource.`,
				},
				resource.Attribute{
					Name:        "instance_id",
					Description: `(Required) The ID for the database instance.`,
				},
				resource.Attribute{
					Name:        "password",
					Description: `(Required) User's password.`,
				},
				resource.Attribute{
					Name:        "databases",
					Description: `(Optional) A list of database user should have access to. ## Attributes Reference The following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "instance_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "password",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "databases",
					Description: `See Argument Reference above.`,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "instance_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "password",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "databases",
					Description: `See Argument Reference above.`,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_dns_quota_v2",
			Category:         "DNS / Designate",
			ShortDescription: `Manages DNS quota in OpenStack DNS Service.`,
			Description:      ``,
			Keywords: []string{
				"dns",
				"designate",
				"quota",
				"v2",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V2 DNS client. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used. Changing this creates a new DNS quota.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `(Required) ID of the project to manage quota. Changing this creates new quota.`,
				},
				resource.Attribute{
					Name:        "api_export_size",
					Description: `(Optional) The maximum number of zones that can be exported via the API.`,
				},
				resource.Attribute{
					Name:        "recordset_records",
					Description: `(Optional) The maximum number of records in a recordset.`,
				},
				resource.Attribute{
					Name:        "zone_records",
					Description: `(Optional) The maximum number of records in a zone.`,
				},
				resource.Attribute{
					Name:        "zone_recordsets",
					Description: `(Optional) The maximum number of recordsets in a zone.`,
				},
				resource.Attribute{
					Name:        "zones",
					Description: `(Optional) The maximum number of zones that can be created. ## Attributes Reference The following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "api_export_size",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "recordset_records",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "zone_records",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "zone_recordsets",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "zones",
					Description: `See Argument Reference above. ## Import Quotas can be imported using the ` + "`" + `project_id/region_name` + "`" + `, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_dns_quota_v2.quota_1 2a0f2240-c5e6-41de-896d-e80d97428d6b/region_1 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "api_export_size",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "recordset_records",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "zone_records",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "zone_recordsets",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "zones",
					Description: `See Argument Reference above. ## Import Quotas can be imported using the ` + "`" + `project_id/region_name` + "`" + `, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_dns_quota_v2.quota_1 2a0f2240-c5e6-41de-896d-e80d97428d6b/region_1 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_dns_recordset_v2",
			Category:         "DNS / Designate",
			ShortDescription: `Manages a DNS record set in the OpenStack DNS Service`,
			Description:      ``,
			Keywords: []string{
				"dns",
				"designate",
				"recordset",
				"v2",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V2 DNS client. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used. Changing this creates a new DNS record set.`,
				},
				resource.Attribute{
					Name:        "zone_id",
					Description: `(Required) The ID of the zone in which to create the record set. Changing this creates a new DNS record set.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Required) The name of the record set. Note the ` + "`" + `.` + "`" + ` at the end of the name. Changing this creates a new DNS record set.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `(Optional) The ID of the project DNS zone is created for, sets ` + "`" + `X-Auth-Sudo-Tenant-ID` + "`" + ` header (requires an assigned user role in target project)`,
				},
				resource.Attribute{
					Name:        "type",
					Description: `(Optional) The type of record set. Examples: "A", "MX". Changing this creates a new DNS record set.`,
				},
				resource.Attribute{
					Name:        "ttl",
					Description: `(Optional) The time to live (TTL) of the record set.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `(Optional) A description of the record set.`,
				},
				resource.Attribute{
					Name:        "records",
					Description: `(Required) An array of DNS records.`,
				},
				resource.Attribute{
					Name:        "value_specs",
					Description: `(Optional) Map of additional options. Changing this creates a new record set.`,
				},
				resource.Attribute{
					Name:        "disable_status_check",
					Description: `(Optional) Disable wait for recordset to reach ACTIVE status. This argumen is disabled by default. If it is set to true, the recordset will be considered as created/updated/deleted if OpenStack request returned success. ## Attributes Reference The following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "type",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "ttl",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "records",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "zone_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "value_specs",
					Description: `See Argument Reference above. ## Import This resource can be imported by specifying the zone ID and recordset ID with an optional project ID as a prefix: ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_dns_recordset_v2.recordset_1 project_id/zone_id/recordset_id $ terraform import openstack_dns_recordset_v2.recordset_1 zone_id/recordset_id ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "type",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "ttl",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "records",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "zone_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "value_specs",
					Description: `See Argument Reference above. ## Import This resource can be imported by specifying the zone ID and recordset ID with an optional project ID as a prefix: ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_dns_recordset_v2.recordset_1 project_id/zone_id/recordset_id $ terraform import openstack_dns_recordset_v2.recordset_1 zone_id/recordset_id ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_dns_transfer_accept_v2",
			Category:         "DNS / Designate",
			ShortDescription: `Manages a DNS zone Transfer accept in the OpenStack DNS Service`,
			Description:      ``,
			Keywords: []string{
				"dns",
				"designate",
				"transfer",
				"accept",
				"v2",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V2 DNS client. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used. Changing this creates a new DNS zone zone transfer accept.`,
				},
				resource.Attribute{
					Name:        "zone_transfer_request_id",
					Description: `(Required) The ID of the zone transfer request.`,
				},
				resource.Attribute{
					Name:        "key",
					Description: `(Required) The transfer key.`,
				},
				resource.Attribute{
					Name:        "value_specs",
					Description: `(Optional) Map of additional options. Changing this creates a new transfer accept.`,
				},
				resource.Attribute{
					Name:        "disable_status_check",
					Description: `(Optional) Disable wait for zone to reach ACTIVE status. The check is enabled by default. If this argument is true, zone will be considered as created/updated if OpenStack accept returned success. ## Attributes Reference The following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "zone_transfer_request_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "key",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "value_specs",
					Description: `See Argument Reference above. ## Import This resource can be imported by specifying the transferAccept ID: ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_dns_transfer_accept_v2.accept_1 accept_id ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "zone_transfer_request_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "key",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "value_specs",
					Description: `See Argument Reference above. ## Import This resource can be imported by specifying the transferAccept ID: ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_dns_transfer_accept_v2.accept_1 accept_id ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_dns_transfer_request_v2",
			Category:         "DNS / Designate",
			ShortDescription: `Manages a DNS zone Transfer request in the OpenStack DNS Service`,
			Description:      ``,
			Keywords: []string{
				"dns",
				"designate",
				"transfer",
				"request",
				"v2",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V2 DNS client. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used. Changing this creates a new DNS zone zone transfer accept.`,
				},
				resource.Attribute{
					Name:        "zone_id",
					Description: `(Required) The ID of the zone for which to create the transfer request.`,
				},
				resource.Attribute{
					Name:        "target_project_id",
					Description: `(Optional) The target Project ID to transfer to.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `(Optional) A description of the zone tranfer request.`,
				},
				resource.Attribute{
					Name:        "value_specs",
					Description: `(Optional) Map of additional options. Changing this creates a new transfer request.`,
				},
				resource.Attribute{
					Name:        "disable_status_check",
					Description: `(Optional) Disable wait for zone to reach ACTIVE status. The check is enabled by default. If this argument is true, zone will be considered as created/updated if OpenStack request returned success. ## Attributes Reference The following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "zone_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "target_project_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "value_specs",
					Description: `See Argument Reference above. ## Import This resource can be imported by specifying the transferRequest ID: ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_dns_transfer_request_v2.request_1 request_id ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "zone_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "target_project_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "value_specs",
					Description: `See Argument Reference above. ## Import This resource can be imported by specifying the transferRequest ID: ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_dns_transfer_request_v2.request_1 request_id ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_dns_zone_share_v2",
			Category:         "DNS / Designate",
			ShortDescription: `Manages the sharing of a DNS zone in the OpenStack DNS Service.`,
			Description:      ``,
			Keywords: []string{
				"dns",
				"designate",
				"zone",
				"share",
				"v2",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V2 DNS client. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used. Changing this creates a new DNS zone share.`,
				},
				resource.Attribute{
					Name:        "zone_id",
					Description: `(Required) The ID of the DNS zone to be shared.`,
				},
				resource.Attribute{
					Name:        "target_project_id",
					Description: `(Required) The ID of the target project with which the DNS zone will be shared.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `(Optional) The ID of the project DNS zone is created for, sets ` + "`" + `X-Auth-Sudo-Tenant-ID` + "`" + ` header (requires an assigned user role in target project). ## Attributes Reference The following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "zone_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "target_project_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `See Argument Reference above. ## Import DNS zone share can be imported by specifying the zone ID with share ID and optional project ID: ` + "`" + `` + "`" + `` + "`" + `bash $ terraform import openstack_dns_zone_share_v2.share_1 60cbdc69-64f9-49ee-b294-352e71e22827/0e1dae51-aee2-4b44-962f-885bb69f3a5c $ terraform import openstack_dns_zone_share_v2.share_1 60cbdc69-64f9-49ee-b294-352e71e22827/0e1dae51-aee2-4b44-962f-885bb69f3a5c/eb92139f6c054a878852ac9e8cbe612a ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "zone_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "target_project_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `See Argument Reference above. ## Import DNS zone share can be imported by specifying the zone ID with share ID and optional project ID: ` + "`" + `` + "`" + `` + "`" + `bash $ terraform import openstack_dns_zone_share_v2.share_1 60cbdc69-64f9-49ee-b294-352e71e22827/0e1dae51-aee2-4b44-962f-885bb69f3a5c $ terraform import openstack_dns_zone_share_v2.share_1 60cbdc69-64f9-49ee-b294-352e71e22827/0e1dae51-aee2-4b44-962f-885bb69f3a5c/eb92139f6c054a878852ac9e8cbe612a ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_dns_zone_v2",
			Category:         "DNS / Designate",
			ShortDescription: `Manages a DNS zone in the OpenStack DNS Service`,
			Description:      ``,
			Keywords: []string{
				"dns",
				"designate",
				"zone",
				"v2",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V2 DNS client. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used. Changing this creates a new DNS zone.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Required) The name of the zone. Note the ` + "`" + `.` + "`" + ` at the end of the name. Changing this creates a new DNS zone.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `(Optional) The ID of the project DNS zone is created for, sets ` + "`" + `X-Auth-Sudo-Tenant-ID` + "`" + ` header (requires an assigned user role in target project).`,
				},
				resource.Attribute{
					Name:        "email",
					Description: `(Optional) The email contact for the zone record.`,
				},
				resource.Attribute{
					Name:        "type",
					Description: `(Optional) The type of zone. Can either be ` + "`" + `PRIMARY` + "`" + ` or ` + "`" + `SECONDARY` + "`" + `. Changing this creates a new zone.`,
				},
				resource.Attribute{
					Name:        "attributes",
					Description: `(Optional) Attributes for the DNS Service scheduler. Changing this creates a new zone.`,
				},
				resource.Attribute{
					Name:        "ttl",
					Description: `(Optional) The time to live (TTL) of the zone.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `(Optional) A description of the zone.`,
				},
				resource.Attribute{
					Name:        "masters",
					Description: `(Optional) An array of master DNS servers. For when ` + "`" + `type` + "`" + ` is ` + "`" + `SECONDARY` + "`" + `.`,
				},
				resource.Attribute{
					Name:        "value_specs",
					Description: `(Optional) Map of additional options. Changing this creates a new zone.`,
				},
				resource.Attribute{
					Name:        "disable_status_check",
					Description: `(Optional) Disable wait for zone to reach ACTIVE status. The check is enabled by default. If this argument is true, zone will be considered as created/updated if OpenStack request returned success. ## Attributes Reference The following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "email",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "type",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "attributes",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "ttl",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "masters",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "value_specs",
					Description: `See Argument Reference above. ## Import This resource can be imported by specifying the zone ID with optional project ID: ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_dns_zone_v2.zone_1 zone_id $ terraform import openstack_dns_zone_v2.zone_1 zone_id/project_id ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "email",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "type",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "attributes",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "ttl",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "masters",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "value_specs",
					Description: `See Argument Reference above. ## Import This resource can be imported by specifying the zone ID with optional project ID: ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_dns_zone_v2.zone_1 zone_id $ terraform import openstack_dns_zone_v2.zone_1 zone_id/project_id ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_fw_group_v2",
			Category:         "FWaaS / Neutron",
			ShortDescription: `Manages a v2 firewall group resource within OpenStack.`,
			Description:      ``,
			Keywords: []string{
				"fwaas",
				"neutron",
				"fw",
				"group",
				"v2",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the v2 networking client. A networking client is needed to create a firewall group. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used. Changing this creates a new firewall group.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Optional) A name for the firewall group. Changing this updates the ` + "`" + `name` + "`" + ` of an existing firewall.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `(Optional) A description for the firewall group. Changing this updates the ` + "`" + `description` + "`" + ` of an existing firewall group.`,
				},
				resource.Attribute{
					Name:        "tenant_id",
					Description: `(Optional) - This argument conflicts and is interchangeable with ` + "`" + `project_id` + "`" + `. The owner of the firewall group. Required if admin wants to create a firewall group for another tenant. Changing this creates a new firewall group.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `(Optional) - This argument conflicts and is interchangeable with ` + "`" + `tenant_id` + "`" + `. The owner of the firewall group. Required if admin wants to create a firewall group for another project. Changing this creates a new firewall group.`,
				},
				resource.Attribute{
					Name:        "ingress_firewall_policy_id",
					Description: `(Optional) The ingress firewall policy resource id for the firewall group. Changing this updates the ` + "`" + `ingress_firewall_policy_id` + "`" + ` of an existing firewall group.`,
				},
				resource.Attribute{
					Name:        "egress_firewall_policy_id",
					Description: `(Optional) The egress firewall policy resource id for the firewall group. Changing this updates the ` + "`" + `egress_firewall_policy_id` + "`" + ` of an existing firewall group.`,
				},
				resource.Attribute{
					Name:        "admin_state_up",
					Description: `(Optional) Administrative up/down status for the firewall group (must be "true" or "false" if provided - defaults to "true"). Changing this updates the ` + "`" + `admin_state_up` + "`" + ` of an existing firewall group.`,
				},
				resource.Attribute{
					Name:        "ports",
					Description: `(Optional) Port(s) to associate this firewall group with. Must be a list of strings. Changing this updates the associated ports of an existing firewall group.`,
				},
				resource.Attribute{
					Name:        "shared",
					Description: `(Optional) Sharing status of the firewall group (must be "true" or "false" if provided). If this is "true" the firewall group is visible to, and can be used in, firewalls in other tenants. Changing this updates the ` + "`" + `shared` + "`" + ` status of an existing firewall group. Only administrative users can specify if the firewall group should be shared. ## Attributes Reference The following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "tenant_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "ingress_firewall_policy_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "egress_firewall_policy_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "admin_state_up",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "ports",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "shared",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "status",
					Description: `The status of the firewall group. ## Import Firewall groups can be imported using the ` + "`" + `id` + "`" + `, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_fw_group_v2.group_1 c9e39fb2-ce20-46c8-a964-25f3898c7a97 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "tenant_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "ingress_firewall_policy_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "egress_firewall_policy_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "admin_state_up",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "ports",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "shared",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "status",
					Description: `The status of the firewall group. ## Import Firewall groups can be imported using the ` + "`" + `id` + "`" + `, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_fw_group_v2.group_1 c9e39fb2-ce20-46c8-a964-25f3898c7a97 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_fw_policy_v2",
			Category:         "FWaaS / Neutron",
			ShortDescription: `Manages a v2 firewall policy resource within OpenStack.`,
			Description:      ``,
			Keywords: []string{
				"fwaas",
				"neutron",
				"fw",
				"policy",
				"v2",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the v2 networking client. A networking client is needed to create a firewall policy. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used. Changing this creates a new firewall policy.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Optional) A name for the firewall policy. Changing this updates the ` + "`" + `name` + "`" + ` of an existing firewall policy.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `(Optional) A description for the firewall policy. Changing this updates the ` + "`" + `description` + "`" + ` of an existing firewall policy.`,
				},
				resource.Attribute{
					Name:        "tenant_id",
					Description: `(Optional) - This argument conflicts and is interchangeable with ` + "`" + `project_id` + "`" + `. The owner of the firewall policy. Required if admin wants to create a firewall policy for another tenant. Changing this creates a new firewall policy.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `(Optional) - This argument conflicts and is interchangeable with ` + "`" + `tenant_id` + "`" + `. The owner of the firewall policy. Required if admin wants to create a firewall policy for another project. Changing this creates a new firewall policy.`,
				},
				resource.Attribute{
					Name:        "rules",
					Description: `(Optional) An array of one or more firewall rules that comprise the policy. Changing this results in adding/removing rules from the existing firewall policy.`,
				},
				resource.Attribute{
					Name:        "audited",
					Description: `(Optional) Audit status of the firewall policy (must be "true" or "false" if provided - defaults to "false"). This status is set to "false" whenever the firewall policy or any of its rules are changed. Changing this updates the ` + "`" + `audited` + "`" + ` status of an existing firewall policy.`,
				},
				resource.Attribute{
					Name:        "shared",
					Description: `(Optional) Sharing status of the firewall policy (must be "true" or "false" if provided). If this is "true" the policy is visible to, and can be used in, firewalls in other tenants. Changing this updates the ` + "`" + `shared` + "`" + ` status of an existing firewall policy. Only administrative users can specify if the policy should be shared. ## Attributes Reference The following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "tenant_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "rules",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "audited",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "shared",
					Description: `See Argument Reference above. ## Import Firewall Policies can be imported using the ` + "`" + `id` + "`" + `, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_fw_policy_v2.policy_1 07f422e6-c596-474b-8b94-fe2c12506ce0 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "tenant_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "rules",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "audited",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "shared",
					Description: `See Argument Reference above. ## Import Firewall Policies can be imported using the ` + "`" + `id` + "`" + `, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_fw_policy_v2.policy_1 07f422e6-c596-474b-8b94-fe2c12506ce0 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_fw_rule_v2",
			Category:         "FWaaS / Neutron",
			ShortDescription: `Manages a v2 firewall rule resource within OpenStack.`,
			Description:      ``,
			Keywords: []string{
				"fwaas",
				"neutron",
				"fw",
				"rule",
				"v2",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the v2 networking client. A networking client is needed to create a firewall rule. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used. Changing this creates a new firewall rule.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Optional) A unique name for the firewall rule. Changing this updates the ` + "`" + `name` + "`" + ` of an existing firewall rule.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `(Optional) A description for the firewall rule. Changing this updates the ` + "`" + `description` + "`" + ` of an existing firewall rule.`,
				},
				resource.Attribute{
					Name:        "tenant_id",
					Description: `(Optional) - This argument conflicts and is interchangeable with ` + "`" + `project_id` + "`" + `. The owner of the firewall rule. Required if admin wants to create a firewall rule for another tenant. Changing this creates a new firewall rule.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `(Optional) - This argument conflicts and is interchangeable with ` + "`" + `tenant_id` + "`" + `. The owner of the firewall rule. Required if admin wants to create a firewall rule for another project. Changing this creates a new firewall rule.`,
				},
				resource.Attribute{
					Name:        "protocol",
					Description: `(Optional; Required if ` + "`" + `source_port` + "`" + ` or ` + "`" + `destination_port` + "`" + ` is not empty) The protocol type on which the firewall rule operates. Valid values are: ` + "`" + `tcp` + "`" + `, ` + "`" + `udp` + "`" + `, ` + "`" + `icmp` + "`" + `, and ` + "`" + `any` + "`" + `. Changing this updates the ` + "`" + `protocol` + "`" + ` of an existing firewall rule. Default is ` + "`" + `any` + "`" + `.`,
				},
				resource.Attribute{
					Name:        "action",
					Description: `(Optional) Action to be taken (must be "allow", "deny" or "reject") when the firewall rule matches. Changing this updates the ` + "`" + `action` + "`" + ` of an existing firewall rule. Default is ` + "`" + `deny` + "`" + `.`,
				},
				resource.Attribute{
					Name:        "ip_version",
					Description: `(Optional) IP version, either 4 or 6. Changing this updates the ` + "`" + `ip_version` + "`" + ` of an existing firewall rule. Default is ` + "`" + `4` + "`" + `.`,
				},
				resource.Attribute{
					Name:        "source_ip_address",
					Description: `(Optional) The source IP address on which the firewall rule operates. Changing this updates the ` + "`" + `source_ip_address` + "`" + ` of an existing firewall rule.`,
				},
				resource.Attribute{
					Name:        "destination_ip_address",
					Description: `(Optional) The destination IP address on which the firewall rule operates. Changing this updates the ` + "`" + `destination_ip_address` + "`" + ` of an existing firewall rule.`,
				},
				resource.Attribute{
					Name:        "source_port",
					Description: `(Optional) The source port on which the firewall rule operates. Changing this updates the ` + "`" + `source_port` + "`" + ` of an existing firewall rule. Require not ` + "`" + `any` + "`" + ` or empty protocol.`,
				},
				resource.Attribute{
					Name:        "destination_port",
					Description: `(Optional) The destination port on which the firewall rule operates. Changing this updates the ` + "`" + `destination_port` + "`" + ` of an existing firewall rule. Require not ` + "`" + `any` + "`" + ` or empty protocol.`,
				},
				resource.Attribute{
					Name:        "shared",
					Description: `(Optional) Sharing status of the firewall rule (must be "true" or "false" if provided). If this is "true" the policy is visible to, and can be used in, firewalls in other tenants. Changing this updates the ` + "`" + `shared` + "`" + ` status of an existing firewall policy. On`,
				},
				resource.Attribute{
					Name:        "enabled",
					Description: `(Optional) Enabled status for the firewall rule (must be "true" or "false" if provided - defaults to "true"). Changing this updates the ` + "`" + `enabled` + "`" + ` status of an existing firewall rule. ## Attributes Reference The following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "tenant_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "protocol",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "action",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "ip_version",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "source_ip_address",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "destination_ip_address",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "source_port",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "destination_port",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "shared",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "enabled",
					Description: `See Argument Reference above. ## Import Firewall Rules can be imported using the ` + "`" + `id` + "`" + `, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_fw_rule_v2.rule_1 8dbc0c28-e49c-463f-b712-5c5d1bbac327 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "tenant_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "protocol",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "action",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "ip_version",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "source_ip_address",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "destination_ip_address",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "source_port",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "destination_port",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "shared",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "enabled",
					Description: `See Argument Reference above. ## Import Firewall Rules can be imported using the ` + "`" + `id` + "`" + `, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_fw_rule_v2.rule_1 8dbc0c28-e49c-463f-b712-5c5d1bbac327 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_identity_application_credential_v3",
			Category:         "Identity / Keystone",
			ShortDescription: `Manages a V3 Application Credential resource within OpenStack Keystone.`,
			Description:      ``,
			Keywords: []string{
				"identity",
				"keystone",
				"application",
				"credential",
				"v3",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V3 Keystone client. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used. Changing this creates a new application credential.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Required) A name of the application credential. Changing this creates a new application credential.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `(Optional) A description of the application credential. Changing this creates a new application credential.`,
				},
				resource.Attribute{
					Name:        "unrestricted",
					Description: `(Optional) A flag indicating whether the application credential may be used for creation or destruction of other application credentials or trusts. Changing this creates a new application credential.`,
				},
				resource.Attribute{
					Name:        "secret",
					Description: `(Optional) The secret for the application credential. If omitted, it will be generated by the server. Changing this creates a new application credential.`,
				},
				resource.Attribute{
					Name:        "roles",
					Description: `(Optional) A collection of one or more role names, which this application credential has to be associated with its project. If omitted, all the current user's roles within the scoped project will be inherited by a new application credential. Changing this creates a new application credential.`,
				},
				resource.Attribute{
					Name:        "access_rules",
					Description: `(Optional) A collection of one or more access rules, which this application credential allows to follow. The structure is described below. Changing this creates a new application credential.`,
				},
				resource.Attribute{
					Name:        "expires_at",
					Description: `(Optional) The expiration time of the application credential in the RFC3339 timestamp format (e.g. ` + "`" + `2019-03-09T12:58:49Z` + "`" + `). If omitted, an application credential will never expire. Changing this creates a new application credential. The ` + "`" + `access_rules` + "`" + ` block supports:`,
				},
				resource.Attribute{
					Name:        "id",
					Description: `(Computed) The ID of the existing access rule. The access rule ID of another application credential can be provided.`,
				},
				resource.Attribute{
					Name:        "path",
					Description: `(Optional) The API path that the application credential is permitted to access. May use named wildcards such as`,
				},
				resource.Attribute{
					Name:        "service",
					Description: `(Optional) The service type identifier for the service that the application credential is granted to access. Must be a service type that is listed in the service catalog and not a code name for a service. E.g.`,
				},
				resource.Attribute{
					Name:        "method",
					Description: `(Optional) The request method that the application credential is permitted to use for a given API endpoint. Allowed values: ` + "`" + `POST` + "`" + `, ` + "`" + `GET` + "`" + `, ` + "`" + `HEAD` + "`" + `, ` + "`" + `PATCH` + "`" + `, ` + "`" + `PUT` + "`" + ` and ` + "`" + `DELETE` + "`" + `. ## Attributes Reference The following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "unrestricted",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "secret",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "roles",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "access_rules",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "expires_at",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `The ID of the project the application credential was created for and that authentication requests using this application credential will be scoped to. ## Import Application Credentials can be imported using the ` + "`" + `id` + "`" + `, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_identity_application_credential_v3.application_credential_1 c17304b7-0953-4738-abb0-67005882b0a0 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "unrestricted",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "secret",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "roles",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "access_rules",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "expires_at",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `The ID of the project the application credential was created for and that authentication requests using this application credential will be scoped to. ## Import Application Credentials can be imported using the ` + "`" + `id` + "`" + `, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_identity_application_credential_v3.application_credential_1 c17304b7-0953-4738-abb0-67005882b0a0 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_identity_ec2_credential_v3",
			Category:         "Identity / Keystone",
			ShortDescription: `Manages a V3 EC2 Credential resource within OpenStack Keystone.`,
			Description:      ``,
			Keywords: []string{
				"identity",
				"keystone",
				"ec2",
				"credential",
				"v3",
			},
			Arguments: []resource.Attribute{},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "access",
					Description: `contains an EC2 credential access UUID`,
				},
				resource.Attribute{
					Name:        "secret",
					Description: `contains an EC2 credential secret UUID`,
				},
				resource.Attribute{
					Name:        "user_id",
					Description: `contains a User ID of the EC2 credential owner`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `contains an EC2 credential project scope`,
				},
				resource.Attribute{
					Name:        "trust_id",
					Description: `contains an EC2 credential trust ID scope ## Import EC2 Credentials can be imported using the ` + "`" + `access` + "`" + `, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_identity_ec2_credential_v3.ec2_cred_1 2d0ac4a2f81b4b0f9513ee49e780647d ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_identity_endpoint_v3",
			Category:         "Identity / Keystone",
			ShortDescription: `Manages a V3 Endpoint resource within OpenStack Keystone.`,
			Description:      ``,
			Keywords: []string{
				"identity",
				"keystone",
				"endpoint",
				"v3",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V3 Keystone client. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Optional) The endpoint name.`,
				},
				resource.Attribute{
					Name:        "endpoint_region",
					Description: `(Required) The endpoint region. The ` + "`" + `region` + "`" + ` and ` + "`" + `endpoint_region` + "`" + ` can be different.`,
				},
				resource.Attribute{
					Name:        "url",
					Description: `(Required) The endpoint url.`,
				},
				resource.Attribute{
					Name:        "interface",
					Description: `(Optional) The endpoint interface. Valid values are ` + "`" + `public` + "`" + `, ` + "`" + `internal` + "`" + ` and ` + "`" + `admin` + "`" + `. Default value is ` + "`" + `public` + "`" + ``,
				},
				resource.Attribute{
					Name:        "service_id",
					Description: `(Required) The endpoint service ID. ## Attributes Reference ` + "`" + `id` + "`" + ` is set to the ID of the endpoint. In addition, the following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "endpoint_region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "url",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "interface",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "service_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "service_name",
					Description: `The service name of the endpoint.`,
				},
				resource.Attribute{
					Name:        "service_type",
					Description: `The service type of the endpoint. ## Import Endpoints can be imported using the ` + "`" + `id` + "`" + `, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_identity_endpoint_v3.endpoint_1 5392472b-106a-4845-90c6-7c8445f18770 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "endpoint_region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "url",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "interface",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "service_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "service_name",
					Description: `The service name of the endpoint.`,
				},
				resource.Attribute{
					Name:        "service_type",
					Description: `The service type of the endpoint. ## Import Endpoints can be imported using the ` + "`" + `id` + "`" + `, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_identity_endpoint_v3.endpoint_1 5392472b-106a-4845-90c6-7c8445f18770 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_identity_group_v3",
			Category:         "Identity / Keystone",
			ShortDescription: `Manages a V3 group resource within OpenStack Keystone.`,
			Description:      ``,
			Keywords: []string{
				"identity",
				"keystone",
				"group",
				"v3",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "name",
					Description: `The name of the group.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `(Optional) A description of the group.`,
				},
				resource.Attribute{
					Name:        "domain_id",
					Description: `(Optional) The domain the group belongs to.`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V3 Keystone client. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used. Changing this creates a new group. ## Attributes Reference The following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "domain_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above. ## Import groups can be imported using the ` + "`" + `id` + "`" + `, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_identity_group_v3.group_1 89c60255-9bd6-460c-822a-e2b959ede9d2 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "domain_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above. ## Import groups can be imported using the ` + "`" + `id` + "`" + `, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_identity_group_v3.group_1 89c60255-9bd6-460c-822a-e2b959ede9d2 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_identity_inherit_role_assignment_v3",
			Category:         "Identity / Keystone",
			ShortDescription: `Manages a V3 Inherit Role assignment within OpenStack Keystone.`,
			Description:      ``,
			Keywords: []string{
				"identity",
				"keystone",
				"inherit",
				"role",
				"assignment",
				"v3",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V3 Keystone client. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used. Changing this creates a new inherit role assignment.`,
				},
				resource.Attribute{
					Name:        "domain_id",
					Description: `(Optional; Required if ` + "`" + `project_id` + "`" + ` is empty) The domain to assign the role in.`,
				},
				resource.Attribute{
					Name:        "group_id",
					Description: `(Optional; Required if ` + "`" + `user_id` + "`" + ` is empty) The group to assign the role to.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `(Optional; Required if ` + "`" + `domain_id` + "`" + ` is empty) The project to assign the role in. The project should be able to containt child projects.`,
				},
				resource.Attribute{
					Name:        "user_id",
					Description: `(Optional; Required if ` + "`" + `group_id` + "`" + ` is empty) The user to assign the role to.`,
				},
				resource.Attribute{
					Name:        "role_id",
					Description: `(Required) The role to assign. ## Attributes Reference The following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "domain_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "group_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "user_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "role_id",
					Description: `See Argument Reference above. ## Import Inherit role assignments can be imported using a constructed id. The id should have the form of ` + "`" + `domainID/projectID/groupID/userID/roleID` + "`" + `. When something is not used then leave blank. For example this will import the inherit role assignment for: projectID: 014395cd-89fc-4c9b-96b7-13d1ee79dad2, userID: 4142e64b-1b35-44a0-9b1e-5affc7af1106, roleID: ea257959-eeb1-4c10-8d33-26f0409a755d ( domainID and groupID are left blank) ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_identity_inherit_role_assignment_v3.role_assignment_1 /014395cd-89fc-4c9b-96b7-13d1ee79dad2//4142e64b-1b35-44a0-9b1e-5affc7af1106/ea257959-eeb1-4c10-8d33-26f0409a755d ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "domain_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "group_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "user_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "role_id",
					Description: `See Argument Reference above. ## Import Inherit role assignments can be imported using a constructed id. The id should have the form of ` + "`" + `domainID/projectID/groupID/userID/roleID` + "`" + `. When something is not used then leave blank. For example this will import the inherit role assignment for: projectID: 014395cd-89fc-4c9b-96b7-13d1ee79dad2, userID: 4142e64b-1b35-44a0-9b1e-5affc7af1106, roleID: ea257959-eeb1-4c10-8d33-26f0409a755d ( domainID and groupID are left blank) ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_identity_inherit_role_assignment_v3.role_assignment_1 /014395cd-89fc-4c9b-96b7-13d1ee79dad2//4142e64b-1b35-44a0-9b1e-5affc7af1106/ea257959-eeb1-4c10-8d33-26f0409a755d ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_identity_limit_v3",
			Category:         "Identity / Keystone",
			ShortDescription: `Manages a V3 Limit resource within OpenStack Keystone.`,
			Description:      ``,
			Keywords: []string{
				"identity",
				"keystone",
				"limit",
				"v3",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V3 Keystone client. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used. Changing this creates a new Limit.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `(Optional) The project the limit applies to. Changing this creates a new Limit.`,
				},
				resource.Attribute{
					Name:        "domain_id",
					Description: `(Optional) The domain the limit applies to. Changing this creates a new Limit.`,
				},
				resource.Attribute{
					Name:        "service_id",
					Description: `(Required) The service the limit applies to. Changing this creates a new Limit.`,
				},
				resource.Attribute{
					Name:        "resource_name",
					Description: `(Required) The resource that the limit applies to. Changing this creates a new Limit.`,
				},
				resource.Attribute{
					Name:        "resource_limit",
					Description: `(Required) Integer for the actual limit.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `(Optional) Description of the limit. ## Attributes Reference The following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "id",
					Description: `The id of the limit`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "domain_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "service_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "resource_name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "resource_limit",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `See Argument Reference above. ## Import Limits can be imported using the ` + "`" + `id` + "`" + `, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_identity_limit_v3.limit_1 89c60255-9bd6-460c-822a-e2b959ede9d2 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "id",
					Description: `The id of the limit`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "domain_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "service_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "resource_name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "resource_limit",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `See Argument Reference above. ## Import Limits can be imported using the ` + "`" + `id` + "`" + `, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_identity_limit_v3.limit_1 89c60255-9bd6-460c-822a-e2b959ede9d2 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_identity_project_v3",
			Category:         "Identity / Keystone",
			ShortDescription: `Manages a V3 Project resource within OpenStack Keystone.`,
			Description:      ``,
			Keywords: []string{
				"identity",
				"keystone",
				"project",
				"v3",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "description",
					Description: `(Optional) A description of the project.`,
				},
				resource.Attribute{
					Name:        "domain_id",
					Description: `(Optional) The domain this project belongs to.`,
				},
				resource.Attribute{
					Name:        "enabled",
					Description: `(Optional) Whether the project is enabled or disabled. Valid values are ` + "`" + `true` + "`" + ` and ` + "`" + `false` + "`" + `. Default is ` + "`" + `true` + "`" + `.`,
				},
				resource.Attribute{
					Name:        "is_domain",
					Description: `(Optional) Whether this project is a domain. Valid values are ` + "`" + `true` + "`" + ` and ` + "`" + `false` + "`" + `. Default is ` + "`" + `false` + "`" + `. Changing this creates a new project/domain.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Optional) The name of the project.`,
				},
				resource.Attribute{
					Name:        "parent_id",
					Description: `(Optional) The parent of this project. Changing this creates a new project.`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V3 Keystone client. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used. Changing this creates a new project.`,
				},
				resource.Attribute{
					Name:        "tags",
					Description: `(Optional) Tags for the project. Changing this updates the existing project. ## Attributes Reference The following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `The description of the project.`,
				},
				resource.Attribute{
					Name:        "domain_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "enabled",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "is_domain",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "parent_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "tags",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above. ## Import Projects can be imported using the ` + "`" + `id` + "`" + `, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_identity_project_v3.project_1 89c60255-9bd6-460c-822a-e2b959ede9d2 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "description",
					Description: `The description of the project.`,
				},
				resource.Attribute{
					Name:        "domain_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "enabled",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "is_domain",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "parent_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "tags",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above. ## Import Projects can be imported using the ` + "`" + `id` + "`" + `, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_identity_project_v3.project_1 89c60255-9bd6-460c-822a-e2b959ede9d2 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_identity_registered_limit_v3",
			Category:         "Identity / Keystone",
			ShortDescription: `Manages a V3 Registered Limit resource within OpenStack Keystone.`,
			Description:      ``,
			Keywords: []string{
				"identity",
				"keystone",
				"registered",
				"limit",
				"v3",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V3 Keystone client. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used. Changing this creates a new registered limit.`,
				},
				resource.Attribute{
					Name:        "service_id",
					Description: `(Required) The service the limit applies to. On updates, either service_id, resource_name or region_id must be different than existing value otherwise it will raise 409.`,
				},
				resource.Attribute{
					Name:        "resource_name",
					Description: `(Required) The resource that the limit applies to. On updates, either service_id, resource_name or region_id must be different than existing value otherwise it will raise 409.`,
				},
				resource.Attribute{
					Name:        "default_limit",
					Description: `(Required) Integer for the actual limit.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `(Optional) Description of the limit ## Attributes Reference The following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "id",
					Description: `The id of the limit`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "service_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "resource_name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "default_limit",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `See Argument Reference above. ## Import Registered Limits can be imported using the ` + "`" + `id` + "`" + `, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_identity_registered_limit_v3.limit_1 89c60255-9bd6-460c-822a-e2b959ede9d2 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "id",
					Description: `The id of the limit`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "service_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "resource_name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "default_limit",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `See Argument Reference above. ## Import Registered Limits can be imported using the ` + "`" + `id` + "`" + `, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_identity_registered_limit_v3.limit_1 89c60255-9bd6-460c-822a-e2b959ede9d2 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_identity_role_assignment_v3",
			Category:         "Identity / Keystone",
			ShortDescription: `Manages a V3 Role assignment within OpenStack Keystone.`,
			Description:      ``,
			Keywords: []string{
				"identity",
				"keystone",
				"role",
				"assignment",
				"v3",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V3 Keystone client. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used. Changing this creates a new role assignment.`,
				},
				resource.Attribute{
					Name:        "domain_id",
					Description: `(Optional; Required if ` + "`" + `project_id` + "`" + ` is empty) The domain to assign the role in.`,
				},
				resource.Attribute{
					Name:        "group_id",
					Description: `(Optional; Required if ` + "`" + `user_id` + "`" + ` is empty) The group to assign the role to.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `(Optional; Required if ` + "`" + `domain_id` + "`" + ` is empty) The project to assign the role in.`,
				},
				resource.Attribute{
					Name:        "user_id",
					Description: `(Optional; Required if ` + "`" + `group_id` + "`" + ` is empty) The user to assign the role to.`,
				},
				resource.Attribute{
					Name:        "role_id",
					Description: `(Required) The role to assign. ## Attributes Reference The following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "domain_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "group_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "user_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "role_id",
					Description: `See Argument Reference above. ## Import Role assignments can be imported using a constructed id. The id should have the form of ` + "`" + `domainID/projectID/groupID/userID/roleID` + "`" + `. When something is not used then leave blank. For example this will import the role assignment for: projectID: 014395cd-89fc-4c9b-96b7-13d1ee79dad2, userID: 4142e64b-1b35-44a0-9b1e-5affc7af1106, roleID: ea257959-eeb1-4c10-8d33-26f0409a755d ( domainID and groupID are left blank) ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_identity_role_assignment_v3.role_assignment_1 /014395cd-89fc-4c9b-96b7-13d1ee79dad2//4142e64b-1b35-44a0-9b1e-5affc7af1106/ea257959-eeb1-4c10-8d33-26f0409a755d ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "domain_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "group_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "user_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "role_id",
					Description: `See Argument Reference above. ## Import Role assignments can be imported using a constructed id. The id should have the form of ` + "`" + `domainID/projectID/groupID/userID/roleID` + "`" + `. When something is not used then leave blank. For example this will import the role assignment for: projectID: 014395cd-89fc-4c9b-96b7-13d1ee79dad2, userID: 4142e64b-1b35-44a0-9b1e-5affc7af1106, roleID: ea257959-eeb1-4c10-8d33-26f0409a755d ( domainID and groupID are left blank) ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_identity_role_assignment_v3.role_assignment_1 /014395cd-89fc-4c9b-96b7-13d1ee79dad2//4142e64b-1b35-44a0-9b1e-5affc7af1106/ea257959-eeb1-4c10-8d33-26f0409a755d ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_identity_role_v3",
			Category:         "Identity / Keystone",
			ShortDescription: `Manages a V3 Role resource within OpenStack Keystone.`,
			Description:      ``,
			Keywords: []string{
				"identity",
				"keystone",
				"role",
				"v3",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "name",
					Description: `The name of the role.`,
				},
				resource.Attribute{
					Name:        "domain_id",
					Description: `(Optional) The domain the role belongs to.`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V3 Keystone client. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used. Changing this creates a new Role. ## Attributes Reference The following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "domain_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above. ## Import Roles can be imported using the ` + "`" + `id` + "`" + `, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_identity_role_v3.role_1 89c60255-9bd6-460c-822a-e2b959ede9d2 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "domain_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above. ## Import Roles can be imported using the ` + "`" + `id` + "`" + `, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_identity_role_v3.role_1 89c60255-9bd6-460c-822a-e2b959ede9d2 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_identity_service_v3",
			Category:         "Identity / Keystone",
			ShortDescription: `Manages a V3 Service resource within OpenStack Keystone.`,
			Description:      ``,
			Keywords: []string{
				"identity",
				"keystone",
				"service",
				"v3",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V3 Keystone client. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Required) The service name.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `(Optional) The service description.`,
				},
				resource.Attribute{
					Name:        "type",
					Description: `(Required) The service type.`,
				},
				resource.Attribute{
					Name:        "enabled",
					Description: `(Optional) The service status. Defaults to ` + "`" + `true` + "`" + `. ## Attributes Reference ` + "`" + `id` + "`" + ` is set to the ID of the found service. In addition, the following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "type",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "enabled",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `See Argument Reference above. ## Import Services can be imported using the ` + "`" + `id` + "`" + `, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_identity_service_v3.service_1 6688e967-158a-496f-a224-cae3414e6b61 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "type",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "enabled",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `See Argument Reference above. ## Import Services can be imported using the ` + "`" + `id` + "`" + `, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_identity_service_v3.service_1 6688e967-158a-496f-a224-cae3414e6b61 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_identity_user_membership_v3",
			Category:         "Identity / Keystone",
			ShortDescription: `Manages a user membership to group V3 resource within OpenStack.`,
			Description:      ``,
			Keywords: []string{
				"identity",
				"keystone",
				"user",
				"membership",
				"v3",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V3 Identity client. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used. Changing this creates a new user membership.`,
				},
				resource.Attribute{
					Name:        "user_id",
					Description: `(Required) The UUID of user to use. Changing this creates a new user membership.`,
				},
				resource.Attribute{
					Name:        "group_id",
					Description: `(Required) The UUID of group to which the user will be added. Changing this creates a new user membership. ## Attributes Reference The following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "user_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "group_id",
					Description: `See Argument Reference above. ## Import This resource can be imported by specifying all two arguments, separated by a forward slash: ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_identity_user_membership_v3.user_membership_1 user_id/group_id ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "user_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "group_id",
					Description: `See Argument Reference above. ## Import This resource can be imported by specifying all two arguments, separated by a forward slash: ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_identity_user_membership_v3.user_membership_1 user_id/group_id ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_identity_user_v3",
			Category:         "Identity / Keystone",
			ShortDescription: `Manages a V3 User resource within OpenStack Keystone.`,
			Description:      ``,
			Keywords: []string{
				"identity",
				"keystone",
				"user",
				"v3",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "description",
					Description: `(Optional) A description of the user.`,
				},
				resource.Attribute{
					Name:        "default_project_id",
					Description: `(Optional) The default project this user belongs to.`,
				},
				resource.Attribute{
					Name:        "domain_id",
					Description: `(Optional) The domain this user belongs to.`,
				},
				resource.Attribute{
					Name:        "enabled",
					Description: `(Optional) Whether the user is enabled or disabled. Valid values are ` + "`" + `true` + "`" + ` and ` + "`" + `false` + "`" + `.`,
				},
				resource.Attribute{
					Name:        "extra",
					Description: `(Optional) Free-form key/value pairs of extra information.`,
				},
				resource.Attribute{
					Name:        "ignore_change_password_upon_first_use",
					Description: `(Optional) User will not have to change their password upon first use. Valid values are ` + "`" + `true` + "`" + ` and ` + "`" + `false` + "`" + `.`,
				},
				resource.Attribute{
					Name:        "ignore_password_expiry",
					Description: `(Optional) User's password will not expire. Valid values are ` + "`" + `true` + "`" + ` and ` + "`" + `false` + "`" + `.`,
				},
				resource.Attribute{
					Name:        "ignore_lockout_failure_attempts",
					Description: `(Optional) User will not have a failure lockout placed on their account. Valid values are ` + "`" + `true` + "`" + ` and ` + "`" + `false` + "`" + `.`,
				},
				resource.Attribute{
					Name:        "multi_factor_auth_enabled",
					Description: `(Optional) Whether to enable multi-factor authentication. Valid values are ` + "`" + `true` + "`" + ` and ` + "`" + `false` + "`" + `.`,
				},
				resource.Attribute{
					Name:        "multi_factor_auth_rule",
					Description: `(Optional) A multi-factor authentication rule. The structure is documented below. Please see the [Ocata release notes](https://docs.openstack.org/releasenotes/keystone/ocata.html) for more information on how to use mulit-factor rules.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Optional) The name of the user.`,
				},
				resource.Attribute{
					Name:        "password",
					Description: `(Optional) The password for the user.`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V3 Keystone client. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used. Changing this creates a new User. The ` + "`" + `multi_factor_auth_rule` + "`" + ` block supports:`,
				},
				resource.Attribute{
					Name:        "rule",
					Description: `(Required) A list of authentication plugins that the user must authenticate with. ## Attributes Reference The following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "domain_id",
					Description: `See Argument Reference above. ## Import Users can be imported using the ` + "`" + `id` + "`" + `, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_identity_user_v3.user_1 89c60255-9bd6-460c-822a-e2b959ede9d2 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "domain_id",
					Description: `See Argument Reference above. ## Import Users can be imported using the ` + "`" + `id` + "`" + `, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_identity_user_v3.user_1 89c60255-9bd6-460c-822a-e2b959ede9d2 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_images_image_access_accept_v2",
			Category:         "Images / Glance",
			ShortDescription: `Manages a V2 Image membership proposal resource within OpenStack Glance.`,
			Description:      ``,
			Icon:             "image-gray.svg",
			Keywords: []string{
				"images",
				"glance",
				"image",
				"access",
				"accept",
				"v2",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V2 Glance client. A Glance client is needed to manage Image memberships. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used. Changing this creates a new membership.`,
				},
				resource.Attribute{
					Name:        "image_id",
					Description: `(Required) The proposed image ID.`,
				},
				resource.Attribute{
					Name:        "member_id",
					Description: `(Optional) The member ID, e.g. the target project ID. Optional for admin accounts. Defaults to the current scope project ID.`,
				},
				resource.Attribute{
					Name:        "status",
					Description: `(Required) The membership proposal status. Can either be ` + "`" + `accepted` + "`" + `, ` + "`" + `rejected` + "`" + ` or ` + "`" + `pending` + "`" + `. ## Attributes Reference The following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "created_at",
					Description: `The date the image membership was created.`,
				},
				resource.Attribute{
					Name:        "updated_at",
					Description: `The date the image membership was last updated.`,
				},
				resource.Attribute{
					Name:        "schema",
					Description: `The membership schema. ## Import Image access acceptance status can be imported using the ` + "`" + `image_id` + "`" + `, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_images_image_access_accept_v2 89c60255-9bd6-460c-822a-e2b959ede9d2 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "created_at",
					Description: `The date the image membership was created.`,
				},
				resource.Attribute{
					Name:        "updated_at",
					Description: `The date the image membership was last updated.`,
				},
				resource.Attribute{
					Name:        "schema",
					Description: `The membership schema. ## Import Image access acceptance status can be imported using the ` + "`" + `image_id` + "`" + `, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_images_image_access_accept_v2 89c60255-9bd6-460c-822a-e2b959ede9d2 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_images_image_access_v2",
			Category:         "Images / Glance",
			ShortDescription: `Manages a V2 Image member resource within OpenStack Glance.`,
			Description:      ``,
			Icon:             "image-gray.svg",
			Keywords: []string{
				"images",
				"glance",
				"image",
				"access",
				"v2",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V2 Glance client. A Glance client is needed to manage Image members. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used. Changing this creates a new resource.`,
				},
				resource.Attribute{
					Name:        "image_id",
					Description: `(Required) The image ID.`,
				},
				resource.Attribute{
					Name:        "member_id",
					Description: `(Required) The member ID, e.g. the target project ID.`,
				},
				resource.Attribute{
					Name:        "status",
					Description: `(Optional) The member proposal status. Optional if admin wants to force the member proposal acceptance. Can either be ` + "`" + `accepted` + "`" + `, ` + "`" + `rejected` + "`" + ` or ` + "`" + `pending` + "`" + `. Defaults to ` + "`" + `pending` + "`" + `. Foridden for non-admin users. ## Attributes Reference The following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "created_at",
					Description: `The date the image access was created.`,
				},
				resource.Attribute{
					Name:        "updated_at",
					Description: `The date the image access was last updated.`,
				},
				resource.Attribute{
					Name:        "schema",
					Description: `The member schema. ## Import Image access can be imported using the ` + "`" + `image_id` + "`" + ` and the ` + "`" + `member_id` + "`" + `, separated by a slash, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_images_image_access_v2 89c60255-9bd6-460c-822a-e2b959ede9d2/bed6b6cbb86a4e2d8dc2735c2f1000e4 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "created_at",
					Description: `The date the image access was created.`,
				},
				resource.Attribute{
					Name:        "updated_at",
					Description: `The date the image access was last updated.`,
				},
				resource.Attribute{
					Name:        "schema",
					Description: `The member schema. ## Import Image access can be imported using the ` + "`" + `image_id` + "`" + ` and the ` + "`" + `member_id` + "`" + `, separated by a slash, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_images_image_access_v2 89c60255-9bd6-460c-822a-e2b959ede9d2/bed6b6cbb86a4e2d8dc2735c2f1000e4 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_images_image_v2",
			Category:         "Images / Glance",
			ShortDescription: `Manages a V2 Image resource within OpenStack Glance.`,
			Description:      ``,
			Icon:             "image-gray.svg",
			Keywords: []string{
				"images",
				"glance",
				"image",
				"v2",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "container_format",
					Description: `(Required) The container format. Must be one of "bare", "ovf", "aki", "ari", "ami", "ova", "docker", "compressed".`,
				},
				resource.Attribute{
					Name:        "disk_format",
					Description: `(Required) The disk format. Must be one of "raw", "vhd", "vhdx", "vmdk", "vdi", "iso", "ploop", "qcow2", "aki", "ari", "ami"`,
				},
				resource.Attribute{
					Name:        "local_file_path",
					Description: `(Optional) This is the filepath of the raw image file that will be uploaded to Glance. Conflicts with ` + "`" + `image_source_url` + "`" + ` and ` + "`" + `web_download` + "`" + `.`,
				},
				resource.Attribute{
					Name:        "image_cache_path",
					Description: `(Optional) This is the directory where the images will be downloaded. Images will be stored with a filename corresponding to the url's md5 hash. Defaults to "$HOME/.terraform/image_cache"`,
				},
				resource.Attribute{
					Name:        "image_source_url",
					Description: `(Optional) This is the url of the raw image. If ` + "`" + `web_download` + "`" + ` is not used, then the image will be downloaded in the ` + "`" + `image_cache_path` + "`" + ` before being uploaded to Glance. Conflicts with ` + "`" + `local_file_path` + "`" + `.`,
				},
				resource.Attribute{
					Name:        "image_source_username",
					Description: `(Optional) The username of basic auth to download ` + "`" + `image_source_url` + "`" + `.`,
				},
				resource.Attribute{
					Name:        "image_source_password",
					Description: `(Optional) The password of basic auth to download ` + "`" + `image_source_url` + "`" + `.`,
				},
				resource.Attribute{
					Name:        "min_disk_gb",
					Description: `(Optional) Amount of disk space (in GB) required to boot image. Defaults to 0.`,
				},
				resource.Attribute{
					Name:        "min_ram_mb",
					Description: `(Optional) Amount of ram (in MB) required to boot image. Defauts to 0.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Required) The name of the image.`,
				},
				resource.Attribute{
					Name:        "image_id",
					Description: `(Optional) Unique ID (valid UUID) of image to create. Changing this creates a new image.`,
				},
				resource.Attribute{
					Name:        "properties",
					Description: `(Optional) A map of key/value pairs to set freeform information about an image. See the "Notes" section for further information about properties.`,
				},
				resource.Attribute{
					Name:        "protected",
					Description: `(Optional) If true, image will not be deletable. Defaults to false.`,
				},
				resource.Attribute{
					Name:        "hidden",
					Description: `(Optional) If true, image will be hidden from public list. Defaults to false.`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V2 Glance client. A Glance client is needed to create an Image that can be used with a compute instance. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used. Changing this creates a new Image.`,
				},
				resource.Attribute{
					Name:        "tags",
					Description: `(Optional) The tags of the image. It must be a list of strings. At this time, it is not possible to delete all tags of an image.`,
				},
				resource.Attribute{
					Name:        "verify_checksum",
					Description: `(Optional) If false, the checksum will not be verified once the image is finished uploading. Conflicts with ` + "`" + `web_download` + "`" + `. Defaults to true when not using ` + "`" + `web_download` + "`" + `.`,
				},
				resource.Attribute{
					Name:        "visibility",
					Description: `(Optional) The visibility of the image. Must be one of "public", "private", "community", or "shared". The ability to set the visibility depends upon the configuration of the OpenStack cloud.`,
				},
				resource.Attribute{
					Name:        "web_download",
					Description: `(Optional) If true, the "web-download" import method will be used to let Openstack download the image directly from the remote source. Conflicts with ` + "`" + `local_file_path` + "`" + `. Defaults to false.`,
				},
				resource.Attribute{
					Name:        "decompress",
					Description: `(Optional) If true, this provider will decompress downloaded image before uploading it to OpenStack. Decompression algorithm is chosen by checking "Content-Type" or ` + "`" + `Content-Disposition` + "`" + ` header to detect the filename extension. Supported algorithms are: gzip, bzip2, xz and zst. Defaults to false. Changing this creates a new Image. ## Attributes Reference The following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "checksum",
					Description: `The checksum of the data associated with the image.`,
				},
				resource.Attribute{
					Name:        "container_format",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "created_at",
					Description: `The date the image was created.`,
				},
				resource.Attribute{
					Name:        "disk_format",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "file",
					Description: `the trailing path after the glance endpoint that represent the location of the image or the path to retrieve it.`,
				},
				resource.Attribute{
					Name:        "id",
					Description: `A unique ID assigned by Glance.`,
				},
				resource.Attribute{
					Name:        "metadata",
					Description: `The metadata associated with the image. Image metadata allow for meaningfully define the image properties and tags. See https://docs.openstack.org/glance/latest/user/metadefs-concepts.html.`,
				},
				resource.Attribute{
					Name:        "min_disk_gb",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "min_ram_mb",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "owner",
					Description: `The id of the openstack user who owns the image.`,
				},
				resource.Attribute{
					Name:        "properties",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "protected",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "hidden",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "schema",
					Description: `The path to the JSON-schema that represent the image or image`,
				},
				resource.Attribute{
					Name:        "size_bytes",
					Description: `The size in bytes of the data associated with the image.`,
				},
				resource.Attribute{
					Name:        "status",
					Description: `The status of the image. It can be "queued", "active" or "saving".`,
				},
				resource.Attribute{
					Name:        "tags",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "updated_at",
					Description: `The date the image was last updated.`,
				},
				resource.Attribute{
					Name:        "visibility",
					Description: `See Argument Reference above. ## Notes ### Properties This resource supports the ability to add properties to a resource during creation as well as add, update, and delete properties during an update of this resource. Newer versions of OpenStack are adding some read-only properties to each image. These properties start with the prefix ` + "`" + `os_` + "`" + `. If these properties are detected, this resource will automatically reconcile these with the user-provided properties. In addition, the ` + "`" + `direct_url` + "`" + ` and ` + "`" + `stores` + "`" + ` properties are also automatically reconciled if the Image Service set it. ## Import Images can be imported using the ` + "`" + `id` + "`" + `, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_images_image_v2.rancheros 89c60255-9bd6-460c-822a-e2b959ede9d2 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "checksum",
					Description: `The checksum of the data associated with the image.`,
				},
				resource.Attribute{
					Name:        "container_format",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "created_at",
					Description: `The date the image was created.`,
				},
				resource.Attribute{
					Name:        "disk_format",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "file",
					Description: `the trailing path after the glance endpoint that represent the location of the image or the path to retrieve it.`,
				},
				resource.Attribute{
					Name:        "id",
					Description: `A unique ID assigned by Glance.`,
				},
				resource.Attribute{
					Name:        "metadata",
					Description: `The metadata associated with the image. Image metadata allow for meaningfully define the image properties and tags. See https://docs.openstack.org/glance/latest/user/metadefs-concepts.html.`,
				},
				resource.Attribute{
					Name:        "min_disk_gb",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "min_ram_mb",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "owner",
					Description: `The id of the openstack user who owns the image.`,
				},
				resource.Attribute{
					Name:        "properties",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "protected",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "hidden",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "schema",
					Description: `The path to the JSON-schema that represent the image or image`,
				},
				resource.Attribute{
					Name:        "size_bytes",
					Description: `The size in bytes of the data associated with the image.`,
				},
				resource.Attribute{
					Name:        "status",
					Description: `The status of the image. It can be "queued", "active" or "saving".`,
				},
				resource.Attribute{
					Name:        "tags",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "updated_at",
					Description: `The date the image was last updated.`,
				},
				resource.Attribute{
					Name:        "visibility",
					Description: `See Argument Reference above. ## Notes ### Properties This resource supports the ability to add properties to a resource during creation as well as add, update, and delete properties during an update of this resource. Newer versions of OpenStack are adding some read-only properties to each image. These properties start with the prefix ` + "`" + `os_` + "`" + `. If these properties are detected, this resource will automatically reconcile these with the user-provided properties. In addition, the ` + "`" + `direct_url` + "`" + ` and ` + "`" + `stores` + "`" + ` properties are also automatically reconciled if the Image Service set it. ## Import Images can be imported using the ` + "`" + `id` + "`" + `, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_images_image_v2.rancheros 89c60255-9bd6-460c-822a-e2b959ede9d2 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_keymanager_container_v1",
			Category:         "Key Manager / Barbican",
			ShortDescription: `Manages a V1 Barbican container resource within OpenStack.`,
			Description:      ``,
			Keywords: []string{
				"key",
				"manager",
				"barbican",
				"keymanager",
				"container",
				"v1",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V1 KeyManager client. A KeyManager client is needed to create a container. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used. Changing this creates a new V1 container.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Optional) Human-readable name for the Container. Does not have to be unique.`,
				},
				resource.Attribute{
					Name:        "type",
					Description: `(Required) Used to indicate the type of container. Must be one of ` + "`" + `generic` + "`" + `, ` + "`" + `rsa` + "`" + ` or ` + "`" + `certificate` + "`" + `.`,
				},
				resource.Attribute{
					Name:        "secret_refs",
					Description: `(Optional) A set of dictionaries containing references to secrets. The structure is described below.`,
				},
				resource.Attribute{
					Name:        "acl",
					Description: `(Optional) Allows to control an access to a container. Currently only the ` + "`" + `read` + "`" + ` operation is supported. If not specified, the container is accessible project wide. The ` + "`" + `read` + "`" + ` structure is described below. The ` + "`" + `secret_refs` + "`" + ` block supports:`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Optional) The name of the secret reference. The reference names must correspond the container type, more details are available [here](https://docs.openstack.org/barbican/stein/api/reference/containers.html).`,
				},
				resource.Attribute{
					Name:        "secret_ref",
					Description: `(Required) The secret reference / where to find the secret, URL. The ` + "`" + `acl` + "`" + ` ` + "`" + `read` + "`" + ` block supports:`,
				},
				resource.Attribute{
					Name:        "project_access",
					Description: `(Optional) Whether the container is accessible project wide. Defaults to ` + "`" + `true` + "`" + `.`,
				},
				resource.Attribute{
					Name:        "users",
					Description: `(Optional) The list of user IDs, which are allowed to access the container, when ` + "`" + `project_access` + "`" + ` is set to ` + "`" + `false` + "`" + `.`,
				},
				resource.Attribute{
					Name:        "created_at",
					Description: `(Computed) The date the container ACL was created.`,
				},
				resource.Attribute{
					Name:        "updated_at",
					Description: `(Computed) The date the container ACL was last updated. ## Attributes Reference The following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "container_ref",
					Description: `The container reference / where to find the container.`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "type",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "secret_refs",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "acl",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "creator_id",
					Description: `The creator of the container.`,
				},
				resource.Attribute{
					Name:        "status",
					Description: `The status of the container.`,
				},
				resource.Attribute{
					Name:        "created_at",
					Description: `The date the container was created.`,
				},
				resource.Attribute{
					Name:        "updated_at",
					Description: `The date the container was last updated.`,
				},
				resource.Attribute{
					Name:        "consumers",
					Description: `The list of the container consumers. The structure is described below. The ` + "`" + `consumers` + "`" + ` block supports:`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `The name of the consumer.`,
				},
				resource.Attribute{
					Name:        "url",
					Description: `The consumer URL. ## Import Containers can be imported using the container id (the last part of the container reference), e.g.: ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_keymanager_container_v1.container_1 0c6cd26a-c012-4d7b-8034-057c0f1c2953 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "container_ref",
					Description: `The container reference / where to find the container.`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "type",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "secret_refs",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "acl",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "creator_id",
					Description: `The creator of the container.`,
				},
				resource.Attribute{
					Name:        "status",
					Description: `The status of the container.`,
				},
				resource.Attribute{
					Name:        "created_at",
					Description: `The date the container was created.`,
				},
				resource.Attribute{
					Name:        "updated_at",
					Description: `The date the container was last updated.`,
				},
				resource.Attribute{
					Name:        "consumers",
					Description: `The list of the container consumers. The structure is described below. The ` + "`" + `consumers` + "`" + ` block supports:`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `The name of the consumer.`,
				},
				resource.Attribute{
					Name:        "url",
					Description: `The consumer URL. ## Import Containers can be imported using the container id (the last part of the container reference), e.g.: ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_keymanager_container_v1.container_1 0c6cd26a-c012-4d7b-8034-057c0f1c2953 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_keymanager_order_v1",
			Category:         "Key Manager / Barbican",
			ShortDescription: `Manages a V1 Barbican order resource within OpenStack.`,
			Description:      ``,
			Keywords: []string{
				"key",
				"manager",
				"barbican",
				"keymanager",
				"order",
				"v1",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V1 KeyManager client. A KeyManager client is needed to create a order. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used. Changing this creates a new V1 order.`,
				},
				resource.Attribute{
					Name:        "type",
					Description: `(Required) The type of key to be generated. Must be one of ` + "`" + `asymmetric` + "`" + `, ` + "`" + `key` + "`" + `.`,
				},
				resource.Attribute{
					Name:        "meta",
					Description: `(Required) Dictionary containing the order metadata used to generate the order. The structure is described below. The ` + "`" + `meta` + "`" + ` block supports:`,
				},
				resource.Attribute{
					Name:        "algorithm",
					Description: `(Required) Algorithm to use for key generation.`,
				},
				resource.Attribute{
					Name:        "bit_length",
					Description: `(Required) - Bit lenght of key to be generated.`,
				},
				resource.Attribute{
					Name:        "expiration",
					Description: `(Optional) This is a UTC timestamp in ISO 8601 format YYYY-MM-DDTHH:MM:SSZ. If set, the secret will not be available after this time.`,
				},
				resource.Attribute{
					Name:        "mode",
					Description: `(Optional) The mode to use for key generation.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Optional) The name of the secret set by the user.`,
				},
				resource.Attribute{
					Name:        "payload_content_type",
					Description: `(Optional) The media type for the content of the secrets payload. Must be one of ` + "`" + `text/plain` + "`" + `, ` + "`" + `text/plain;charset=utf-8` + "`" + `, ` + "`" + `text/plain; charset=utf-8` + "`" + `, ` + "`" + `application/octet-stream` + "`" + `, ` + "`" + `application/pkcs8` + "`" + `. ## Attributes Reference The following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "container_ref",
					Description: `The container reference / where to find the container.`,
				},
				resource.Attribute{
					Name:        "created",
					Description: `The date the order was created.`,
				},
				resource.Attribute{
					Name:        "creator_id",
					Description: `The creator of the order.`,
				},
				resource.Attribute{
					Name:        "meta",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "order_ref",
					Description: `The order reference / where to find the order.`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "secret_ref",
					Description: `The secret reference / where to find the secret.`,
				},
				resource.Attribute{
					Name:        "status",
					Description: `The status of the order.`,
				},
				resource.Attribute{
					Name:        "sub_status",
					Description: `The sub status of the order.`,
				},
				resource.Attribute{
					Name:        "sub_status_message",
					Description: `The sub status message of the order.`,
				},
				resource.Attribute{
					Name:        "type",
					Description: `The type of the order.`,
				},
				resource.Attribute{
					Name:        "updated",
					Description: `The date the order was last updated. ## Import Orders can be imported using the order id (the last part of the order reference), e.g.: ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_keymanager_order_v1.order_1 0c6cd26a-c012-4d7b-8034-057c0f1c2953 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "container_ref",
					Description: `The container reference / where to find the container.`,
				},
				resource.Attribute{
					Name:        "created",
					Description: `The date the order was created.`,
				},
				resource.Attribute{
					Name:        "creator_id",
					Description: `The creator of the order.`,
				},
				resource.Attribute{
					Name:        "meta",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "order_ref",
					Description: `The order reference / where to find the order.`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "secret_ref",
					Description: `The secret reference / where to find the secret.`,
				},
				resource.Attribute{
					Name:        "status",
					Description: `The status of the order.`,
				},
				resource.Attribute{
					Name:        "sub_status",
					Description: `The sub status of the order.`,
				},
				resource.Attribute{
					Name:        "sub_status_message",
					Description: `The sub status message of the order.`,
				},
				resource.Attribute{
					Name:        "type",
					Description: `The type of the order.`,
				},
				resource.Attribute{
					Name:        "updated",
					Description: `The date the order was last updated. ## Import Orders can be imported using the order id (the last part of the order reference), e.g.: ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_keymanager_order_v1.order_1 0c6cd26a-c012-4d7b-8034-057c0f1c2953 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_keymanager_secret_v1",
			Category:         "Key Manager / Barbican",
			ShortDescription: `Manages a V1 Barbican secret resource within OpenStack.`,
			Description:      ``,
			Keywords: []string{
				"key",
				"manager",
				"barbican",
				"keymanager",
				"secret",
				"v1",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V1 KeyManager client. A KeyManager client is needed to create a secret. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used. Changing this creates a new V1 secret.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Optional) Human-readable name for the Secret. Does not have to be unique.`,
				},
				resource.Attribute{
					Name:        "bit_length",
					Description: `(Optional) Metadata provided by a user or system for informational purposes.`,
				},
				resource.Attribute{
					Name:        "algorithm",
					Description: `(Optional) Metadata provided by a user or system for informational purposes.`,
				},
				resource.Attribute{
					Name:        "mode",
					Description: `(Optional) Metadata provided by a user or system for informational purposes.`,
				},
				resource.Attribute{
					Name:        "secret_type",
					Description: `(Optional) Used to indicate the type of secret being stored. For more information see [Secret types](https://docs.openstack.org/barbican/latest/api/reference/secret_types.html).`,
				},
				resource.Attribute{
					Name:        "payload",
					Description: `(Optional) The secret's data to be stored.`,
				},
				resource.Attribute{
					Name:        "payload_content_type",
					Description: `(Optional) (required if`,
				},
				resource.Attribute{
					Name:        "payload_content_encoding",
					Description: `(Optional) (required if`,
				},
				resource.Attribute{
					Name:        "expiration",
					Description: `(Optional) The expiration time of the secret in the RFC3339 timestamp format (e.g. ` + "`" + `2019-03-09T12:58:49Z` + "`" + `). If omitted, a secret will never expire. Changing this creates a new secret.`,
				},
				resource.Attribute{
					Name:        "metadata",
					Description: `(Optional) Additional Metadata for the secret.`,
				},
				resource.Attribute{
					Name:        "acl",
					Description: `(Optional) Allows to control an access to a secret. Currently only the ` + "`" + `read` + "`" + ` operation is supported. If not specified, the secret is accessible project wide. The ` + "`" + `acl` + "`" + ` ` + "`" + `read` + "`" + ` block supports:`,
				},
				resource.Attribute{
					Name:        "project_access",
					Description: `(Optional) Whether the secret is accessible project wide. Defaults to ` + "`" + `true` + "`" + `.`,
				},
				resource.Attribute{
					Name:        "users",
					Description: `(Optional) The list of user IDs, which are allowed to access the secret, when ` + "`" + `project_access` + "`" + ` is set to ` + "`" + `false` + "`" + `.`,
				},
				resource.Attribute{
					Name:        "created_at",
					Description: `(Computed) The date the secret ACL was created.`,
				},
				resource.Attribute{
					Name:        "updated_at",
					Description: `(Computed) The date the secret ACL was last updated. ## Attributes Reference The following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "secret_ref",
					Description: `The secret reference / where to find the secret.`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "bit_length",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "algorithm",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "mode",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "secret_type",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "payload",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "payload_content_type",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "acl",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "payload_content_encoding",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "expiration",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "content_types",
					Description: `The map of the content types, assigned on the secret.`,
				},
				resource.Attribute{
					Name:        "creator_id",
					Description: `The creator of the secret.`,
				},
				resource.Attribute{
					Name:        "status",
					Description: `The status of the secret.`,
				},
				resource.Attribute{
					Name:        "created_at",
					Description: `The date the secret was created.`,
				},
				resource.Attribute{
					Name:        "updated_at",
					Description: `The date the secret was last updated.`,
				},
				resource.Attribute{
					Name:        "all_metadata",
					Description: `The map of metadata, assigned on the secret, which has been explicitly and implicitly added. ## Import Secrets can be imported using the secret id (the last part of the secret reference), e.g.: ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_keymanager_secret_v1.secret_1 8a7a79c2-cf17-4e65-b2ae-ddc8bfcf6c74 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "secret_ref",
					Description: `The secret reference / where to find the secret.`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "bit_length",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "algorithm",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "mode",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "secret_type",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "payload",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "payload_content_type",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "acl",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "payload_content_encoding",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "expiration",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "content_types",
					Description: `The map of the content types, assigned on the secret.`,
				},
				resource.Attribute{
					Name:        "creator_id",
					Description: `The creator of the secret.`,
				},
				resource.Attribute{
					Name:        "status",
					Description: `The status of the secret.`,
				},
				resource.Attribute{
					Name:        "created_at",
					Description: `The date the secret was created.`,
				},
				resource.Attribute{
					Name:        "updated_at",
					Description: `The date the secret was last updated.`,
				},
				resource.Attribute{
					Name:        "all_metadata",
					Description: `The map of metadata, assigned on the secret, which has been explicitly and implicitly added. ## Import Secrets can be imported using the secret id (the last part of the secret reference), e.g.: ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_keymanager_secret_v1.secret_1 8a7a79c2-cf17-4e65-b2ae-ddc8bfcf6c74 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_lb_flavor_v2",
			Category:         "Load Balancing as a Service / Octavia",
			ShortDescription: `Manages a V2 flavor resource within OpenStack.`,
			Description:      ``,
			Keywords: []string{
				"load",
				"balancing",
				"as",
				"a",
				"service",
				"octavia",
				"lb",
				"flavor",
				"v2",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V2 Networking client. A Networking client is needed to create an LB member. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used. Changing this creates a new LB flavor.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Required) Name of the flavor. Changing this updates the existing flavor.`,
				},
				resource.Attribute{
					Name:        "flavor_profile_id",
					Description: `(Required) The flavor_profile_id that the flavor will use. Changing this creates a new flavor.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `(Optional) The description of the flavor. Changing this updates the existing flavor.`,
				},
				resource.Attribute{
					Name:        "enabled",
					Description: `(Optional) Whether the flavor is enabled or not. Defaults to ` + "`" + `true` + "`" + `. Changing this updates the existing flavor. ## Attributes Reference The following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "id",
					Description: `The id of the flavor.`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "flavor_profile_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "enabled",
					Description: `See Argument Reference above. ## Import flavors can be imported using their ` + "`" + `id` + "`" + `. Example: ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_lb_flavor_v2.flavor_1 2a0f2240-c5e6-41de-896d-e80d97428d6b ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "id",
					Description: `The id of the flavor.`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "flavor_profile_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "enabled",
					Description: `See Argument Reference above. ## Import flavors can be imported using their ` + "`" + `id` + "`" + `. Example: ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_lb_flavor_v2.flavor_1 2a0f2240-c5e6-41de-896d-e80d97428d6b ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_lb_flavorprofile_v2",
			Category:         "Load Balancing as a Service / Octavia",
			ShortDescription: `Manages a V2 flavorprofile resource within OpenStack.`,
			Description:      ``,
			Keywords: []string{
				"load",
				"balancing",
				"as",
				"a",
				"service",
				"octavia",
				"lb",
				"flavorprofile",
				"v2",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V2 Networking client. A Networking client is needed to create an LB member. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used. Changing this creates a new LB flavorprofile.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Required) Name of the flavorprofile. Changing this updates the existing flavorprofile.`,
				},
				resource.Attribute{
					Name:        "provider_name",
					Description: `(Required) The provider_name that the flavor_profile will use. Changing this updates the existing flavorprofile.`,
				},
				resource.Attribute{
					Name:        "flavor_data",
					Description: `(Required) String that passes the flavor_data for the flavorprofile. The data that are allowed depend on the ` + "`" + `provider_name` + "`" + ` that is passed. [jsonencode](https://developer.hashicorp.com/terraform/language/functions/jsonencode) can be used for readability as shown in the example [above](#using-jsonencode). Changing this updates the existing flavorprofile. ## Attributes Reference The following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "provider_name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "flavor_data",
					Description: `See Argument Reference above. ## Import flavorprofiles can be imported using their ` + "`" + `id` + "`" + `. Example: ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_lb_flavorprofile_v2.flavorprofile_1 2a0f2240-c5e6-41de-896d-e80d97428d6b ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "provider_name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "flavor_data",
					Description: `See Argument Reference above. ## Import flavorprofiles can be imported using their ` + "`" + `id` + "`" + `. Example: ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_lb_flavorprofile_v2.flavorprofile_1 2a0f2240-c5e6-41de-896d-e80d97428d6b ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_lb_l7policy_v2",
			Category:         "Load Balancing as a Service / Octavia",
			ShortDescription: `Manages a V2 L7 Policy resource within OpenStack.`,
			Description:      ``,
			Keywords: []string{
				"load",
				"balancing",
				"as",
				"a",
				"service",
				"octavia",
				"lb",
				"l7policy",
				"v2",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V2 Networking client. A Networking client is needed to create an L7 policy. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used. Changing this creates a new L7 Policy.`,
				},
				resource.Attribute{
					Name:        "tenant_id",
					Description: `(Optional) Required for admins. The UUID of the tenant who owns the L7 Policy. Only administrative users can specify a tenant UUID other than their own. Changing this creates a new L7 Policy.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Optional) Human-readable name for the L7 Policy. Does not have to be unique.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `(Optional) Human-readable description for the L7 Policy.`,
				},
				resource.Attribute{
					Name:        "action",
					Description: `(Required) The L7 Policy action - can either be REDIRECT\_TO\_POOL, REDIRECT\_TO\_URL or REJECT.`,
				},
				resource.Attribute{
					Name:        "listener_id",
					Description: `(Required) The Listener on which the L7 Policy will be associated with. Changing this creates a new L7 Policy.`,
				},
				resource.Attribute{
					Name:        "position",
					Description: `(Optional) The position of this policy on the listener. Positions start at 1.`,
				},
				resource.Attribute{
					Name:        "redirect_pool_id",
					Description: `(Optional) Requests matching this policy will be redirected to the pool with this ID. Only valid if action is REDIRECT\_TO\_POOL.`,
				},
				resource.Attribute{
					Name:        "redirect_url",
					Description: `(Optional) Requests matching this policy will be redirected to this URL. Only valid if action is REDIRECT\_TO\_URL.`,
				},
				resource.Attribute{
					Name:        "redirect_prefix",
					Description: `(Optional) Requests matching this policy will be redirected to this Prefix URL. Only valid if action is REDIRECT\_PREFIX.`,
				},
				resource.Attribute{
					Name:        "redirect_http_code",
					Description: `(Optional) Integer. Requests matching this policy will be redirected to the specified URL or Prefix URL with the HTTP response code. Valid if action is REDIRECT\_TO\_URL or REDIRECT\_PREFIX. Valid options are: 301, 302, 303, 307, or 308. Default is 302. New in octavia version 2.9`,
				},
				resource.Attribute{
					Name:        "admin_state_up",
					Description: `(Optional) The administrative state of the L7 Policy. A valid value is true (UP) or false (DOWN). ## Attributes Reference The following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "id",
					Description: `The unique ID for the L7 Policy.`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "tenant_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "action",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "listener_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "position",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "redirect_pool_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "redirect_url",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "redirect_prefix",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "redirect_http_code",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "admin_state_up",
					Description: `See Argument Reference above. ## Import Load Balancer L7 Policy can be imported using the L7 Policy ID, e.g.: ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_lb_l7policy_v2.l7policy_1 8a7a79c2-cf17-4e65-b2ae-ddc8bfcf6c74 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "id",
					Description: `The unique ID for the L7 Policy.`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "tenant_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "action",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "listener_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "position",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "redirect_pool_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "redirect_url",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "redirect_prefix",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "redirect_http_code",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "admin_state_up",
					Description: `See Argument Reference above. ## Import Load Balancer L7 Policy can be imported using the L7 Policy ID, e.g.: ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_lb_l7policy_v2.l7policy_1 8a7a79c2-cf17-4e65-b2ae-ddc8bfcf6c74 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_lb_l7rule_v2",
			Category:         "Load Balancing as a Service / Octavia",
			ShortDescription: `Manages a V2 l7rule resource within OpenStack.`,
			Description:      ``,
			Keywords: []string{
				"load",
				"balancing",
				"as",
				"a",
				"service",
				"octavia",
				"lb",
				"l7rule",
				"v2",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V2 Networking client. A Networking client is needed to create an L7 rule. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used. Changing this creates a new L7 Rule.`,
				},
				resource.Attribute{
					Name:        "tenant_id",
					Description: `(Optional) Required for admins. The UUID of the tenant who owns the L7 Rule. Only administrative users can specify a tenant UUID other than their own. Changing this creates a new L7 Rule.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `(Optional) Human-readable description for the L7 Rule.`,
				},
				resource.Attribute{
					Name:        "type",
					Description: `(Required) The L7 Rule type - can either be COOKIE, FILE\_TYPE, HEADER, HOST\_NAME, PATH, SSL\_CONN\_HAS\_CERT, SSL\_VERIFY\_RESULT or SSL\_DN\_FIELD.`,
				},
				resource.Attribute{
					Name:        "compare_type",
					Description: `(Required) The comparison type for the L7 rule - can either be CONTAINS, STARTS\_WITH, ENDS_WITH, EQUAL_TO or REGEX`,
				},
				resource.Attribute{
					Name:        "l7policy_id",
					Description: `(Required) The ID of the L7 Policy to query. Changing this creates a new L7 Rule.`,
				},
				resource.Attribute{
					Name:        "value",
					Description: `(Required) The value to use for the comparison. For example, the file type to compare.`,
				},
				resource.Attribute{
					Name:        "key",
					Description: `(Optional) The key to use for the comparison. For example, the name of the cookie to evaluate. Valid when ` + "`" + `type` + "`" + ` is set to COOKIE or HEADER.`,
				},
				resource.Attribute{
					Name:        "invert",
					Description: `(Optional) When true the logic of the rule is inverted. For example, with invert true, equal to would become not equal to. Default is false.`,
				},
				resource.Attribute{
					Name:        "admin_state_up",
					Description: `(Optional) The administrative state of the L7 Rule. A valid value is true (UP) or false (DOWN). ## Attributes Reference The following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "id",
					Description: `The unique ID for the L7 Rule.`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "tenant_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "type",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "compare_type",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "l7policy_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "value",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "key",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "invert",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "admin_state_up",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "listener_id",
					Description: `The ID of the Listener owning this resource. ## Import Load Balancer L7 Rule can be imported using the L7 Policy ID and L7 Rule ID separated by a slash, e.g.: ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_lb_l7rule_v2.l7rule_1 e0bd694a-abbe-450e-b329-0931fd1cc5eb/4086b0c9-b18c-4d1c-b6b8-4c56c3ad2a9e ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "id",
					Description: `The unique ID for the L7 Rule.`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "tenant_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "type",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "compare_type",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "l7policy_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "value",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "key",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "invert",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "admin_state_up",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "listener_id",
					Description: `The ID of the Listener owning this resource. ## Import Load Balancer L7 Rule can be imported using the L7 Policy ID and L7 Rule ID separated by a slash, e.g.: ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_lb_l7rule_v2.l7rule_1 e0bd694a-abbe-450e-b329-0931fd1cc5eb/4086b0c9-b18c-4d1c-b6b8-4c56c3ad2a9e ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_lb_listener_v2",
			Category:         "Load Balancing as a Service / Octavia",
			ShortDescription: `Manages a V2 listener resource within OpenStack.`,
			Description:      ``,
			Keywords: []string{
				"load",
				"balancing",
				"as",
				"a",
				"service",
				"octavia",
				"lb",
				"listener",
				"v2",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V2 Networking client. A Networking client is needed to create a listener. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used. Changing this creates a new Listener.`,
				},
				resource.Attribute{
					Name:        "protocol",
					Description: `(Required) The protocol can be either ` + "`" + `TCP` + "`" + `, ` + "`" + `HTTP` + "`" + `, ` + "`" + `HTTPS` + "`" + `, ` + "`" + `TERMINATED_HTTPS` + "`" + `, ` + "`" + `UDP` + "`" + `, ` + "`" + `SCTP` + "`" + ` (supported only in`,
				},
				resource.Attribute{
					Name:        "protocol_port",
					Description: `(Required) The port on which to listen for client traffic.`,
				},
				resource.Attribute{
					Name:        "tenant_id",
					Description: `(Optional) Required for admins. The UUID of the tenant who owns the Listener. Only administrative users can specify a tenant UUID other than their own. Changing this creates a new Listener.`,
				},
				resource.Attribute{
					Name:        "loadbalancer_id",
					Description: `(Required) The load balancer on which to provision this Listener. Changing this creates a new Listener.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Optional) Human-readable name for the Listener. Does not have to be unique.`,
				},
				resource.Attribute{
					Name:        "default_pool_id",
					Description: `(Optional) The ID of the default pool with which the Listener is associated.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `(Optional) Human-readable description for the Listener.`,
				},
				resource.Attribute{
					Name:        "connection_limit",
					Description: `(Optional) The maximum number of connections allowed for the Listener.`,
				},
				resource.Attribute{
					Name:        "timeout_client_data",
					Description: `(Optional) The client inactivity timeout in milliseconds.`,
				},
				resource.Attribute{
					Name:        "timeout_member_connect",
					Description: `(Optional) The member connection timeout in milliseconds.`,
				},
				resource.Attribute{
					Name:        "timeout_member_data",
					Description: `(Optional) The member inactivity timeout in milliseconds.`,
				},
				resource.Attribute{
					Name:        "timeout_tcp_inspect",
					Description: `(Optional) The time in milliseconds, to wait for additional TCP packets for content inspection.`,
				},
				resource.Attribute{
					Name:        "default_tls_container_ref",
					Description: `(Optional) A reference to a Barbican Secrets container which stores TLS information. This is required if the protocol is ` + "`" + `TERMINATED_HTTPS` + "`" + `. See [here](https://docs.openstack.org/octavia/latest/user/guides/basic-cookbook.html#deploy-a-tls-terminated-https-load-balancer) for more information.`,
				},
				resource.Attribute{
					Name:        "sni_container_refs",
					Description: `(Optional) A list of references to Barbican Secrets containers which store SNI information. See [here](https://docs.openstack.org/octavia/latest/user/guides/basic-cookbook.html#deploy-a-tls-terminated-https-load-balancer) for more information.`,
				},
				resource.Attribute{
					Name:        "admin_state_up",
					Description: `(Optional) The administrative state of the Listener. A valid value is true (UP) or false (DOWN).`,
				},
				resource.Attribute{
					Name:        "insert_headers",
					Description: `(Optional) The list of key value pairs representing headers to insert into the request before it is sent to the backend members. Changing this updates the headers of the existing listener.`,
				},
				resource.Attribute{
					Name:        "allowed_cidrs",
					Description: `(Optional) A list of CIDR blocks that are permitted to connect to this listener, denying all other source addresses. If not present, defaults to allow all.`,
				},
				resource.Attribute{
					Name:        "alpn_protocols",
					Description: `(Optional) A list of ALPN protocols. Available protocols: ` + "`" + `http/1.0` + "`" + `, ` + "`" + `http/1.1` + "`" + `, ` + "`" + `h2` + "`" + `. Supported only in`,
				},
				resource.Attribute{
					Name:        "client_authentication",
					Description: `(Optional) The TLS client authentication mode. Available options: ` + "`" + `NONE` + "`" + `, ` + "`" + `OPTIONAL` + "`" + ` or ` + "`" + `MANDATORY` + "`" + `. Requires ` + "`" + `TERMINATED_HTTPS` + "`" + ` listener protocol and the ` + "`" + `client_ca_tls_container_ref` + "`" + `. Supported only in`,
				},
				resource.Attribute{
					Name:        "client_ca_tls_container_ref",
					Description: `(Optional) The ref of the key manager service secret containing a PEM format client CA certificate bundle for ` + "`" + `TERMINATED_HTTPS` + "`" + ` listeners. Required if ` + "`" + `client_authentication` + "`" + ` is ` + "`" + `OPTIONAL` + "`" + ` or ` + "`" + `MANDATORY` + "`" + `. Supported only in`,
				},
				resource.Attribute{
					Name:        "client_crl_container_ref",
					Description: `(Optional) The URI of the key manager service secret containing a PEM format CA revocation list file for ` + "`" + `TERMINATED_HTTPS` + "`" + ` listeners. Supported only in`,
				},
				resource.Attribute{
					Name:        "hsts_include_subdomains",
					Description: `(Optional) Defines whether the`,
				},
				resource.Attribute{
					Name:        "hsts_max_age",
					Description: `(Optional) The value of the`,
				},
				resource.Attribute{
					Name:        "hsts_preload",
					Description: `(Optional) Defines whether the`,
				},
				resource.Attribute{
					Name:        "tls_ciphers",
					Description: `(Optional) List of ciphers in OpenSSL format (colon-separated). See https://www.openssl.org/docs/man1.1.1/man1/ciphers.html for more information. Supported only in`,
				},
				resource.Attribute{
					Name:        "tls_versions",
					Description: `(Optional) A list of TLS protocol versions. Available versions: ` + "`" + `TLSv1` + "`" + `, ` + "`" + `TLSv1.1` + "`" + `, ` + "`" + `TLSv1.2` + "`" + `, ` + "`" + `TLSv1.3` + "`" + `. Supported only in`,
				},
				resource.Attribute{
					Name:        "tags",
					Description: `(Optional) A list of simple strings assigned to the pool. Available for Octavia`,
				},
				resource.Attribute{
					Name:        "id",
					Description: `The unique ID for the Listener.`,
				},
				resource.Attribute{
					Name:        "protocol",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "protocol_port",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "tenant_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "loadbalancer_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "default_pool_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "connection_limit",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "timeout_client_data",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "timeout_member_connect",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "timeout_member_data",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "timeout_tcp_inspect",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "default_tls_container_ref",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "sni_container_refs",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "admin_state_up",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "insert_headers",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "allowed_cidrs",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "alpn_protocols",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "client_authentication",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "client_ca_tls_container_ref",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "client_crl_container_ref",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "hsts_include_subdomains",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "hsts_max_age",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "hsts_preload",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "tls_ciphers",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "tls_versions",
					Description: `See Argument Reference above`,
				},
				resource.Attribute{
					Name:        "tags",
					Description: `See Argument Reference above. ## Import Load Balancer Listener can be imported using the Listener ID, e.g.: ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_lb_listener_v2.listener_1 b67ce64e-8b26-405d-afeb-4a078901f15a ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "id",
					Description: `The unique ID for the Listener.`,
				},
				resource.Attribute{
					Name:        "protocol",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "protocol_port",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "tenant_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "loadbalancer_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "default_pool_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "connection_limit",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "timeout_client_data",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "timeout_member_connect",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "timeout_member_data",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "timeout_tcp_inspect",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "default_tls_container_ref",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "sni_container_refs",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "admin_state_up",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "insert_headers",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "allowed_cidrs",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "alpn_protocols",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "client_authentication",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "client_ca_tls_container_ref",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "client_crl_container_ref",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "hsts_include_subdomains",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "hsts_max_age",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "hsts_preload",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "tls_ciphers",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "tls_versions",
					Description: `See Argument Reference above`,
				},
				resource.Attribute{
					Name:        "tags",
					Description: `See Argument Reference above. ## Import Load Balancer Listener can be imported using the Listener ID, e.g.: ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_lb_listener_v2.listener_1 b67ce64e-8b26-405d-afeb-4a078901f15a ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_lb_loadbalancer_v2",
			Category:         "Load Balancing as a Service / Octavia",
			ShortDescription: `Manages a V2 loadbalancer resource within OpenStack.`,
			Description:      ``,
			Icon:             "lb-gray.svg",
			Keywords: []string{
				"load",
				"balancing",
				"as",
				"a",
				"service",
				"octavia",
				"lb",
				"loadbalancer",
				"v2",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V2 Networking client. A Networking client is needed to create an LB member. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used. Changing this creates a new LB member.`,
				},
				resource.Attribute{
					Name:        "vip_subnet_id",
					Description: `(Optional) The subnet on which to allocate the Loadbalancer's address. A tenant can only create Loadbalancers on networks authorized by policy (e.g. networks that belong to them or networks that are shared). Changing this creates a new loadbalancer. Exactly one of ` + "`" + `vip_subnet_id` + "`" + `, ` + "`" + `vip_network_id` + "`" + ` or ` + "`" + `vip_port_id` + "`" + ` has to be defined.`,
				},
				resource.Attribute{
					Name:        "vip_network_id",
					Description: `(Optional) The network on which to allocate the Loadbalancer's address. A tenant can only create Loadbalancers on networks authorized by policy (e.g. networks that belong to them or networks that are shared). Changing this creates a new loadbalancer. Exactly one of ` + "`" + `vip_subnet_id` + "`" + `, ` + "`" + `vip_network_id` + "`" + ` or ` + "`" + `vip_port_id` + "`" + ` has to be defined.`,
				},
				resource.Attribute{
					Name:        "vip_port_id",
					Description: `(Optional) The port UUID that the loadbalancer will use. Changing this creates a new loadbalancer. Exactly one of ` + "`" + `vip_subnet_id` + "`" + `, ` + "`" + `vip_network_id` + "`" + ` or ` + "`" + `vip_port_id` + "`" + ` has to be defined.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Optional) Human-readable name for the Loadbalancer. Does not have to be unique.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `(Optional) Human-readable description for the Loadbalancer.`,
				},
				resource.Attribute{
					Name:        "tenant_id",
					Description: `(Optional) Required for admins. The UUID of the tenant who owns the Loadbalancer. Only administrative users can specify a tenant UUID other than their own. Changing this creates a new loadbalancer.`,
				},
				resource.Attribute{
					Name:        "vip_address",
					Description: `(Optional) The ip address of the load balancer. Changing this creates a new loadbalancer.`,
				},
				resource.Attribute{
					Name:        "vip_qos_policy_id",
					Description: `(Optional) The ID of the QoS Policy which will be applied to the Virtual IP (VIP).`,
				},
				resource.Attribute{
					Name:        "admin_state_up",
					Description: `(Optional) The administrative state of the Loadbalancer. A valid value is true (UP) or false (DOWN).`,
				},
				resource.Attribute{
					Name:        "flavor_id",
					Description: `(Optional) The UUID of a flavor. Changing this creates a new loadbalancer.`,
				},
				resource.Attribute{
					Name:        "loadbalancer_provider",
					Description: `(Optional) The name of the provider. Changing this creates a new loadbalancer.`,
				},
				resource.Attribute{
					Name:        "availability_zone",
					Description: `(Optional) The availability zone of the Loadbalancer. Changing this creates a new loadbalancer. Available only for Octavia`,
				},
				resource.Attribute{
					Name:        "security_group_ids",
					Description: `(Optional) A list of security group IDs to apply to the loadbalancer. The security groups must be specified by ID and not name (as opposed to how they are configured with the Compute Instance).`,
				},
				resource.Attribute{
					Name:        "tags",
					Description: `(Optional) A list of simple strings assigned to the loadbalancer. Available only for Octavia`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "vip_subnet_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "vip_network_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "vip_port_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "tenant_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "vip_address",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "admin_state_up",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "flavor_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "loadbalancer_provider",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "availability_zone",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "security_group_ids",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "tags",
					Description: `See Argument Reference above.`,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "vip_subnet_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "vip_network_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "vip_port_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "tenant_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "vip_address",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "admin_state_up",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "flavor_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "loadbalancer_provider",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "availability_zone",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "security_group_ids",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "tags",
					Description: `See Argument Reference above.`,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_lb_member_v2",
			Category:         "Load Balancing as a Service / Octavia",
			ShortDescription: `Manages a V2 member resource within OpenStack.`,
			Description:      ``,
			Keywords: []string{
				"load",
				"balancing",
				"as",
				"a",
				"service",
				"octavia",
				"lb",
				"member",
				"v2",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V2 Networking client. A Networking client is needed to create a member. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used. Changing this creates a new member.`,
				},
				resource.Attribute{
					Name:        "pool_id",
					Description: `(Required) The id of the pool that this member will be assigned to. Changing this creates a new member.`,
				},
				resource.Attribute{
					Name:        "subnet_id",
					Description: `(Optional) The subnet in which to access the member. Changing this creates a new member.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Optional) Human-readable name for the member.`,
				},
				resource.Attribute{
					Name:        "tenant_id",
					Description: `(Optional) Required for admins. The UUID of the tenant who owns the member. Only administrative users can specify a tenant UUID other than their own. Changing this creates a new member.`,
				},
				resource.Attribute{
					Name:        "address",
					Description: `(Required) The IP address of the member to receive traffic from the load balancer. Changing this creates a new member.`,
				},
				resource.Attribute{
					Name:        "protocol_port",
					Description: `(Required) The port on which to listen for client traffic. Changing this creates a new member.`,
				},
				resource.Attribute{
					Name:        "weight",
					Description: `(Optional) A positive integer value that indicates the relative portion of traffic that this member should receive from the pool. For example, a member with a weight of 10 receives five times as much traffic as a member with a weight of 2. Defaults to 1.`,
				},
				resource.Attribute{
					Name:        "admin_state_up",
					Description: `(Optional) The administrative state of the member. A valid value is true (UP) or false (DOWN). Defaults to true.`,
				},
				resource.Attribute{
					Name:        "monitor_address",
					Description: `(Optional) An alternate IP address used for health monitoring a backend member. Available only for Octavia`,
				},
				resource.Attribute{
					Name:        "monitor_port",
					Description: `(Optional) An alternate protocol port used for health monitoring a backend member. Available only for Octavia`,
				},
				resource.Attribute{
					Name:        "backup",
					Description: `(Optional) Boolean that indicates whether that member works as a backup or not. Available only for Octavia >= 2.1.`,
				},
				resource.Attribute{
					Name:        "tags",
					Description: `(Optional) A list of simple strings assigned to the member. Available only for Octavia >= 2.5. ## Attributes Reference The following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "id",
					Description: `The unique ID for the member.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "weight",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "admin_state_up",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "tenant_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "subnet_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "pool_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "address",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "protocol_port",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "monitor_address",
					Description: `See Argument reference above.`,
				},
				resource.Attribute{
					Name:        "monitor_port",
					Description: `See Argument reference above.`,
				},
				resource.Attribute{
					Name:        "backup",
					Description: `See Argument reference above.`,
				},
				resource.Attribute{
					Name:        "tags",
					Description: `See Argument Reference above. ## Import Load Balancer Pool Member can be imported using the Pool ID and Member ID separated by a slash, e.g.: ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_lb_member_v2.member_1 c22974d2-4c95-4bcb-9819-0afc5ed303d5/9563b79c-8460-47da-8a95-2711b746510f ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "id",
					Description: `The unique ID for the member.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "weight",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "admin_state_up",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "tenant_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "subnet_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "pool_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "address",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "protocol_port",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "monitor_address",
					Description: `See Argument reference above.`,
				},
				resource.Attribute{
					Name:        "monitor_port",
					Description: `See Argument reference above.`,
				},
				resource.Attribute{
					Name:        "backup",
					Description: `See Argument reference above.`,
				},
				resource.Attribute{
					Name:        "tags",
					Description: `See Argument Reference above. ## Import Load Balancer Pool Member can be imported using the Pool ID and Member ID separated by a slash, e.g.: ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_lb_member_v2.member_1 c22974d2-4c95-4bcb-9819-0afc5ed303d5/9563b79c-8460-47da-8a95-2711b746510f ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_lb_members_v2",
			Category:         "Load Balancing as a Service / Octavia",
			ShortDescription: `Manages a V2 members resource within OpenStack (batch members update).`,
			Description:      ``,
			Keywords: []string{
				"load",
				"balancing",
				"as",
				"a",
				"service",
				"octavia",
				"lb",
				"members",
				"v2",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V2 Networking client. A Networking client is needed to create pool members. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used. Changing this creates a new members resource.`,
				},
				resource.Attribute{
					Name:        "pool_id",
					Description: `(Required) The id of the pool that members will be assigned to. Changing this creates a new members resource.`,
				},
				resource.Attribute{
					Name:        "member",
					Description: `(Optional) A set of dictionaries containing member parameters. The structure is described below. The ` + "`" + `member` + "`" + ` block supports:`,
				},
				resource.Attribute{
					Name:        "subnet_id",
					Description: `(Optional) The subnet in which to access the member.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Optional) Human-readable name for the member.`,
				},
				resource.Attribute{
					Name:        "address",
					Description: `(Required) The IP address of the members to receive traffic from the load balancer.`,
				},
				resource.Attribute{
					Name:        "protocol_port",
					Description: `(Required) The port on which to listen for client traffic.`,
				},
				resource.Attribute{
					Name:        "weight",
					Description: `(Optional) A positive integer value that indicates the relative portion of traffic that this members should receive from the pool. For example, a member with a weight of 10 receives five times as much traffic as a member with a weight of 2. Defaults to 1.`,
				},
				resource.Attribute{
					Name:        "monitor_port",
					Description: `(Optional) An alternate protocol port used for health monitoring a backend member.`,
				},
				resource.Attribute{
					Name:        "monitor_address",
					Description: `(Optional) An alternate IP address used for health monitoring a backend member.`,
				},
				resource.Attribute{
					Name:        "admin_state_up",
					Description: `(Optional) The administrative state of the member. A valid value is true (UP) or false (DOWN). Defaults to true.`,
				},
				resource.Attribute{
					Name:        "backup",
					Description: `(Optional) A bool that indicates whether the member is backup.`,
				},
				resource.Attribute{
					Name:        "id",
					Description: `The unique ID for the members.`,
				},
				resource.Attribute{
					Name:        "pool_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "member",
					Description: `See Argument Reference above. ## Import Load Balancer Pool Members can be imported using the Pool ID, e.g.: ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_lb_members_v2.members_1 c22974d2-4c95-4bcb-9819-0afc5ed303d5 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "id",
					Description: `The unique ID for the members.`,
				},
				resource.Attribute{
					Name:        "pool_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "member",
					Description: `See Argument Reference above. ## Import Load Balancer Pool Members can be imported using the Pool ID, e.g.: ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_lb_members_v2.members_1 c22974d2-4c95-4bcb-9819-0afc5ed303d5 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_lb_monitor_v2",
			Category:         "Load Balancing as a Service / Octavia",
			ShortDescription: `Manages a V2 monitor resource within OpenStack.`,
			Description:      ``,
			Icon:             "lb-gray.svg",
			Keywords: []string{
				"load",
				"balancing",
				"as",
				"a",
				"service",
				"octavia",
				"lb",
				"monitor",
				"v2",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V2 Networking client. A Networking client is needed to create a monitor. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used. Changing this creates a new monitor.`,
				},
				resource.Attribute{
					Name:        "pool_id",
					Description: `(Required) The id of the pool that this monitor will be assigned to.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Optional) The Name of the Monitor.`,
				},
				resource.Attribute{
					Name:        "domain_name",
					Description: `(Optional) The domain name to use in the HTTP host header health monitor requests. Supported in Octavia API version 2.10 or later.`,
				},
				resource.Attribute{
					Name:        "tenant_id",
					Description: `(Optional) Required for admins. The UUID of the tenant who owns the monitor. Only administrative users can specify a tenant UUID other than their own. Changing this creates a new monitor.`,
				},
				resource.Attribute{
					Name:        "type",
					Description: `(Required) The type of probe, which is PING, TCP, HTTP, HTTPS, TLS-HELLO, SCTP or UDP-CONNECT, that is sent by the loadbalancer to verify the member state. Changing this creates a new monitor.`,
				},
				resource.Attribute{
					Name:        "delay",
					Description: `(Required) The time, in seconds, between sending probes to members.`,
				},
				resource.Attribute{
					Name:        "timeout",
					Description: `(Required) Maximum number of seconds for a monitor to wait for a ping reply before it times out. The value must be less than the delay value.`,
				},
				resource.Attribute{
					Name:        "max_retries",
					Description: `(Required) Number of permissible ping failures before changing the member's status to INACTIVE. Must be a number between 1 and 10.`,
				},
				resource.Attribute{
					Name:        "max_retries_down",
					Description: `(Optional) Number of permissible ping failures before changing the member's status to ERROR. Must be a number between 1 and 10. The default is 3. Changing this updates the max_retries_down of the existing monitor.`,
				},
				resource.Attribute{
					Name:        "url_path",
					Description: `(Optional) Required for HTTP(S) types. URI path that will be accessed if monitor type is HTTP or HTTPS. Default is ` + "`" + `/` + "`" + `.`,
				},
				resource.Attribute{
					Name:        "http_method",
					Description: `(Optional) Required for HTTP(S) types. The HTTP method that the health monitor uses for requests. One of CONNECT, DELETE, GET, HEAD, OPTIONS, PATCH, POST, PUT, or TRACE. The default is GET.`,
				},
				resource.Attribute{
					Name:        "http_version",
					Description: `(Optional) Required for HTTP(S) types. The HTTP version that the health monitor uses for requests. One of ` + "`" + `1.0` + "`" + ` or 1.1` + "`" + ` is supported for HTTP(S) monitors. The default is ` + "`" + `1.0` + "`" + `. Supported in Octavia API version 2.10 or later.`,
				},
				resource.Attribute{
					Name:        "expected_codes",
					Description: `(Optional) Required for HTTP(S) types. Expected HTTP codes for a passing HTTP(S) monitor. You can either specify a single status like "200", a list like "200, 202" or a range like "200-202". Default is "200".`,
				},
				resource.Attribute{
					Name:        "admin_state_up",
					Description: `(Optional) The administrative state of the monitor. A valid value is true (UP) or false (DOWN). ## Attributes Reference The following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "id",
					Description: `The unique ID for the monitor.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "domain_name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "tenant_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "type",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "delay",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "timeout",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "max_retries",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "max_retries_down",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "url_path",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "http_method",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "http_version",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "expected_codes",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "admin_state_up",
					Description: `See Argument Reference above. ## Import Load Balancer Pool Monitor can be imported using the Monitor ID, e.g.: ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_lb_monitor_v2.monitor_1 47c26fc3-2403-427a-8c79-1589bd0533c2 ` + "`" + `` + "`" + `` + "`" + ` In case of using OpenContrail, the import may not work properly. If you face an issue, try to import the monitor providing its parent pool ID: ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_lb_monitor_v2.monitor_1 47c26fc3-2403-427a-8c79-1589bd0533c2/708bc224-0f8c-4981-ac82-97095fe051b6 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "id",
					Description: `The unique ID for the monitor.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "domain_name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "tenant_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "type",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "delay",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "timeout",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "max_retries",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "max_retries_down",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "url_path",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "http_method",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "http_version",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "expected_codes",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "admin_state_up",
					Description: `See Argument Reference above. ## Import Load Balancer Pool Monitor can be imported using the Monitor ID, e.g.: ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_lb_monitor_v2.monitor_1 47c26fc3-2403-427a-8c79-1589bd0533c2 ` + "`" + `` + "`" + `` + "`" + ` In case of using OpenContrail, the import may not work properly. If you face an issue, try to import the monitor providing its parent pool ID: ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_lb_monitor_v2.monitor_1 47c26fc3-2403-427a-8c79-1589bd0533c2/708bc224-0f8c-4981-ac82-97095fe051b6 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_lb_pool_v2",
			Category:         "Load Balancing as a Service / Octavia",
			ShortDescription: `Manages a V2 pool resource within OpenStack.`,
			Description:      ``,
			Keywords: []string{
				"load",
				"balancing",
				"as",
				"a",
				"service",
				"octavia",
				"lb",
				"pool",
				"v2",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V2 Networking client. A Networking client is needed to create a pool. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used. Changing this creates a new pool.`,
				},
				resource.Attribute{
					Name:        "tenant_id",
					Description: `(Optional) Required for admins. The UUID of the tenant who owns the pool. Only administrative users can specify a tenant UUID other than their own. Changing this creates a new pool.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Optional) Human-readable name for the pool.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `(Optional) Human-readable description for the pool.`,
				},
				resource.Attribute{
					Name:        "protocol",
					Description: `(Required) The protocol - can either be TCP, HTTP, HTTPS, PROXY, UDP, PROXYV2 (`,
				},
				resource.Attribute{
					Name:        "loadbalancer_id",
					Description: `(Optional) The load balancer on which to provision this pool. Changing this creates a new pool. Note: One of LoadbalancerID or ListenerID must be provided.`,
				},
				resource.Attribute{
					Name:        "listener_id",
					Description: `(Optional) The Listener on which the members of the pool will be associated with. Changing this creates a new pool. Note: One of LoadbalancerID or ListenerID must be provided.`,
				},
				resource.Attribute{
					Name:        "lb_method",
					Description: `(Required) The load balancing algorithm to distribute traffic to the pool's members. Must be one of ROUND_ROBIN, LEAST_CONNECTIONS, SOURCE_IP, or SOURCE_IP_PORT.`,
				},
				resource.Attribute{
					Name:        "persistence",
					Description: `(Optional) Omit this field to prevent session persistence. Indicates whether connections in the same session will be processed by the same Pool member or not. Changing this creates a new pool.`,
				},
				resource.Attribute{
					Name:        "alpn_protocols",
					Description: `(Optional) A list of ALPN protocols. Available protocols: ` + "`" + `http/1.0` + "`" + `, ` + "`" + `http/1.1` + "`" + `, ` + "`" + `h2` + "`" + `. Supported only in`,
				},
				resource.Attribute{
					Name:        "ca_tls_container_ref",
					Description: `(Optional) The reference of the key manager service secret containing a PEM format CA certificate bundle for ` + "`" + `tls_enabled` + "`" + ` pools. Supported only in`,
				},
				resource.Attribute{
					Name:        "crl_container_ref",
					Description: `(Optional) The reference of the key manager service secret containing a PEM format CA revocation list file for ` + "`" + `tls_enabled` + "`" + ` pools. Supported only in`,
				},
				resource.Attribute{
					Name:        "tls_enabled",
					Description: `(Optional) When true connections to backend member servers will use TLS encryption. Default is false. Supported only in`,
				},
				resource.Attribute{
					Name:        "tls_container_ref",
					Description: `(Optional) The reference to the key manager service secret containing a PKCS12 format certificate/key bundle for ` + "`" + `tls_enabled` + "`" + ` pools for TLS client authentication to the member servers. Supported only in`,
				},
				resource.Attribute{
					Name:        "tls_ciphers",
					Description: `(Optional) List of ciphers in OpenSSL format (colon-separated). See https://www.openssl.org/docs/man1.1.1/man1/ciphers.html for more information. Supported only in`,
				},
				resource.Attribute{
					Name:        "tls_versions",
					Description: `(Optional) A list of TLS protocol versions. Available versions: ` + "`" + `TLSv1` + "`" + `, ` + "`" + `TLSv1.1` + "`" + `, ` + "`" + `TLSv1.2` + "`" + `, ` + "`" + `TLSv1.3` + "`" + `. Supported only in`,
				},
				resource.Attribute{
					Name:        "admin_state_up",
					Description: `(Optional) The administrative state of the pool. A valid value is true (UP) or false (DOWN). The ` + "`" + `persistence` + "`" + ` argument supports:`,
				},
				resource.Attribute{
					Name:        "type",
					Description: `(Required) The type of persistence mode. The current specification supports SOURCE_IP, HTTP_COOKIE, and APP_COOKIE.`,
				},
				resource.Attribute{
					Name:        "cookie_name",
					Description: `(Optional) The name of the cookie if persistence mode is set appropriately. Required if ` + "`" + `type = APP_COOKIE` + "`" + `. ## Attributes Reference The following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "id",
					Description: `The unique ID for the pool.`,
				},
				resource.Attribute{
					Name:        "tenant_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "protocol",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "loadbalancer_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "listener_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "lb_method",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "persistence",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "alpn_protocols",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "ca_tls_container_ref",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "crl_container_ref",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "tls_enabled",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "tls_container_ref",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "tls_ciphers",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "tls_versions",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "admin_state_up",
					Description: `See Argument Reference above. ## Import Load Balancer Pool can be imported using the Pool ID, e.g.: ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_lb_pool_v2.pool_1 60ad9ee4-249a-4d60-a45b-aa60e046c513 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "id",
					Description: `The unique ID for the pool.`,
				},
				resource.Attribute{
					Name:        "tenant_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "protocol",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "loadbalancer_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "listener_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "lb_method",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "persistence",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "alpn_protocols",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "ca_tls_container_ref",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "crl_container_ref",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "tls_enabled",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "tls_container_ref",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "tls_ciphers",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "tls_versions",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "admin_state_up",
					Description: `See Argument Reference above. ## Import Load Balancer Pool can be imported using the Pool ID, e.g.: ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_lb_pool_v2.pool_1 60ad9ee4-249a-4d60-a45b-aa60e046c513 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_lb_quota_v2",
			Category:         "Load Balancing as a Service / Octavia",
			ShortDescription: `Manages a V2 quota resource within OpenStack.`,
			Description:      ``,
			Keywords: []string{
				"load",
				"balancing",
				"as",
				"a",
				"service",
				"octavia",
				"lb",
				"quota",
				"v2",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "project_id",
					Description: `(Required) ID of the project to manage quotas. Changing this creates a new quota.`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) Region in which to manage quotas. Changing this creates a new quota. If ommited, the region of the credentials is used.`,
				},
				resource.Attribute{
					Name:        "loadbalancer",
					Description: `(Optional) Quota value for loadbalancers. Changing this updates the existing quota. Omitting it sets it to 0.`,
				},
				resource.Attribute{
					Name:        "listener",
					Description: `(Optional) Quota value for listeners. Changing this updates the existing quota. Omitting it sets it to 0.`,
				},
				resource.Attribute{
					Name:        "member",
					Description: `(Optional) Quota value for members. Changing this updates the existing quota. Omitting it sets it to 0.`,
				},
				resource.Attribute{
					Name:        "pool",
					Description: `(Optional) Quota value for pools. Changing this updates the the existing quota. Omitting it sets it to 0.`,
				},
				resource.Attribute{
					Name:        "health_monitor",
					Description: `(Optional) Quota value for health_monitors. Changing this updates the existing quota. Omitting it sets it to 0.`,
				},
				resource.Attribute{
					Name:        "l7_policy",
					Description: `(Optional) Quota value for l7_policies. Changing this updates the existing quota. Omitting it sets it to 0. Available in`,
				},
				resource.Attribute{
					Name:        "l7_rule",
					Description: `(Optional) Quota value for l7_rules. Changing this updates the existing quota. Omitting it sets it to 0. Available in`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "loadbalancer",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "listener",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "member",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "pool",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "health_monitor",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "l7_policy",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "l7_rule",
					Description: `See Argument Reference above. ## Import Quotas can be imported using the ` + "`" + `project_id/region_name` + "`" + `, where region_name is the one defined is the Openstack credentials that are in use. E.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_lb_quota_v2.quota_1 2a0f2240-c5e6-41de-896d-e80d97428d6b/region_1 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "project_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "loadbalancer",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "listener",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "member",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "pool",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "health_monitor",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "l7_policy",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "l7_rule",
					Description: `See Argument Reference above. ## Import Quotas can be imported using the ` + "`" + `project_id/region_name` + "`" + `, where region_name is the one defined is the Openstack credentials that are in use. E.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_lb_quota_v2.quota_1 2a0f2240-c5e6-41de-896d-e80d97428d6b/region_1 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_networking_address_group_v2",
			Category:         "Networking / Neutron",
			ShortDescription: `Manages a V2 Neutron address group resource within OpenStack.`,
			Description:      ``,
			Keywords: []string{
				"networking",
				"neutron",
				"address",
				"group",
				"v2",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V2 networking client. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used. Changing this creates a new address group.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Optional) A name of the address group.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `(Optional) A description of the address group.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `(Optional) The owner of the address group. Required if admin wants to create a group for a specific project. Changing this creates a new address group.`,
				},
				resource.Attribute{
					Name:        "addresses",
					Description: `(Required) A list of CIDR blocks that define the addresses in the address group. Each address must be a valid IPv4 or IPv6 CIDR block. ## Attributes Reference The following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "addresses",
					Description: `See Argument Reference above. ## Import Address Groups can be imported using the ` + "`" + `id` + "`" + `, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_networking_address_group_v2.group_1 782fef9c-d03c-400a-9735-2f9af5681cb3 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "addresses",
					Description: `See Argument Reference above. ## Import Address Groups can be imported using the ` + "`" + `id` + "`" + `, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_networking_address_group_v2.group_1 782fef9c-d03c-400a-9735-2f9af5681cb3 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_networking_addressscope_v2",
			Category:         "Networking / Neutron",
			ShortDescription: `Manages a V2 Neutron addressscope resource within OpenStack.`,
			Description:      ``,
			Keywords: []string{
				"networking",
				"neutron",
				"addressscope",
				"v2",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V2 Networking client. A Networking client is needed to create a Neutron address-scope. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used. Changing this creates a new address-scope.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Required) The name of the address-scope. Changing this updates the name of the existing address-scope.`,
				},
				resource.Attribute{
					Name:        "ip_version",
					Description: `(Optional) IP version, either 4 (default) or 6. Changing this creates a new address-scope.`,
				},
				resource.Attribute{
					Name:        "shared",
					Description: `(Optional) Indicates whether this address-scope is shared across all projects. Changing this updates the shared status of the existing address-scope.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `(Optional) The owner of the address-scope. Required if admin wants to create a address-scope for another project. Changing this creates a new address-scope. ## Attributes Reference The following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "ip_version",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "shared",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `See Argument Reference above. ## Import Address-scopes can be imported using the ` + "`" + `id` + "`" + `, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_networking_addressscope_v2.addressscope_1 9cc35860-522a-4d35-974d-51d4b011801e ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "ip_version",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "shared",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `See Argument Reference above. ## Import Address-scopes can be imported using the ` + "`" + `id` + "`" + `, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_networking_addressscope_v2.addressscope_1 9cc35860-522a-4d35-974d-51d4b011801e ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_networking_bgp_peer_v2",
			Category:         "Networking / Neutron",
			ShortDescription: `Manages a V2 Neutron BGP Peer resource within OpenStack.`,
			Description:      ``,
			Keywords: []string{
				"networking",
				"neutron",
				"bgp",
				"peer",
				"v2",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V2 Networking client. A Networking client is needed to create a Neutron network. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used. Changing this creates a new BGP peer.`,
				},
			},
			Attributes: []resource.Attribute{},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_networking_bgp_speaker_v2",
			Category:         "Networking / Neutron",
			ShortDescription: `Manages a V2 Neutron BGP Speaker resource within OpenStack.`,
			Description:      ``,
			Keywords: []string{
				"networking",
				"neutron",
				"bgp",
				"speaker",
				"v2",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V2 Networking client. A Networking client is needed to create a Neutron network. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used. Changing this creates a new BGP speaker.`,
				},
				resource.Attribute{
					Name:        "advertise_tenant_networks",
					Description: `(Optional) A boolean value indicating whether to advertise tenant networks. Defaults to ` + "`" + `true` + "`" + `.`,
				},
				resource.Attribute{
					Name:        "networks",
					Description: `(Optional) A list of network IDs to associate with the BGP speaker.`,
				},
				resource.Attribute{
					Name:        "peers",
					Description: `(Optional) A list of BGP peer IDs to associate with the BGP speaker. ## Attributes Reference The following attributes are exported:`,
				},
			},
			Attributes: []resource.Attribute{},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_networking_floatingip_associate_v2",
			Category:         "Networking / Neutron",
			ShortDescription: `Associates a Floating IP to a Port`,
			Description:      ``,
			Icon:             "floatingip-gray.svg",
			Keywords: []string{
				"networking",
				"neutron",
				"floatingip",
				"associate",
				"v2",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V2 Networking client. A Networking client is needed to create a floating IP that can be used with another networking resource, such as a load balancer. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used. Changing this creates a new floating IP (which may or may not have a different address).`,
				},
				resource.Attribute{
					Name:        "floating_ip",
					Description: `(Required) IP Address of an existing floating IP.`,
				},
				resource.Attribute{
					Name:        "port_id",
					Description: `(Required) ID of an existing port with at least one IP address to associate with this floating IP. ## Attributes Reference The following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "floating_ip",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "port_id",
					Description: `See Argument Reference above. ## Import Floating IP associations can be imported using the ` + "`" + `id` + "`" + ` of the floating IP, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_networking_floatingip_associate_v2.fip 2c7f39f3-702b-48d1-940c-b50384177ee1 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "floating_ip",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "port_id",
					Description: `See Argument Reference above. ## Import Floating IP associations can be imported using the ` + "`" + `id` + "`" + ` of the floating IP, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_networking_floatingip_associate_v2.fip 2c7f39f3-702b-48d1-940c-b50384177ee1 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_networking_floatingip_v2",
			Category:         "Networking / Neutron",
			ShortDescription: `Manages a V2 floating IP resource within OpenStack Neutron (networking).`,
			Description:      ``,
			Icon:             "floatingip-gray.svg",
			Keywords: []string{
				"networking",
				"neutron",
				"floatingip",
				"v2",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V2 Networking client. A Networking client is needed to create a floating IP that can be used with another networking resource, such as a load balancer. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used. Changing this creates a new floating IP (which may or may not have a different address).`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `(Optional) Human-readable description for the floating IP.`,
				},
				resource.Attribute{
					Name:        "pool",
					Description: `(Required) The name of the pool from which to obtain the floating IP. Changing this creates a new floating IP.`,
				},
				resource.Attribute{
					Name:        "port_id",
					Description: `(Optional) ID of an existing port with at least one IP address to associate with this floating IP.`,
				},
				resource.Attribute{
					Name:        "tenant_id",
					Description: `(Optional) The target tenant ID in which to allocate the floating IP, if you specify this together with a port_id, make sure the target port belongs to the same tenant. Changing this creates a new floating IP (which may or may not have a different address)`,
				},
				resource.Attribute{
					Name:        "address",
					Description: `(Optional) The actual/specific floating IP to obtain. By default, non-admin users are not able to specify a floating IP, so you must either be an admin user or have had a custom policy or role applied to your OpenStack user or project.`,
				},
				resource.Attribute{
					Name:        "fixed_ip",
					Description: `Fixed IP of the port to associate with this floating IP. Required if the port has multiple fixed IPs.`,
				},
				resource.Attribute{
					Name:        "subnet_id",
					Description: `(Optional) The subnet ID of the floating IP pool. Specify this if the floating IP network has multiple subnets.`,
				},
				resource.Attribute{
					Name:        "subnet_ids",
					Description: `(Optional) A list of external subnet IDs to try over each to allocate a floating IP address. If a subnet ID in a list has exhausted floating IP pool, the next subnet ID will be tried. This argument is used only during the resource creation. Conflicts with a ` + "`" + `subnet_id` + "`" + ` argument.`,
				},
				resource.Attribute{
					Name:        "value_specs",
					Description: `(Optional) Map of additional options.`,
				},
				resource.Attribute{
					Name:        "tags",
					Description: `(Optional) A set of string tags for the floating IP.`,
				},
				resource.Attribute{
					Name:        "dns_name",
					Description: `(Optional) The floating IP DNS name. Available, when Neutron DNS extension is enabled. The data in this attribute will be published in an external DNS service when Neutron is configured to integrate with such a service. Changing this creates a new floating IP.`,
				},
				resource.Attribute{
					Name:        "dns_domain",
					Description: `(Optional) The floating IP DNS domain. Available, when Neutron DNS extension is enabled. The data in this attribute will be published in an external DNS service when Neutron is configured to integrate with such a service. Changing this creates a new floating IP. ## Attributes Reference The following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "pool",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "address",
					Description: `The actual floating IP address itself.`,
				},
				resource.Attribute{
					Name:        "port_id",
					Description: `ID of associated port.`,
				},
				resource.Attribute{
					Name:        "tenant_id",
					Description: `the ID of the tenant in which to create the floating IP.`,
				},
				resource.Attribute{
					Name:        "fixed_ip",
					Description: `The fixed IP which the floating IP maps to.`,
				},
				resource.Attribute{
					Name:        "tags",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "all_tags",
					Description: `The collection of tags assigned on the floating IP, which have been explicitly and implicitly added.`,
				},
				resource.Attribute{
					Name:        "dns_name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "dns_domain",
					Description: `See Argument Reference above. ## Import Floating IPs can be imported using the ` + "`" + `id` + "`" + `, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_networking_floatingip_v2.floatip_1 2c7f39f3-702b-48d1-940c-b50384177ee1 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "pool",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "address",
					Description: `The actual floating IP address itself.`,
				},
				resource.Attribute{
					Name:        "port_id",
					Description: `ID of associated port.`,
				},
				resource.Attribute{
					Name:        "tenant_id",
					Description: `the ID of the tenant in which to create the floating IP.`,
				},
				resource.Attribute{
					Name:        "fixed_ip",
					Description: `The fixed IP which the floating IP maps to.`,
				},
				resource.Attribute{
					Name:        "tags",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "all_tags",
					Description: `The collection of tags assigned on the floating IP, which have been explicitly and implicitly added.`,
				},
				resource.Attribute{
					Name:        "dns_name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "dns_domain",
					Description: `See Argument Reference above. ## Import Floating IPs can be imported using the ` + "`" + `id` + "`" + `, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_networking_floatingip_v2.floatip_1 2c7f39f3-702b-48d1-940c-b50384177ee1 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_networking_network_v2",
			Category:         "Networking / Neutron",
			ShortDescription: `Manages a V2 Neutron network resource within OpenStack.`,
			Description:      ``,
			Icon:             "network-gray.svg",
			Keywords: []string{
				"networking",
				"neutron",
				"network",
				"v2",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V2 Networking client. A Networking client is needed to create a Neutron network. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used. Changing this creates a new network.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Optional) The name of the network. Changing this updates the name of the existing network.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `(Optional) Human-readable description of the network. Changing this updates the name of the existing network.`,
				},
				resource.Attribute{
					Name:        "shared",
					Description: `(Optional) Specifies whether the network resource can be accessed by any tenant or not. Changing this updates the sharing capabilities of the existing network.`,
				},
				resource.Attribute{
					Name:        "external",
					Description: `(Optional) Specifies whether the network resource has the external routing facility. Valid values are true and false. Defaults to false. Changing this updates the external attribute of the existing network.`,
				},
				resource.Attribute{
					Name:        "tenant_id",
					Description: `(Optional) The owner of the network. Required if admin wants to create a network for another tenant. Changing this creates a new network.`,
				},
				resource.Attribute{
					Name:        "admin_state_up",
					Description: `(Optional) The administrative state of the network. Acceptable values are "true" and "false". Changing this value updates the state of the existing network.`,
				},
				resource.Attribute{
					Name:        "segments",
					Description: `(Optional) An array of one or more provider segment objects. Note: most Networking plug-ins (e.g. ML2 Plugin) and drivers do not support updating any provider related segments attributes. Check your plug-in whether it supports updating.`,
				},
				resource.Attribute{
					Name:        "value_specs",
					Description: `(Optional) Map of additional options.`,
				},
				resource.Attribute{
					Name:        "availability_zone_hints",
					Description: `(Optional) An availability zone is used to make network resources highly available. Used for resources with high availability so that they are scheduled on different availability zones. Changing this creates a new network.`,
				},
				resource.Attribute{
					Name:        "tags",
					Description: `(Optional) A set of string tags for the network.`,
				},
				resource.Attribute{
					Name:        "transparent_vlan",
					Description: `(Optional) Specifies whether the network resource has the VLAN transparent attribute set. Valid values are true and false. Defaults to false. Changing this updates the ` + "`" + `transparent_vlan` + "`" + ` attribute of the existing network.`,
				},
				resource.Attribute{
					Name:        "port_security_enabled",
					Description: `(Optional) Whether to explicitly enable or disable port security on the network. Port Security is usually enabled by default, so omitting this argument will usually result in a value of "true". Setting this explicitly to ` + "`" + `false` + "`" + ` will disable port security. Valid values are ` + "`" + `true` + "`" + ` and ` + "`" + `false` + "`" + `.`,
				},
				resource.Attribute{
					Name:        "mtu",
					Description: `(Optional) The network MTU. Available for read-only, when Neutron ` + "`" + `net-mtu` + "`" + ` extension is enabled. Available for the modification, when Neutron ` + "`" + `net-mtu-writable` + "`" + ` extension is enabled.`,
				},
				resource.Attribute{
					Name:        "dns_domain",
					Description: `(Optional) The network DNS domain. Available, when Neutron DNS extension is enabled. The ` + "`" + `dns_domain` + "`" + ` of a network in conjunction with the ` + "`" + `dns_name` + "`" + ` attribute of its ports will be published in an external DNS service when Neutron is configured to integrate with such a service.`,
				},
				resource.Attribute{
					Name:        "qos_policy_id",
					Description: `(Optional) Reference to the associated QoS policy. The ` + "`" + `segments` + "`" + ` block supports:`,
				},
				resource.Attribute{
					Name:        "physical_network",
					Description: `The physical network where this network is implemented.`,
				},
				resource.Attribute{
					Name:        "segmentation_id",
					Description: `An isolated segment on the physical network.`,
				},
				resource.Attribute{
					Name:        "network_type",
					Description: `The type of physical network. ## Attributes Reference The following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "shared",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "external",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "tenant_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "admin_state_up",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "availability_zone_hints",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "tags",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "all_tags",
					Description: `The collection of tags assigned on the network, which have been explicitly and implicitly added.`,
				},
				resource.Attribute{
					Name:        "transparent_vlan",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "segments",
					Description: `An array of one or more provider segment objects.`,
				},
				resource.Attribute{
					Name:        "port_security_enabled",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "mtu",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "dns_domain",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "qos_policy_id",
					Description: `See Argument Reference above. ## Import Networks can be imported using the ` + "`" + `id` + "`" + `, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_networking_network_v2.network_1 d90ce693-5ccf-4136-a0ed-152ce412b6b9 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "shared",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "external",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "tenant_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "admin_state_up",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "availability_zone_hints",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "tags",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "all_tags",
					Description: `The collection of tags assigned on the network, which have been explicitly and implicitly added.`,
				},
				resource.Attribute{
					Name:        "transparent_vlan",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "segments",
					Description: `An array of one or more provider segment objects.`,
				},
				resource.Attribute{
					Name:        "port_security_enabled",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "mtu",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "dns_domain",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "qos_policy_id",
					Description: `See Argument Reference above. ## Import Networks can be imported using the ` + "`" + `id` + "`" + `, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_networking_network_v2.network_1 d90ce693-5ccf-4136-a0ed-152ce412b6b9 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_networking_port_secgroup_associate_v2",
			Category:         "Networking / Neutron",
			ShortDescription: `Manages a V2 port's security groups within OpenStack.`,
			Description:      ``,
			Keywords: []string{
				"networking",
				"neutron",
				"port",
				"secgroup",
				"associate",
				"v2",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V2 networking client. A networking client is needed to manage a port. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used. Changing this creates a new resource.`,
				},
				resource.Attribute{
					Name:        "port_id",
					Description: `(Required) An UUID of the port to apply security groups to.`,
				},
				resource.Attribute{
					Name:        "security_group_ids",
					Description: `(Required) A list of security group IDs to apply to the port. The security groups must be specified by ID and not name (as opposed to how they are configured with the Compute Instance).`,
				},
				resource.Attribute{
					Name:        "enforce",
					Description: `(Optional) Whether to replace or append the list of security groups, specified in the ` + "`" + `security_group_ids` + "`" + `. Defaults to ` + "`" + `false` + "`" + `. ## Attributes Reference The following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "port_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "security_group_ids",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "all_security_group_ids",
					Description: `The collection of Security Group IDs on the port which have been explicitly and implicitly added. ## Import Port security group association can be imported using the ` + "`" + `id` + "`" + ` of the port, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_networking_port_secgroup_associate_v2.port_1 eae26a3e-1c33-4cc1-9c31-0cd729c438a1 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "port_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "security_group_ids",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "all_security_group_ids",
					Description: `The collection of Security Group IDs on the port which have been explicitly and implicitly added. ## Import Port security group association can be imported using the ` + "`" + `id` + "`" + ` of the port, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_networking_port_secgroup_associate_v2.port_1 eae26a3e-1c33-4cc1-9c31-0cd729c438a1 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_networking_port_v2",
			Category:         "Networking / Neutron",
			ShortDescription: `Manages a V2 port resource within OpenStack.`,
			Description:      ``,
			Keywords: []string{
				"networking",
				"neutron",
				"port",
				"v2",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V2 Networking client. A Networking client is needed to create a port. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used. Changing this creates a new port.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Optional) A unique name for the port. Changing this updates the ` + "`" + `name` + "`" + ` of an existing port.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `(Optional) Human-readable description of the port. Changing this updates the ` + "`" + `description` + "`" + ` of an existing port.`,
				},
				resource.Attribute{
					Name:        "network_id",
					Description: `(Required) The ID of the network to attach the port to. Changing this creates a new port.`,
				},
				resource.Attribute{
					Name:        "admin_state_up",
					Description: `(Optional) Administrative up/down status for the port (must be ` + "`" + `true` + "`" + ` or ` + "`" + `false` + "`" + ` if provided). Changing this updates the ` + "`" + `admin_state_up` + "`" + ` of an existing port.`,
				},
				resource.Attribute{
					Name:        "mac_address",
					Description: `(Optional) Specify a specific MAC address for the port. Changing this creates a new port.`,
				},
				resource.Attribute{
					Name:        "tenant_id",
					Description: `(Optional) The owner of the port. Required if admin wants to create a port for another tenant. Changing this creates a new port.`,
				},
				resource.Attribute{
					Name:        "device_owner",
					Description: `(Optional) The device owner of the port. Changing this creates a new port.`,
				},
				resource.Attribute{
					Name:        "security_group_ids",
					Description: `(Optional - Conflicts with ` + "`" + `no_security_groups` + "`" + `) A list of security group IDs to apply to the port. The security groups must be specified by ID and not name (as opposed to how they are configured with the Compute Instance).`,
				},
				resource.Attribute{
					Name:        "no_security_groups",
					Description: `(Optional - Conflicts with ` + "`" + `security_group_ids` + "`" + `) If set to ` + "`" + `true` + "`" + `, then no security groups are applied to the port. If set to ` + "`" + `false` + "`" + ` and no ` + "`" + `security_group_ids` + "`" + ` are specified, then the port will yield to the default behavior of the Networking service, which is to usually apply the "default" security group.`,
				},
				resource.Attribute{
					Name:        "device_id",
					Description: `(Optional) The ID of the device attached to the port. Changing this creates a new port.`,
				},
				resource.Attribute{
					Name:        "fixed_ip",
					Description: `(Optional - Conflicts with ` + "`" + `no_fixed_ip` + "`" + `) An array of desired IPs for this port. The structure is described below.`,
				},
				resource.Attribute{
					Name:        "no_fixed_ip",
					Description: `(Optional - Conflicts with ` + "`" + `fixed_ip` + "`" + `) Create a port with no fixed IP address. This will also remove any fixed IPs previously set on a port. ` + "`" + `true` + "`" + ` is the only valid value for this argument.`,
				},
				resource.Attribute{
					Name:        "allowed_address_pairs",
					Description: `(Optional) An IP/MAC Address pair of additional IP addresses that can be active on this port. The structure is described below.`,
				},
				resource.Attribute{
					Name:        "extra_dhcp_option",
					Description: `(Optional) An extra DHCP option that needs to be configured on the port. The structure is described below. Can be specified multiple times.`,
				},
				resource.Attribute{
					Name:        "port_security_enabled",
					Description: `(Optional) Whether to explicitly enable or disable port security on the port. Port Security is usually enabled by default, so omitting argument will usually result in a value of ` + "`" + `true` + "`" + `. Setting this explicitly to ` + "`" + `false` + "`" + ` will disable port security. In order to disable port security, the port must not have any security groups. Valid values are ` + "`" + `true` + "`" + ` and ` + "`" + `false` + "`" + `.`,
				},
				resource.Attribute{
					Name:        "value_specs",
					Description: `(Optional) Map of additional options.`,
				},
				resource.Attribute{
					Name:        "tags",
					Description: `(Optional) A set of string tags for the port.`,
				},
				resource.Attribute{
					Name:        "binding",
					Description: `(Optional) The port binding allows to specify binding information for the port. The structure is described below.`,
				},
				resource.Attribute{
					Name:        "dns_name",
					Description: `(Optional) The port DNS name. Available, when Neutron DNS extension is enabled.`,
				},
				resource.Attribute{
					Name:        "qos_policy_id",
					Description: `(Optional) Reference to the associated QoS policy. The ` + "`" + `fixed_ip` + "`" + ` block supports:`,
				},
				resource.Attribute{
					Name:        "subnet_id",
					Description: `(Optional) Subnet in which to allocate IP address for this port.`,
				},
				resource.Attribute{
					Name:        "ip_address",
					Description: `(Optional) IP address desired in the subnet for this port. If you don't specify ` + "`" + `ip_address` + "`" + `, an available IP address from the specified subnet will be allocated to this port. This field will not be populated if it is left blank or omitted. To retrieve the assigned IP address, use the ` + "`" + `all_fixed_ips` + "`" + ` attribute. The ` + "`" + `allowed_address_pairs` + "`" + ` block supports:`,
				},
				resource.Attribute{
					Name:        "ip_address",
					Description: `(Required) The additional IP address.`,
				},
				resource.Attribute{
					Name:        "mac_address",
					Description: `(Optional) The additional MAC address. The ` + "`" + `extra_dhcp_option` + "`" + ` block supports:`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Required) Name of the DHCP option.`,
				},
				resource.Attribute{
					Name:        "value",
					Description: `(Required) Value of the DHCP option.`,
				},
				resource.Attribute{
					Name:        "ip_version",
					Description: `(Optional) IP protocol version. Defaults to 4. The ` + "`" + `binding` + "`" + ` block supports:`,
				},
				resource.Attribute{
					Name:        "host_id",
					Description: `(Optional) The ID of the host to allocate port on.`,
				},
				resource.Attribute{
					Name:        "profile",
					Description: `(Optional) Custom data to be passed as ` + "`" + `binding:profile` + "`" + `. Data must be passed as JSON.`,
				},
				resource.Attribute{
					Name:        "vnic_type",
					Description: `(Optional) VNIC type for the port. Can either be ` + "`" + `direct` + "`" + `, ` + "`" + `direct-physical` + "`" + `, ` + "`" + `macvtap` + "`" + `, ` + "`" + `normal` + "`" + `, ` + "`" + `baremetal` + "`" + ` or ` + "`" + `virtio-forwarder` + "`" + `. Default value is ` + "`" + `normal` + "`" + `. It can be updated on unbound ports only.`,
				},
				resource.Attribute{
					Name:        "vif_details",
					Description: `(Computed) A map of JSON strings containing additional details for this specific binding.`,
				},
				resource.Attribute{
					Name:        "vif_type",
					Description: `(Computed) The VNIC type of the port binding. ## Attributes Reference The following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "admin_state_up",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "mac_address",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "tenant_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "device_owner",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "security_group_ids",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "device_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "fixed_ip",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "all_fixed_ips",
					Description: `The collection of Fixed IP addresses on the port in the order returned by the Network v2 API.`,
				},
				resource.Attribute{
					Name:        "all_security_group_ids",
					Description: `The collection of Security Group IDs on the port which have been explicitly and implicitly added.`,
				},
				resource.Attribute{
					Name:        "extra_dhcp_option",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "tags",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "all_tags",
					Description: `The collection of tags assigned on the port, which have been explicitly and implicitly added.`,
				},
				resource.Attribute{
					Name:        "binding",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "dns_name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "dns_assignment",
					Description: `The list of maps representing port DNS assignments.`,
				},
				resource.Attribute{
					Name:        "qos_policy_id",
					Description: `See Argument Reference above. ## Import Ports can be imported using the ` + "`" + `id` + "`" + `, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_networking_port_v2.port_1 eae26a3e-1c33-4cc1-9c31-0cd729c438a1 ` + "`" + `` + "`" + `` + "`" + ` ## Notes ### Ports and Instances There are some notes to consider when connecting Instances to networks using Ports. Please see the ` + "`" + `openstack_compute_instance_v2` + "`" + ` documentation for further documentation.`,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "admin_state_up",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "mac_address",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "tenant_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "device_owner",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "security_group_ids",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "device_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "fixed_ip",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "all_fixed_ips",
					Description: `The collection of Fixed IP addresses on the port in the order returned by the Network v2 API.`,
				},
				resource.Attribute{
					Name:        "all_security_group_ids",
					Description: `The collection of Security Group IDs on the port which have been explicitly and implicitly added.`,
				},
				resource.Attribute{
					Name:        "extra_dhcp_option",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "tags",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "all_tags",
					Description: `The collection of tags assigned on the port, which have been explicitly and implicitly added.`,
				},
				resource.Attribute{
					Name:        "binding",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "dns_name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "dns_assignment",
					Description: `The list of maps representing port DNS assignments.`,
				},
				resource.Attribute{
					Name:        "qos_policy_id",
					Description: `See Argument Reference above. ## Import Ports can be imported using the ` + "`" + `id` + "`" + `, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_networking_port_v2.port_1 eae26a3e-1c33-4cc1-9c31-0cd729c438a1 ` + "`" + `` + "`" + `` + "`" + ` ## Notes ### Ports and Instances There are some notes to consider when connecting Instances to networks using Ports. Please see the ` + "`" + `openstack_compute_instance_v2` + "`" + ` documentation for further documentation.`,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_networking_portforwarding_v2",
			Category:         "Networking / Neutron",
			ShortDescription: `Manages a V2 port forwarding resource within OpenStack.`,
			Description:      ``,
			Keywords: []string{
				"networking",
				"neutron",
				"portforwarding",
				"v2",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V2 networking client. A networking client is needed to create a port forwarding. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used. Changing this creates a new port forwarding.`,
				},
				resource.Attribute{
					Name:        "floatingip_id",
					Description: `The ID of the Neutron floating IP address. Changing this creates a new port forwarding.`,
				},
				resource.Attribute{
					Name:        "internal_port_id",
					Description: `The ID of the Neutron port associated with the port forwarding. Changing this updates the ` + "`" + `internal_port_id` + "`" + ` of an existing port forwarding.`,
				},
				resource.Attribute{
					Name:        "internal_ip_address",
					Description: `The fixed IPv4 address of the Neutron port associated with the port forwarding. Changing this updates the ` + "`" + `internal_ip_address` + "`" + ` of an existing port forwarding.`,
				},
				resource.Attribute{
					Name:        "internal_port",
					Description: `The TCP/UDP/other protocol port number of the Neutron port fixed IP address associated to the port forwarding. Changing this updates the ` + "`" + `internal_port` + "`" + ` of an existing port forwarding.`,
				},
				resource.Attribute{
					Name:        "external_port",
					Description: `The TCP/UDP/other protocol port number of the port forwarding. Changing this updates the ` + "`" + `external_port` + "`" + ` of an existing port forwarding.`,
				},
				resource.Attribute{
					Name:        "protocol",
					Description: `The IP protocol used in the port forwarding. Changing this updates the ` + "`" + `protocol` + "`" + ` of an existing port forwarding.`,
				},
				resource.Attribute{
					Name:        "tenant_id",
					Description: `(Optional) The owner of the port forwarding. Required if admin wants to create a port forwarding for another tenant. Changing this creates a new port forwarding.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `(Optional) A text describing the port forwarding. Changing this updates the ` + "`" + `description` + "`" + ` of an existing port forwarding. ## Attributes Reference The following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "id",
					Description: `The ID of the floating IP port forwarding.`,
				},
				resource.Attribute{
					Name:        "floatingip_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "internal_port_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "internal_ip_address",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "internal_port",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "external_port",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "protocol",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `See Argument Reference above.`,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "id",
					Description: `The ID of the floating IP port forwarding.`,
				},
				resource.Attribute{
					Name:        "floatingip_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "internal_port_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "internal_ip_address",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "internal_port",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "external_port",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "protocol",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `See Argument Reference above.`,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_networking_qos_bandwidth_limit_rule_v2",
			Category:         "Networking / Neutron",
			ShortDescription: `Manages a V2 Neutron QoS bandwidth limit rule resource within OpenStack.`,
			Description:      ``,
			Keywords: []string{
				"networking",
				"neutron",
				"qos",
				"bandwidth",
				"limit",
				"rule",
				"v2",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V2 Networking client. A Networking client is needed to create a Neutron QoS bandwidth limit rule. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used. Changing this creates a new QoS bandwidth limit rule.`,
				},
				resource.Attribute{
					Name:        "qos_policy_id",
					Description: `(Required) The QoS policy reference. Changing this creates a new QoS bandwidth limit rule.`,
				},
				resource.Attribute{
					Name:        "max_kbps",
					Description: `(Required) The maximum kilobits per second of a QoS bandwidth limit rule. Changing this updates the maximum kilobits per second of the existing QoS bandwidth limit rule.`,
				},
				resource.Attribute{
					Name:        "max_burst_kbps",
					Description: `(Optional) The maximum burst size in kilobits of a QoS bandwidth limit rule. Changing this updates the maximum burst size in kilobits of the existing QoS bandwidth limit rule.`,
				},
				resource.Attribute{
					Name:        "direction",
					Description: `(Optional) The direction of traffic. Defaults to "egress". Changing this updates the direction of the existing QoS bandwidth limit rule. ## Attributes Reference The following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "qos_policy_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "max_kbps",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "max_burst_kbps",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "direction",
					Description: `See Argument Reference above. ## Import QoS bandwidth limit rules can be imported using the ` + "`" + `qos_policy_id/bandwidth_limit_rule` + "`" + ` format, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_networking_qos_bandwidth_limit_rule_v2.bw_limit_rule_1 d6ae28ce-fcb5-4180-aa62-d260a27e09ae/46dfb556-b92f-48ce-94c5-9a9e2140de94 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "qos_policy_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "max_kbps",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "max_burst_kbps",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "direction",
					Description: `See Argument Reference above. ## Import QoS bandwidth limit rules can be imported using the ` + "`" + `qos_policy_id/bandwidth_limit_rule` + "`" + ` format, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_networking_qos_bandwidth_limit_rule_v2.bw_limit_rule_1 d6ae28ce-fcb5-4180-aa62-d260a27e09ae/46dfb556-b92f-48ce-94c5-9a9e2140de94 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_networking_qos_dscp_marking_rule_v2",
			Category:         "Networking / Neutron",
			ShortDescription: `Manages a V2 Neutron QoS DSCP marking rule resource within OpenStack.`,
			Description:      ``,
			Keywords: []string{
				"networking",
				"neutron",
				"qos",
				"dscp",
				"marking",
				"rule",
				"v2",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V2 Networking client. A Networking client is needed to create a Neutron QoS DSCP marking rule. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used. Changing this creates a new QoS DSCP marking rule.`,
				},
				resource.Attribute{
					Name:        "qos_policy_id",
					Description: `(Required) The QoS policy reference. Changing this creates a new QoS DSCP marking rule.`,
				},
				resource.Attribute{
					Name:        "dscp_mark",
					Description: `(Required) The value of DSCP mark. Changing this updates the DSCP mark value existing QoS DSCP marking rule. ## Attributes Reference The following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "qos_policy_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "dscp_mark",
					Description: `See Argument Reference above. ## Import QoS DSCP marking rules can be imported using the ` + "`" + `qos_policy_id/dscp_marking_rule_id` + "`" + ` format, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_networking_qos_dscp_marking_rule_v2.dscp_marking_rule_1 d6ae28ce-fcb5-4180-aa62-d260a27e09ae/46dfb556-b92f-48ce-94c5-9a9e2140de94 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "qos_policy_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "dscp_mark",
					Description: `See Argument Reference above. ## Import QoS DSCP marking rules can be imported using the ` + "`" + `qos_policy_id/dscp_marking_rule_id` + "`" + ` format, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_networking_qos_dscp_marking_rule_v2.dscp_marking_rule_1 d6ae28ce-fcb5-4180-aa62-d260a27e09ae/46dfb556-b92f-48ce-94c5-9a9e2140de94 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_networking_qos_minimum_bandwidth_rule_v2",
			Category:         "Networking / Neutron",
			ShortDescription: `Manages a V2 Neutron QoS minimum bandwidth rule resource within OpenStack.`,
			Description:      ``,
			Keywords: []string{
				"networking",
				"neutron",
				"qos",
				"minimum",
				"bandwidth",
				"rule",
				"v2",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V2 Networking client. A Networking client is needed to create a Neutron QoS minimum bandwidth rule. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used. Changing this creates a new QoS minimum bandwidth rule.`,
				},
				resource.Attribute{
					Name:        "qos_policy_id",
					Description: `(Required) The QoS policy reference. Changing this creates a new QoS minimum bandwidth rule.`,
				},
				resource.Attribute{
					Name:        "min_kbps",
					Description: `(Required) The minimum kilobits per second. Changing this updates the min kbps value of the existing QoS minimum bandwidth rule.`,
				},
				resource.Attribute{
					Name:        "direction",
					Description: `(Optional) The direction of traffic. Defaults to "egress". Changing this updates the direction of the existing QoS minimum bandwidth rule. ## Attributes Reference The following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "qos_policy_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "min_kbps",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "direction",
					Description: `See Argument Reference above. ## Import QoS minimum bandwidth rules can be imported using the ` + "`" + `qos_policy_id/minimum_bandwidth_rule_id` + "`" + ` format, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_networking_qos_minimum_bandwidth_rule_v2.minimum_bandwidth_rule_1 d6ae28ce-fcb5-4180-aa62-d260a27e09ae/46dfb556-b92f-48ce-94c5-9a9e2140de94 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "qos_policy_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "min_kbps",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "direction",
					Description: `See Argument Reference above. ## Import QoS minimum bandwidth rules can be imported using the ` + "`" + `qos_policy_id/minimum_bandwidth_rule_id` + "`" + ` format, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_networking_qos_minimum_bandwidth_rule_v2.minimum_bandwidth_rule_1 d6ae28ce-fcb5-4180-aa62-d260a27e09ae/46dfb556-b92f-48ce-94c5-9a9e2140de94 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_networking_qos_policy_v2",
			Category:         "Networking / Neutron",
			ShortDescription: `Manages a V2 Neutron QoS policy resource within OpenStack.`,
			Description:      ``,
			Keywords: []string{
				"networking",
				"neutron",
				"qos",
				"policy",
				"v2",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V2 Networking client. A Networking client is needed to create a Neutron Qos policy. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used. Changing this creates a new QoS policy.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Required) The name of the QoS policy. Changing this updates the name of the existing QoS policy.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `(Optional) The owner of the QoS policy. Required if admin wants to create a QoS policy for another project. Changing this creates a new QoS policy.`,
				},
				resource.Attribute{
					Name:        "shared",
					Description: `(Optional) Indicates whether this QoS policy is shared across all projects. Changing this updates the shared status of the existing QoS policy.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `(Optional) The human-readable description for the QoS policy. Changing this updates the description of the existing QoS policy.`,
				},
				resource.Attribute{
					Name:        "is_default",
					Description: `(Optional) Indicates whether the QoS policy is default QoS policy or not. Changing this updates the default status of the existing QoS policy.`,
				},
				resource.Attribute{
					Name:        "value_specs",
					Description: `(Optional) Map of additional options.`,
				},
				resource.Attribute{
					Name:        "tags",
					Description: `(Optional) A set of string tags for the QoS policy. ## Attributes Reference The following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "created_at",
					Description: `The time at which QoS policy was created.`,
				},
				resource.Attribute{
					Name:        "updated_at",
					Description: `The time at which QoS policy was created.`,
				},
				resource.Attribute{
					Name:        "shared",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "is_default",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "revision_number",
					Description: `The revision number of the QoS policy.`,
				},
				resource.Attribute{
					Name:        "value_specs",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "tags",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "all_tags",
					Description: `The collection of tags assigned on the QoS policy, which have been explicitly and implicitly added. ## Import QoS Policies can be imported using the ` + "`" + `id` + "`" + `, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_networking_qos_policy_v2.qos_policy_1 d6ae28ce-fcb5-4180-aa62-d260a27e09ae ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "created_at",
					Description: `The time at which QoS policy was created.`,
				},
				resource.Attribute{
					Name:        "updated_at",
					Description: `The time at which QoS policy was created.`,
				},
				resource.Attribute{
					Name:        "shared",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "is_default",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "revision_number",
					Description: `The revision number of the QoS policy.`,
				},
				resource.Attribute{
					Name:        "value_specs",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "tags",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "all_tags",
					Description: `The collection of tags assigned on the QoS policy, which have been explicitly and implicitly added. ## Import QoS Policies can be imported using the ` + "`" + `id` + "`" + `, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_networking_qos_policy_v2.qos_policy_1 d6ae28ce-fcb5-4180-aa62-d260a27e09ae ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_networking_quota_v2",
			Category:         "Networking / Neutron",
			ShortDescription: `Manages a V2 networking quota resource within OpenStack.`,
			Description:      ``,
			Keywords: []string{
				"networking",
				"neutron",
				"quota",
				"v2",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to create the quota. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used. Changing this creates new quota.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `(Required) ID of the project to manage quota. Changing this creates new quota.`,
				},
				resource.Attribute{
					Name:        "floatingip",
					Description: `(Optional) Quota value for floating IPs. Changing this updates the existing quota.`,
				},
				resource.Attribute{
					Name:        "network",
					Description: `(Optional) Quota value for networks. Changing this updates the existing quota.`,
				},
				resource.Attribute{
					Name:        "port",
					Description: `(Optional) Quota value for ports. Changing this updates the existing quota.`,
				},
				resource.Attribute{
					Name:        "rbac_policy",
					Description: `(Optional) Quota value for RBAC policies. Changing this updates the existing quota.`,
				},
				resource.Attribute{
					Name:        "router",
					Description: `(Optional) Quota value for routers. Changing this updates the existing quota.`,
				},
				resource.Attribute{
					Name:        "security_group",
					Description: `(Optional) Quota value for security groups. Changing this updates the existing quota.`,
				},
				resource.Attribute{
					Name:        "security_group_rule",
					Description: `(Optional) Quota value for security group rules. Changing this updates the existing quota.`,
				},
				resource.Attribute{
					Name:        "subnet",
					Description: `(Optional) Quota value for subnets. Changing this updates the existing quota.`,
				},
				resource.Attribute{
					Name:        "subnetpool",
					Description: `(Optional) Quota value for subnetpools. Changing this updates the existing quota. ## Attributes Reference The following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "floatingip",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "network",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "port",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "rbac_policy",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "router",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "security_group",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "security_group_rule",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "subnet",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "subnetpool",
					Description: `See Argument Reference above. ## Import Quotas can be imported using the ` + "`" + `project_id/region_name` + "`" + `, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_networking_quota_v2.quota_1 2a0f2240-c5e6-41de-896d-e80d97428d6b/region_1 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "floatingip",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "network",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "port",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "rbac_policy",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "router",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "security_group",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "security_group_rule",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "subnet",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "subnetpool",
					Description: `See Argument Reference above. ## Import Quotas can be imported using the ` + "`" + `project_id/region_name` + "`" + `, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_networking_quota_v2.quota_1 2a0f2240-c5e6-41de-896d-e80d97428d6b/region_1 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_networking_rbac_policy_v2",
			Category:         "Networking / Neutron",
			ShortDescription: `Creates an RBAC policy for an OpenStack V2 resource.`,
			Description:      ``,
			Keywords: []string{
				"networking",
				"neutron",
				"rbac",
				"policy",
				"v2",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V2 networking client. A networking client is needed to configure a routing entry on a subnet. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used. Changing this creates a new routing entry.`,
				},
				resource.Attribute{
					Name:        "action",
					Description: `(Required) Action for the RBAC policy. Can either be ` + "`" + `access_as_external` + "`" + ` or ` + "`" + `access_as_shared` + "`" + `.`,
				},
				resource.Attribute{
					Name:        "object_id",
					Description: `(Required) The ID of the ` + "`" + `object_type` + "`" + ` resource. An ` + "`" + `object_type` + "`" + ` of ` + "`" + `network` + "`" + ` returns a network ID and an ` + "`" + `object_type` + "`" + ` of ` + "`" + `qos_policy` + "`" + ` returns a QoS ID.`,
				},
				resource.Attribute{
					Name:        "object_type",
					Description: `(Required) The type of the object that the RBAC policy affects. Can be one of the following: ` + "`" + `address_scope` + "`" + `, ` + "`" + `address_group` + "`" + `, ` + "`" + `network` + "`" + `, ` + "`" + `qos_policy` + "`" + `, ` + "`" + `security_group` + "`" + `, ` + "`" + `subnetpool` + "`" + ` or ` + "`" + `bgpvpn` + "`" + `.`,
				},
				resource.Attribute{
					Name:        "target_tenant",
					Description: `(Required) The ID of the tenant to which the RBAC policy will be enforced. ## Attributes Reference The following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "action",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "object_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "object_type",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "target_tenant",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "tenant_id",
					Description: `The owner of the RBAC policy. ## Notes ## Import RBAC policies can be imported using the ` + "`" + `id` + "`" + `, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_networking_rbac_policy_v2.rbac_policy_1 eae26a3e-1c33-4cc1-9c31-0cd729c438a1 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "action",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "object_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "object_type",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "target_tenant",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "tenant_id",
					Description: `The owner of the RBAC policy. ## Notes ## Import RBAC policies can be imported using the ` + "`" + `id` + "`" + `, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_networking_rbac_policy_v2.rbac_policy_1 eae26a3e-1c33-4cc1-9c31-0cd729c438a1 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_networking_router_interface_v2",
			Category:         "Networking / Neutron",
			ShortDescription: `Manages a V2 router interface resource within OpenStack.`,
			Description:      ``,
			Icon:             "router-gray.svg",
			Keywords: []string{
				"networking",
				"neutron",
				"router",
				"interface",
				"v2",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V2 networking client. A networking client is needed to create a router. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used. Changing this creates a new router interface.`,
				},
				resource.Attribute{
					Name:        "router_id",
					Description: `(Required) ID of the router this interface belongs to. Changing this creates a new router interface.`,
				},
				resource.Attribute{
					Name:        "subnet_id",
					Description: `ID of the subnet this interface connects to. Changing this creates a new router interface.`,
				},
				resource.Attribute{
					Name:        "port_id",
					Description: `ID of the port this interface connects to. Changing this creates a new router interface.`,
				},
				resource.Attribute{
					Name:        "force_destroy",
					Description: `A boolean indicating whether the routes from the corresponding router ID should be deleted so that the router interface can be destroyed without any errors. The default value is ` + "`" + `false` + "`" + `. ## Attributes Reference The following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "router_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "subnet_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "port_id",
					Description: `See Argument Reference above. ## Import Router Interfaces can be imported using the port ` + "`" + `id` + "`" + `, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ openstack port list --router <router name or id> $ terraform import openstack_networking_router_interface_v2.int_1 port_id ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "router_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "subnet_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "port_id",
					Description: `See Argument Reference above. ## Import Router Interfaces can be imported using the port ` + "`" + `id` + "`" + `, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ openstack port list --router <router name or id> $ terraform import openstack_networking_router_interface_v2.int_1 port_id ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_networking_router_route_v2",
			Category:         "Networking / Neutron",
			ShortDescription: `Creates a routing entry on a OpenStack V2 router.`,
			Description:      ``,
			Icon:             "router-gray.svg",
			Keywords: []string{
				"networking",
				"neutron",
				"router",
				"route",
				"v2",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V2 networking client. A networking client is needed to configure a routing entry on a router. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used. Changing this creates a new routing entry.`,
				},
				resource.Attribute{
					Name:        "router_id",
					Description: `(Required) ID of the router this routing entry belongs to. Changing this creates a new routing entry.`,
				},
				resource.Attribute{
					Name:        "destination_cidr",
					Description: `(Required) CIDR block to match on the packet’s destination IP. Changing this creates a new routing entry.`,
				},
				resource.Attribute{
					Name:        "next_hop",
					Description: `(Required) IP address of the next hop gateway. Changing this creates a new routing entry. ## Attributes Reference The following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "router_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "destination_cidr",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "next_hop",
					Description: `See Argument Reference above. ## Notes The ` + "`" + `next_hop` + "`" + ` IP address must be directly reachable from the router at the ` + "`" + `` + "`" + `openstack_networking_router_route_v2` + "`" + `` + "`" + ` resource creation time. You can ensure that by explicitly specifying a dependency on the ` + "`" + `` + "`" + `openstack_networking_router_interface_v2` + "`" + `` + "`" + ` resource that connects the next hop to the router, as in the example above. ## Import Routing entries can be imported using a combined ID using the following format: ` + "`" + `` + "`" + `<router_id>-route-<destination_cidr>-<next_hop>` + "`" + `` + "`" + ` ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_networking_router_route_v2.router_route_1 686fe248-386c-4f70-9f6c-281607dad079-route-10.0.1.0/24-192.168.199.25 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "router_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "destination_cidr",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "next_hop",
					Description: `See Argument Reference above. ## Notes The ` + "`" + `next_hop` + "`" + ` IP address must be directly reachable from the router at the ` + "`" + `` + "`" + `openstack_networking_router_route_v2` + "`" + `` + "`" + ` resource creation time. You can ensure that by explicitly specifying a dependency on the ` + "`" + `` + "`" + `openstack_networking_router_interface_v2` + "`" + `` + "`" + ` resource that connects the next hop to the router, as in the example above. ## Import Routing entries can be imported using a combined ID using the following format: ` + "`" + `` + "`" + `<router_id>-route-<destination_cidr>-<next_hop>` + "`" + `` + "`" + ` ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_networking_router_route_v2.router_route_1 686fe248-386c-4f70-9f6c-281607dad079-route-10.0.1.0/24-192.168.199.25 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_networking_router_routes_v2",
			Category:         "Networking / Neutron",
			ShortDescription: `Creates routing entries on a OpenStack V2 router.`,
			Description:      ``,
			Keywords: []string{
				"networking",
				"neutron",
				"router",
				"routes",
				"v2",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V2 networking client. A networking client is needed to configure routing entres on a router. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used. Changing this creates new routing entries.`,
				},
				resource.Attribute{
					Name:        "router_id",
					Description: `(Required) ID of the router these routing entries belong to. Changing this creates new routing entries.`,
				},
				resource.Attribute{
					Name:        "routes",
					Description: `(Optional) A set of routing entries to add to the router. The ` + "`" + `routes` + "`" + ` block supports the following arguments:`,
				},
				resource.Attribute{
					Name:        "destination_cidr",
					Description: `(Required) CIDR block to match on the packet’s destination IP.`,
				},
				resource.Attribute{
					Name:        "next_hop",
					Description: `(Required) IP address of the next hop gateway. ## Attributes Reference The following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "router_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "routes",
					Description: `See Argument Reference above. ## Notes The ` + "`" + `next_hop` + "`" + ` IP address must be directly reachable from the router at the ` + "`" + `` + "`" + `openstack_networking_router_routes_v2` + "`" + `` + "`" + ` resource creation time. You can ensure that by explicitly specifying a dependency on the ` + "`" + `` + "`" + `openstack_networking_router_interface_v2` + "`" + `` + "`" + ` resource that connects the next hop to the router, as in the example above. ## Import Routing entries can be imported using a router ` + "`" + `id` + "`" + `: ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_networking_router_routes_v2.router_routes_1 686fe248-386c-4f70-9f6c-281607dad079 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "router_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "routes",
					Description: `See Argument Reference above. ## Notes The ` + "`" + `next_hop` + "`" + ` IP address must be directly reachable from the router at the ` + "`" + `` + "`" + `openstack_networking_router_routes_v2` + "`" + `` + "`" + ` resource creation time. You can ensure that by explicitly specifying a dependency on the ` + "`" + `` + "`" + `openstack_networking_router_interface_v2` + "`" + `` + "`" + ` resource that connects the next hop to the router, as in the example above. ## Import Routing entries can be imported using a router ` + "`" + `id` + "`" + `: ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_networking_router_routes_v2.router_routes_1 686fe248-386c-4f70-9f6c-281607dad079 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_networking_router_v2",
			Category:         "Networking / Neutron",
			ShortDescription: `Manages a V2 router resource within OpenStack.`,
			Description:      ``,
			Icon:             "router-gray.svg",
			Keywords: []string{
				"networking",
				"neutron",
				"router",
				"v2",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V2 networking client. A networking client is needed to create a router. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used. Changing this creates a new router.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Optional) A unique name for the router. Changing this updates the ` + "`" + `name` + "`" + ` of an existing router.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `(Optional) Human-readable description for the router.`,
				},
				resource.Attribute{
					Name:        "admin_state_up",
					Description: `(Optional) Administrative up/down status for the router (must be "true" or "false" if provided). Changing this updates the ` + "`" + `admin_state_up` + "`" + ` of an existing router.`,
				},
				resource.Attribute{
					Name:        "distributed",
					Description: `(Optional) Indicates whether or not to create a distributed router. The default policy setting in Neutron restricts usage of this property to administrative users only.`,
				},
				resource.Attribute{
					Name:        "external_network_id",
					Description: `(Optional) The network UUID of an external gateway for the router. A router with an external gateway is required if any compute instances or load balancers will be using floating IPs. Changing this updates the external gateway of the router.`,
				},
				resource.Attribute{
					Name:        "external_qos_policy_id",
					Description: `(Optional) The QoS policy UUID that will be applied on the external gateway for the router. Changing this updates the external gateway of the router.`,
				},
				resource.Attribute{
					Name:        "enable_snat",
					Description: `(Optional) Enable Source NAT for the router. Valid values are "true" or "false". An ` + "`" + `external_network_id` + "`" + ` has to be set in order to set this property. Changing this updates the ` + "`" + `enable_snat` + "`" + ` of the router. Setting this value`,
				},
				resource.Attribute{
					Name:        "external_fixed_ip",
					Description: `(Optional) An external fixed IP for the router. This can be repeated. The structure is described below. An ` + "`" + `external_network_id` + "`" + ` has to be set in order to set this property. Changing this updates the external fixed IPs of the router.`,
				},
				resource.Attribute{
					Name:        "external_subnet_ids",
					Description: `(Optional) A list of external subnet IDs to try over each to obtain a fixed IP for the router. If a subnet ID in a list has exhausted floating IP pool, the next subnet ID will be tried. This argument is used only during the router creation and allows to set only one external fixed IP. Conflicts with an ` + "`" + `external_fixed_ip` + "`" + ` argument.`,
				},
				resource.Attribute{
					Name:        "tenant_id",
					Description: `(Optional) The owner of the floating IP. Required if admin wants to create a router for another tenant. Changing this creates a new router.`,
				},
				resource.Attribute{
					Name:        "value_specs",
					Description: `(Optional) Map of additional driver-specific options.`,
				},
				resource.Attribute{
					Name:        "tags",
					Description: `(Optional) A set of string tags for the router.`,
				},
				resource.Attribute{
					Name:        "vendor_options",
					Description: `(Optional) Map of additional vendor-specific options. Supported options are described below.`,
				},
				resource.Attribute{
					Name:        "availability_zone_hints",
					Description: `(Optional) An availability zone is used to make network resources highly available. Used for resources with high availability so that they are scheduled on different availability zones. Changing this creates a new router. The ` + "`" + `external_fixed_ip` + "`" + ` block supports:`,
				},
				resource.Attribute{
					Name:        "subnet_id",
					Description: `(Optional) Subnet in which the fixed IP belongs to.`,
				},
				resource.Attribute{
					Name:        "ip_address",
					Description: `(Optional) The IP address to set on the router. The ` + "`" + `vendor_options` + "`" + ` block supports:`,
				},
				resource.Attribute{
					Name:        "set_router_gateway_after_create",
					Description: `(Optional) Boolean to control whether the Router gateway is assigned during creation or updated after creation. ## Attributes Reference The following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "id",
					Description: `ID of the router.`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "admin_state_up",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "external_network_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "external_qos_policy_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "enable_snat",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "external_fixed_ip",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "tenant_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "value_specs",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "availability_zone_hints",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "tags",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "all_tags",
					Description: `The collection of tags assigned on the router, which have been explicitly and implicitly added. ## Import Routers can be imported using the ` + "`" + `id` + "`" + `, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_networking_router_v2.router_1 014395cd-89fc-4c9b-96b7-13d1ee79dad2 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "id",
					Description: `ID of the router.`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "admin_state_up",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "external_network_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "external_qos_policy_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "enable_snat",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "external_fixed_ip",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "tenant_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "value_specs",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "availability_zone_hints",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "tags",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "all_tags",
					Description: `The collection of tags assigned on the router, which have been explicitly and implicitly added. ## Import Routers can be imported using the ` + "`" + `id` + "`" + `, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_networking_router_v2.router_1 014395cd-89fc-4c9b-96b7-13d1ee79dad2 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_networking_secgroup_rule_v2",
			Category:         "Networking / Neutron",
			ShortDescription: `Manages a V2 Neutron security group rule resource within OpenStack.`,
			Description:      ``,
			Keywords: []string{
				"networking",
				"neutron",
				"secgroup",
				"rule",
				"v2",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V2 networking client. A networking client is needed to create a port. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used. Changing this creates a new security group rule.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `(Optional) A description of the rule. Changing this creates a new security group rule.`,
				},
				resource.Attribute{
					Name:        "direction",
					Description: `(Required) The direction of the rule, valid values are __ingress__ or __egress__. Changing this creates a new security group rule.`,
				},
				resource.Attribute{
					Name:        "ethertype",
					Description: `(Required) The layer 3 protocol type, valid values are __IPv4__ or __IPv6__. Changing this creates a new security group rule.`,
				},
				resource.Attribute{
					Name:        "protocol",
					Description: `(Optional) The layer 4 protocol type, valid values are following. Changing this creates a new security group rule. This is required if you want to specify a port range.`,
				},
				resource.Attribute{
					Name:        "port_range_min",
					Description: `(Optional) The lower part of the allowed port range, valid integer value needs to be between 1 and 65535. Changing this creates a new security group rule.`,
				},
				resource.Attribute{
					Name:        "port_range_max",
					Description: `(Optional) The higher part of the allowed port range, valid integer value needs to be between 1 and 65535. Changing this creates a new security group rule.`,
				},
				resource.Attribute{
					Name:        "remote_ip_prefix",
					Description: `(Optional) The remote CIDR, the value needs to be a valid CIDR (i.e. 192.168.0.0/16). Changing this creates a new security group rule.`,
				},
				resource.Attribute{
					Name:        "remote_group_id",
					Description: `(Optional) The remote group id, the value needs to be an Openstack ID of a security group in the same tenant. Changing this creates a new security group rule.`,
				},
				resource.Attribute{
					Name:        "remote_address_group_id",
					Description: `(Optional) The remote address group id, the value needs to be an OpenStack ID of an address group in the same tenant. Changing this creates a new security group rule. This argument is mutually exclusive with ` + "`" + `remote_ip_prefix` + "`" + ` and ` + "`" + `remote_group_id` + "`" + `.`,
				},
				resource.Attribute{
					Name:        "security_group_id",
					Description: `(Required) The security group id the rule should belong to, the value needs to be an Openstack ID of a security group in the same tenant. Changing this creates a new security group rule.`,
				},
				resource.Attribute{
					Name:        "tenant_id",
					Description: `(Optional) The owner of the security group. Required if admin wants to create a port for another tenant. Changing this creates a new security group rule. ## Attributes Reference The following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "direction",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "ethertype",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "protocol",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "port_range_min",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "port_range_max",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "remote_ip_prefix",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "remote_group_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "remote_address_group_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "security_group_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "tenant_id",
					Description: `See Argument Reference above. ## Import Security Group Rules can be imported using the ` + "`" + `id` + "`" + `, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_networking_secgroup_rule_v2.secgroup_rule_1 aeb68ee3-6e9d-4256-955c-9584a6212745 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "direction",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "ethertype",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "protocol",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "port_range_min",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "port_range_max",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "remote_ip_prefix",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "remote_group_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "remote_address_group_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "security_group_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "tenant_id",
					Description: `See Argument Reference above. ## Import Security Group Rules can be imported using the ` + "`" + `id` + "`" + `, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_networking_secgroup_rule_v2.secgroup_rule_1 aeb68ee3-6e9d-4256-955c-9584a6212745 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_networking_secgroup_v2",
			Category:         "Networking / Neutron",
			ShortDescription: `Manages a V2 Neutron security group resource within OpenStack.`,
			Description:      ``,
			Keywords: []string{
				"networking",
				"neutron",
				"secgroup",
				"v2",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V2 networking client. A networking client is needed to create a port. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used. Changing this creates a new security group.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Required) A unique name for the security group.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `(Optional) A unique name for the security group.`,
				},
				resource.Attribute{
					Name:        "tenant_id",
					Description: `(Optional) The owner of the security group. Required if admin wants to create a port for another tenant. Changing this creates a new security group.`,
				},
				resource.Attribute{
					Name:        "delete_default_rules",
					Description: `(Optional) Whether or not to delete the default egress security rules. This is ` + "`" + `false` + "`" + ` by default. See the below note for more information.`,
				},
				resource.Attribute{
					Name:        "stateful",
					Description: `(Optional) Indicates if the security group is stateful or stateless. Update of the stateful argument is allowed when there is no port associated with the security group. Available only in OpenStack environments with the ` + "`" + `stateful-security-group` + "`" + ` extension. Defaults to true.`,
				},
				resource.Attribute{
					Name:        "tags",
					Description: `(Optional) A set of string tags for the security group. ## Attributes Reference The following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "tenant_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "tags",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "all_tags",
					Description: `The collection of tags assigned on the security group, which have been explicitly and implicitly added. ## Default Security Group Rules In most cases, OpenStack will create some egress security group rules for each new security group. These security group rules will not be managed by Terraform, so if you prefer to have`,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "tenant_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "tags",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "all_tags",
					Description: `The collection of tags assigned on the security group, which have been explicitly and implicitly added. ## Default Security Group Rules In most cases, OpenStack will create some egress security group rules for each new security group. These security group rules will not be managed by Terraform, so if you prefer to have`,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_networking_segment_v2",
			Category:         "Networking / Neutron",
			ShortDescription: `Manages a Neutron network segment resource within OpenStack.`,
			Description:      ``,
			Keywords: []string{
				"networking",
				"neutron",
				"segment",
				"v2",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V2 Networking client. A Networking client is needed to create a Neutron network. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used. Changing this creates a new segment.`,
				},
			},
			Attributes: []resource.Attribute{},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_networking_subnet_route_v2",
			Category:         "Networking / Neutron",
			ShortDescription: `Creates a routing entry on a OpenStack V2 subnet.`,
			Description:      ``,
			Icon:             "network-gray.svg",
			Keywords: []string{
				"networking",
				"neutron",
				"subnet",
				"route",
				"v2",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V2 networking client. A networking client is needed to configure a routing entry on a subnet. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used. Changing this creates a new routing entry.`,
				},
				resource.Attribute{
					Name:        "subnet_id",
					Description: `(Required) ID of the subnet this routing entry belongs to. Changing this creates a new routing entry.`,
				},
				resource.Attribute{
					Name:        "destination_cidr",
					Description: `(Required) CIDR block to match on the packet’s destination IP. Changing this creates a new routing entry.`,
				},
				resource.Attribute{
					Name:        "next_hop",
					Description: `(Required) IP address of the next hop gateway. Changing this creates a new routing entry. ## Attributes Reference The following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "subnet_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "destination_cidr",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "next_hop",
					Description: `See Argument Reference above. ## Notes ## Import Routing entries can be imported using a combined ID using the following format: ` + "`" + `` + "`" + `<subnet_id>-route-<destination_cidr>-<next_hop>` + "`" + `` + "`" + ` ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_networking_subnet_route_v2.subnet_route_1 686fe248-386c-4f70-9f6c-281607dad079-route-10.0.1.0/24-192.168.199.25 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "subnet_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "destination_cidr",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "next_hop",
					Description: `See Argument Reference above. ## Notes ## Import Routing entries can be imported using a combined ID using the following format: ` + "`" + `` + "`" + `<subnet_id>-route-<destination_cidr>-<next_hop>` + "`" + `` + "`" + ` ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_networking_subnet_route_v2.subnet_route_1 686fe248-386c-4f70-9f6c-281607dad079-route-10.0.1.0/24-192.168.199.25 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_networking_subnet_v2",
			Category:         "Networking / Neutron",
			ShortDescription: `Manages a V2 Neutron subnet resource within OpenStack.`,
			Description:      ``,
			Icon:             "network-gray.svg",
			Keywords: []string{
				"networking",
				"neutron",
				"subnet",
				"v2",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V2 Networking client. A Networking client is needed to create a Neutron subnet. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used. Changing this creates a new subnet.`,
				},
				resource.Attribute{
					Name:        "network_id",
					Description: `(Required) The UUID of the parent network. Changing this creates a new subnet.`,
				},
				resource.Attribute{
					Name:        "cidr",
					Description: `(Optional) CIDR representing IP range for this subnet, based on IP version. You can omit this option if you are creating a subnet from a subnet pool.`,
				},
				resource.Attribute{
					Name:        "prefix_length",
					Description: `(Optional) The prefix length to use when creating a subnet from a subnet pool. The default subnet pool prefix length that was defined when creating the subnet pool will be used if not provided. Changing this creates a new subnet.`,
				},
				resource.Attribute{
					Name:        "ip_version",
					Description: `(Optional) IP version, either 4 (default) or 6. Changing this creates a new subnet.`,
				},
				resource.Attribute{
					Name:        "ipv6_address_mode",
					Description: `(Optional) The IPv6 address mode. Valid values are ` + "`" + `dhcpv6-stateful` + "`" + `, ` + "`" + `dhcpv6-stateless` + "`" + `, or ` + "`" + `slaac` + "`" + `.`,
				},
				resource.Attribute{
					Name:        "ipv6_ra_mode",
					Description: `(Optional) The IPv6 Router Advertisement mode. Valid values are ` + "`" + `dhcpv6-stateful` + "`" + `, ` + "`" + `dhcpv6-stateless` + "`" + `, or ` + "`" + `slaac` + "`" + `.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Optional) The name of the subnet. Changing this updates the name of the existing subnet.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `(Optional) Human-readable description of the subnet. Changing this updates the name of the existing subnet.`,
				},
				resource.Attribute{
					Name:        "tenant_id",
					Description: `(Optional) The owner of the subnet. Required if admin wants to create a subnet for another tenant. Changing this creates a new subnet.`,
				},
				resource.Attribute{
					Name:        "allocation_pool",
					Description: `(Optional) A block declaring the start and end range of the IP addresses available for use with DHCP in this subnet. Multiple ` + "`" + `allocation_pool` + "`" + ` blocks can be declared, providing the subnet with more than one range of IP addresses to use with DHCP. However, each IP range must be from the same CIDR that the subnet is part of. The ` + "`" + `allocation_pool` + "`" + ` block is documented below.`,
				},
				resource.Attribute{
					Name:        "gateway_ip",
					Description: `(Optional) Default gateway used by devices in this subnet. Leaving this blank and not setting ` + "`" + `no_gateway` + "`" + ` will cause a default gateway of ` + "`" + `.1` + "`" + ` to be used. Changing this updates the gateway IP of the existing subnet.`,
				},
				resource.Attribute{
					Name:        "no_gateway",
					Description: `(Optional) Do not set a gateway IP on this subnet. Changing this removes or adds a default gateway IP of the existing subnet.`,
				},
				resource.Attribute{
					Name:        "enable_dhcp",
					Description: `(Optional) The administrative state of the network. Acceptable values are "true" and "false". Changing this value enables or disables the DHCP capabilities of the existing subnet. Defaults to true.`,
				},
				resource.Attribute{
					Name:        "dns_nameservers",
					Description: `(Optional) An array of DNS name server names used by hosts in this subnet. Changing this updates the DNS name servers for the existing subnet.`,
				},
				resource.Attribute{
					Name:        "dns_publish_fixed_ip",
					Description: `(Optional) Whether to publish DNS records for IPs from this subnet. Defaults is false.`,
				},
				resource.Attribute{
					Name:        "service_types",
					Description: `(Optional) An array of service types used by the subnet. Changing this updates the service types for the existing subnet.`,
				},
				resource.Attribute{
					Name:        "segment_id",
					Description: `(Optional) The segment ID of the subnet. This is used to specify which segment the subnet belongs to when using Neutron's routed provider networks. Available when neutron segment extension is enabled.`,
				},
				resource.Attribute{
					Name:        "subnetpool_id",
					Description: `(Optional) The ID of the subnetpool associated with the subnet.`,
				},
				resource.Attribute{
					Name:        "value_specs",
					Description: `(Optional) Map of additional options.`,
				},
				resource.Attribute{
					Name:        "tags",
					Description: `(Optional) A set of string tags for the subnet. The ` + "`" + `allocation_pool` + "`" + ` block supports:`,
				},
				resource.Attribute{
					Name:        "start",
					Description: `(Required) The starting address.`,
				},
				resource.Attribute{
					Name:        "end",
					Description: `(Required) The ending address. ## Attributes Reference The following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "network_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "cidr",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "ip_version",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "tenant_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "allocation_pool",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "gateway_ip",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "enable_dhcp",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "dns_nameservers",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "service_types",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "segment_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "subnetpool_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "tags",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "all_tags",
					Description: `The collection of ags assigned on the subnet, which have been explicitly and implicitly added. ## Import Subnets can be imported using the ` + "`" + `id` + "`" + `, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_networking_subnet_v2.subnet_1 da4faf16-5546-41e4-8330-4d0002b74048 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "network_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "cidr",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "ip_version",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "tenant_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "allocation_pool",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "gateway_ip",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "enable_dhcp",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "dns_nameservers",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "service_types",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "segment_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "subnetpool_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "tags",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "all_tags",
					Description: `The collection of ags assigned on the subnet, which have been explicitly and implicitly added. ## Import Subnets can be imported using the ` + "`" + `id` + "`" + `, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_networking_subnet_v2.subnet_1 da4faf16-5546-41e4-8330-4d0002b74048 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_networking_subnetpool_v2",
			Category:         "Networking / Neutron",
			ShortDescription: `Manages a V2 Neutron subnetpool resource within OpenStack.`,
			Description:      ``,
			Keywords: []string{
				"networking",
				"neutron",
				"subnetpool",
				"v2",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V2 Networking client. A Networking client is needed to create a Neutron subnetpool. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used. Changing this creates a new subnetpool.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Required) The name of the subnetpool. Changing this updates the name of the existing subnetpool.`,
				},
				resource.Attribute{
					Name:        "default_quota",
					Description: `(Optional) The per-project quota on the prefix space that can be allocated from the subnetpool for project subnets. Changing this updates the default quota of the existing subnetpool.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `(Optional) The owner of the subnetpool. Required if admin wants to create a subnetpool for another project. Changing this creates a new subnetpool.`,
				},
				resource.Attribute{
					Name:        "prefixes",
					Description: `(Required) A list of subnet prefixes to assign to the subnetpool. Neutron API merges adjacent prefixes and treats them as a single prefix. Each subnet prefix must be unique among all subnet prefixes in all subnetpools that are associated with the address scope. Changing this updates the prefixes list of the existing subnetpool.`,
				},
				resource.Attribute{
					Name:        "default_prefixlen",
					Description: `(Optional) The size of the prefix to allocate when the cidr or prefixlen attributes are omitted when you create the subnet. Defaults to the MinPrefixLen. Changing this updates the default prefixlen of the existing subnetpool.`,
				},
				resource.Attribute{
					Name:        "min_prefixlen",
					Description: `(Optional) The smallest prefix that can be allocated from a subnetpool. For IPv4 subnetpools, default is 8. For IPv6 subnetpools, default is 64. Changing this updates the min prefixlen of the existing subnetpool.`,
				},
				resource.Attribute{
					Name:        "max_prefixlen",
					Description: `(Optional) The maximum prefix size that can be allocated from the subnetpool. For IPv4 subnetpools, default is 32. For IPv6 subnetpools, default is 128. Changing this updates the max prefixlen of the existing subnetpool.`,
				},
				resource.Attribute{
					Name:        "address_scope_id",
					Description: `(Optional) The Neutron address scope to assign to the subnetpool. Changing this updates the address scope id of the existing subnetpool.`,
				},
				resource.Attribute{
					Name:        "shared",
					Description: `(Optional) Indicates whether this subnetpool is shared across all projects. Changing this updates the shared status of the existing subnetpool.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `(Optional) The human-readable description for the subnetpool. Changing this updates the description of the existing subnetpool.`,
				},
				resource.Attribute{
					Name:        "is_default",
					Description: `(Optional) Indicates whether the subnetpool is default subnetpool or not. Changing this updates the default status of the existing subnetpool.`,
				},
				resource.Attribute{
					Name:        "value_specs",
					Description: `(Optional) Map of additional options.`,
				},
				resource.Attribute{
					Name:        "tags",
					Description: `(Optional) A set of string tags for the subnetpool. ## Attributes Reference The following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "default_quota",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "created_at",
					Description: `The time at which subnetpool was created.`,
				},
				resource.Attribute{
					Name:        "updated_at",
					Description: `The time at which subnetpool was created.`,
				},
				resource.Attribute{
					Name:        "prefixes",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "default_prefixlen",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "min_prefixlen",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "max_prefixlen",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "address_scope_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "ip_version",
					Description: `The IP protocol version.`,
				},
				resource.Attribute{
					Name:        "shared",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "is_default",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "revision_number",
					Description: `The revision number of the subnetpool.`,
				},
				resource.Attribute{
					Name:        "value_specs",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "tags",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "all_tags",
					Description: `The collection of tags assigned on the subnetpool, which have been explicitly and implicitly added. ## Import Subnetpools can be imported using the ` + "`" + `id` + "`" + `, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_networking_subnetpool_v2.subnetpool_1 832cb7f3-59fe-40cf-8f64-8350ffc03272 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "default_quota",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "created_at",
					Description: `The time at which subnetpool was created.`,
				},
				resource.Attribute{
					Name:        "updated_at",
					Description: `The time at which subnetpool was created.`,
				},
				resource.Attribute{
					Name:        "prefixes",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "default_prefixlen",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "min_prefixlen",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "max_prefixlen",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "address_scope_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "ip_version",
					Description: `The IP protocol version.`,
				},
				resource.Attribute{
					Name:        "shared",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "is_default",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "revision_number",
					Description: `The revision number of the subnetpool.`,
				},
				resource.Attribute{
					Name:        "value_specs",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "tags",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "all_tags",
					Description: `The collection of tags assigned on the subnetpool, which have been explicitly and implicitly added. ## Import Subnetpools can be imported using the ` + "`" + `id` + "`" + `, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_networking_subnetpool_v2.subnetpool_1 832cb7f3-59fe-40cf-8f64-8350ffc03272 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_networking_trunk_v2",
			Category:         "Networking / Neutron",
			ShortDescription: `Manages a networking V2 trunk resource within OpenStack.`,
			Description:      ``,
			Keywords: []string{
				"networking",
				"neutron",
				"trunk",
				"v2",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V2 networking client. A networking client is needed to create a trunk. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used. Changing this creates a new trunk.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Optional) A unique name for the trunk. Changing this updates the ` + "`" + `name` + "`" + ` of an existing trunk.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `(Optional) Human-readable description of the trunk. Changing this updates the name of the existing trunk.`,
				},
				resource.Attribute{
					Name:        "port_id",
					Description: `(Required) The ID of the port to be used as the parent port of the trunk. This is the port that should be used as the compute instance network port. Changing this creates a new trunk.`,
				},
				resource.Attribute{
					Name:        "admin_state_up",
					Description: `(Optional) Administrative up/down status for the trunk (must be "true" or "false" if provided). Changing this updates the ` + "`" + `admin_state_up` + "`" + ` of an existing trunk.`,
				},
				resource.Attribute{
					Name:        "tenant_id",
					Description: `(Optional) The owner of the Trunk. Required if admin wants to create a trunk on behalf of another tenant. Changing this creates a new trunk.`,
				},
				resource.Attribute{
					Name:        "sub_port",
					Description: `(Optional) The set of ports that will be made subports of the trunk. The structure of each subport is described below.`,
				},
				resource.Attribute{
					Name:        "tags",
					Description: `(Optional) A set of string tags for the port. The ` + "`" + `sub_port` + "`" + ` block supports:`,
				},
				resource.Attribute{
					Name:        "port_id",
					Description: `(Required) The ID of the port to be made a subport of the trunk.`,
				},
				resource.Attribute{
					Name:        "segmentation_type",
					Description: `(Required) The segmentation technology to use, e.g., "vlan".`,
				},
				resource.Attribute{
					Name:        "segmentation_id",
					Description: `(Required) The numeric id of the subport segment. ## Attributes Reference The following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "port_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "admin_state_up",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "tenant_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "sub_port",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "tags",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "all_tags",
					Description: `The collection of tags assigned on the trunk, which have been explicitly and implicitly added.`,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "port_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "admin_state_up",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "tenant_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "sub_port",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "tags",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "all_tags",
					Description: `The collection of tags assigned on the trunk, which have been explicitly and implicitly added.`,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_objectstorage_account_v1",
			Category:         "Object Storage / Swift",
			ShortDescription: `Manages a V1 account resource within OpenStack.`,
			Description:      ``,
			Keywords: []string{
				"object",
				"storage",
				"swift",
				"objectstorage",
				"account",
				"v1",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to create the account. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used. Changing this creates a new account.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `(Optional) The project ID of the corresponding account. If omitted, the token's project ID is used. Changing this creates a new account.`,
				},
				resource.Attribute{
					Name:        "metadata",
					Description: `(Optional) A map of custom key/value pairs to associate with the account metadata. Changing the ` + "`" + `Quota-Bytes` + "`" + ` key value is allowed to be updated only by the cloud administrator. ## Attributes Reference The following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "metadata",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "headers",
					Description: `A map of headers returned for the account.`,
				},
				resource.Attribute{
					Name:        "bytes_used",
					Description: `The number of bytes used by the account.`,
				},
				resource.Attribute{
					Name:        "quota_bytes",
					Description: `The number of bytes allowed for the account.`,
				},
				resource.Attribute{
					Name:        "container_count",
					Description: `The number of containers in the account.`,
				},
				resource.Attribute{
					Name:        "object_count",
					Description: `The number of objects in the account. ## Import This resource can be imported by specifying the project ID of the account: ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_objectstorage_account_v1.account_1 1202b3d0aaa44cfc8b79475c007b0711 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "metadata",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "headers",
					Description: `A map of headers returned for the account.`,
				},
				resource.Attribute{
					Name:        "bytes_used",
					Description: `The number of bytes used by the account.`,
				},
				resource.Attribute{
					Name:        "quota_bytes",
					Description: `The number of bytes allowed for the account.`,
				},
				resource.Attribute{
					Name:        "container_count",
					Description: `The number of containers in the account.`,
				},
				resource.Attribute{
					Name:        "object_count",
					Description: `The number of objects in the account. ## Import This resource can be imported by specifying the project ID of the account: ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_objectstorage_account_v1.account_1 1202b3d0aaa44cfc8b79475c007b0711 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_objectstorage_container_v1",
			Category:         "Object Storage / Swift",
			ShortDescription: `Manages a V1 container resource within OpenStack.`,
			Description:      ``,
			Keywords: []string{
				"object",
				"storage",
				"swift",
				"objectstorage",
				"container",
				"v1",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to create the container. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used. Changing this creates a new container.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Required) A unique name for the container. Changing this creates a new container.`,
				},
				resource.Attribute{
					Name:        "container_read",
					Description: `(Optional) Sets an access control list (ACL) that grants read access. This header can contain a comma-delimited list of users that can read the container (allows the GET method for all objects in the container). Changing this updates the access control list read access.`,
				},
				resource.Attribute{
					Name:        "container_sync_to",
					Description: `(Optional) The destination for container synchronization. Changing this updates container synchronization.`,
				},
				resource.Attribute{
					Name:        "container_sync_key",
					Description: `(Optional) The secret key for container synchronization. Changing this updates container synchronization.`,
				},
				resource.Attribute{
					Name:        "container_write",
					Description: `(Optional) Sets an ACL that grants write access. Changing this updates the access control list write access.`,
				},
				resource.Attribute{
					Name:        "versioning",
					Description: `(Optional) A boolean that can enable or disable object versioning. The default value is ` + "`" + `false` + "`" + `. To use this feature, your Swift version must be 2.24 or higher (as described in the [OpenStack Swift Ussuri release notes](https://docs.openstack.org/releasenotes/swift/ussuri.html#relnotes-2-24-0-stable-ussuri)), and a cloud administrator must have set the ` + "`" + `allow_object_versioning = true` + "`" + ` configuration option in Swift. If you cannot set this versioning type, you may want to consider using ` + "`" + `versioning_legacy` + "`" + ` instead.`,
				},
				resource.Attribute{
					Name:        "versioning_legacy",
					Description: `(Deprecated) Enable legacy object versioning. The structure is described below.`,
				},
				resource.Attribute{
					Name:        "metadata",
					Description: `(Optional) Custom key/value pairs to associate with the container. Changing this updates the existing container metadata.`,
				},
				resource.Attribute{
					Name:        "content_type",
					Description: `(Optional) The MIME type for the container. Changing this updates the MIME type.`,
				},
				resource.Attribute{
					Name:        "storage_policy",
					Description: `(Optional) The storage policy to be used for the container. Changing this creates a new container.`,
				},
				resource.Attribute{
					Name:        "storage_class",
					Description: `(Optional) The storage class to be used for the container. Changing this creates a new container. This option is only available in Ceph RGW Swift API implementation.`,
				},
				resource.Attribute{
					Name:        "force_destroy",
					Description: `(Optional, Default:false ) A boolean that indicates all objects should be deleted from the container so that the container can be destroyed without error. These objects are not recoverable. The ` + "`" + `versioning_legacy` + "`" + ` block supports:`,
				},
				resource.Attribute{
					Name:        "type",
					Description: `(Required) Versioning type which can be ` + "`" + `versions` + "`" + ` or ` + "`" + `history` + "`" + ` according to [OpenStack documentation](https://docs.openstack.org/swift/latest/api/object_versioning.html).`,
				},
				resource.Attribute{
					Name:        "location",
					Description: `(Required) Container in which versions will be stored. ## Attributes Reference The following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "container_read",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "container_sync_to",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "container_sync_key",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "container_write",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "versioning",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "versioning_legacy",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "metadata",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "content_type",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "storage_policy",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "storage_class",
					Description: `See Argument Reference above. ## Import This resource can be imported by specifying the name of the container: Some attributes can't be imported :`,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "container_read",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "container_sync_to",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "container_sync_key",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "container_write",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "versioning",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "versioning_legacy",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "metadata",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "content_type",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "storage_policy",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "storage_class",
					Description: `See Argument Reference above. ## Import This resource can be imported by specifying the name of the container: Some attributes can't be imported :`,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_objectstorage_object_v1",
			Category:         "Object Storage / Swift",
			ShortDescription: `Manages a V1 container object resource within OpenStack.`,
			Description:      ``,
			Keywords: []string{
				"object",
				"storage",
				"swift",
				"objectstorage",
				"v1",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "container_name",
					Description: `(Required) A unique (within an account) name for the container. The container name must be from 1 to 256 characters long and can start with any character and contain any pattern. Character set must be UTF-8. The container name cannot contain a slash (/) character because this character delimits the container and object name. For example, the path /v1/account/www/pages specifies the www container, not the www/pages container.`,
				},
				resource.Attribute{
					Name:        "content",
					Description: `(Optional) A string representing the content of the object. Conflicts with ` + "`" + `source` + "`" + ` and ` + "`" + `copy_from` + "`" + `.`,
				},
				resource.Attribute{
					Name:        "content_disposition",
					Description: `(Optional) A string which specifies the override behavior for the browser. For example, this header might specify that the browser use a download program to save this file rather than show the file, which is the default.`,
				},
				resource.Attribute{
					Name:        "content_encoding",
					Description: `(Optional) A string representing the value of the Content-Encoding metadata.`,
				},
				resource.Attribute{
					Name:        "content_type",
					Description: `(Optional) A string which sets the MIME type for the object.`,
				},
				resource.Attribute{
					Name:        "copy_from",
					Description: `(Optional) A string representing the name of an object used to create the new object by copying the ` + "`" + `copy_from` + "`" + ` object. The value is in form {container}/{object}. You must UTF-8-encode and then URL-encode the names of the container and object before you include them in the header. Conflicts with ` + "`" + `source` + "`" + ` and ` + "`" + `content` + "`" + `.`,
				},
				resource.Attribute{
					Name:        "delete_after",
					Description: `(Optional) An integer representing the number of seconds after which the system removes the object. Internally, the Object Storage system stores this value in the X-Delete-At metadata item.`,
				},
				resource.Attribute{
					Name:        "delete_at",
					Description: `(Optional) An string representing the date when the system removes the object. For example, "2015-08-26" is equivalent to Mon, Wed, 26 Aug 2015 00:00:00 GMT.`,
				},
				resource.Attribute{
					Name:        "detect_content_type",
					Description: `(Optional) If set to true, Object Storage guesses the content type based on the file extension and ignores the value sent in the Content-Type header, if present.`,
				},
				resource.Attribute{
					Name:        "etag",
					Description: `(Optional) Used to trigger updates. The only meaningful value is ${md5(file("path/to/file"))}.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Required) A unique name for the object.`,
				},
				resource.Attribute{
					Name:        "object_manifest",
					Description: `(Optional) A string set to specify that this is a dynamic large object manifest object. The value is the container and object name prefix of the segment objects in the form container/prefix. You must UTF-8-encode and then URL-encode the names of the container and prefix before you include them in this header.`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to create the container. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used. Changing this creates a new container.`,
				},
				resource.Attribute{
					Name:        "source",
					Description: `(Optional) A string representing the local path of a file which will be used as the object's content. Conflicts with ` + "`" + `source` + "`" + ` and ` + "`" + `copy_from` + "`" + `. ## Attributes Reference The following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "content_length",
					Description: `If the operation succeeds, this value is zero (0) or the length of informational or error text in the response body.`,
				},
				resource.Attribute{
					Name:        "content_type",
					Description: `If the operation succeeds, this value is the MIME type of the object. If the operation fails, this value is the MIME type of the error text in the response body.`,
				},
				resource.Attribute{
					Name:        "date",
					Description: `The date and time the system responded to the request, using the preferred format of RFC 7231 as shown in this example Thu, 16 Jun 2016 15:10:38 GMT. The time is always in UTC.`,
				},
				resource.Attribute{
					Name:        "etag",
					Description: `Whatever the value given in argument, will be overriden by the MD5 checksum of the uploaded object content. The value is not quoted. If it is an SLO, it would be MD5 checksum of the segments’ etags.`,
				},
				resource.Attribute{
					Name:        "last_modified",
					Description: `The date and time when the object was last modified. The date and time stamp format is ISO 8601: CCYY-MM-DDThh:mm:ss±hh:mm For example, 2015-08-27T09:49:58-05:00. The ±hh:mm value, if included, is the time zone as an offset from UTC. In the previous example, the offset value is -05:00.`,
				},
				resource.Attribute{
					Name:        "static_large_object",
					Description: `True if object is a multipart_manifest.`,
				},
				resource.Attribute{
					Name:        "trans_id",
					Description: `A unique transaction ID for this request. Your service provider might need this value if you report a problem.`,
				},
				resource.Attribute{
					Name:        "container_name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "content",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "content_disposition",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "content_encoding",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "copy_from",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "delete_after",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "delete_at",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "detect_content_type",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "object_manifest",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "source",
					Description: `See Argument Reference above.`,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "content_length",
					Description: `If the operation succeeds, this value is zero (0) or the length of informational or error text in the response body.`,
				},
				resource.Attribute{
					Name:        "content_type",
					Description: `If the operation succeeds, this value is the MIME type of the object. If the operation fails, this value is the MIME type of the error text in the response body.`,
				},
				resource.Attribute{
					Name:        "date",
					Description: `The date and time the system responded to the request, using the preferred format of RFC 7231 as shown in this example Thu, 16 Jun 2016 15:10:38 GMT. The time is always in UTC.`,
				},
				resource.Attribute{
					Name:        "etag",
					Description: `Whatever the value given in argument, will be overriden by the MD5 checksum of the uploaded object content. The value is not quoted. If it is an SLO, it would be MD5 checksum of the segments’ etags.`,
				},
				resource.Attribute{
					Name:        "last_modified",
					Description: `The date and time when the object was last modified. The date and time stamp format is ISO 8601: CCYY-MM-DDThh:mm:ss±hh:mm For example, 2015-08-27T09:49:58-05:00. The ±hh:mm value, if included, is the time zone as an offset from UTC. In the previous example, the offset value is -05:00.`,
				},
				resource.Attribute{
					Name:        "static_large_object",
					Description: `True if object is a multipart_manifest.`,
				},
				resource.Attribute{
					Name:        "trans_id",
					Description: `A unique transaction ID for this request. Your service provider might need this value if you report a problem.`,
				},
				resource.Attribute{
					Name:        "container_name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "content",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "content_disposition",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "content_encoding",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "copy_from",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "delete_after",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "delete_at",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "detect_content_type",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "object_manifest",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "source",
					Description: `See Argument Reference above.`,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_objectstorage_tempurl_v1",
			Category:         "Object Storage / Swift",
			ShortDescription: `Generate a TempURL for a Swift container and object.`,
			Description:      ``,
			Keywords: []string{
				"object",
				"storage",
				"swift",
				"objectstorage",
				"tempurl",
				"v1",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region the tempurl is located in.`,
				},
				resource.Attribute{
					Name:        "container",
					Description: `(Required) The container name the object belongs to.`,
				},
				resource.Attribute{
					Name:        "object",
					Description: `(Required) The object name the tempurl is for.`,
				},
				resource.Attribute{
					Name:        "ttl",
					Description: `(Required) The TTL, in seconds, for the URL. For how long it should be valid.`,
				},
				resource.Attribute{
					Name:        "method",
					Description: `(Optional) The method allowed when accessing this URL. Valid values are ` + "`" + `GET` + "`" + `, and ` + "`" + `POST` + "`" + `. Default is ` + "`" + `GET` + "`" + `.`,
				},
				resource.Attribute{
					Name:        "split",
					Description: `(Optional) Split is the string on which to split the object URL. Default is ` + "`" + `/v1/` + "`" + `.`,
				},
				resource.Attribute{
					Name:        "key",
					Description: `(Optional) The key to use when generating the tempurl. If not provided, the key will be read from the container or account metadata.`,
				},
				resource.Attribute{
					Name:        "digest",
					Description: `(Optional) The digest to use when generating the tempurl. Supported values are ` + "`" + `sha1` + "`" + `, ` + "`" + `sha256` + "`" + ` and ` + "`" + `sha512` + "`" + `. Default is ` + "`" + `sha1` + "`" + `.`,
				},
				resource.Attribute{
					Name:        "regenerate",
					Description: `(Optional) Whether to automatically regenerate the URL when it has expired. If set to true, this will create a new resource with a new ID and new URL. Defaults to false. ## Attributes Reference`,
				},
				resource.Attribute{
					Name:        "id",
					Description: `Computed md5 hash based on the generated url`,
				},
				resource.Attribute{
					Name:        "container",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "object",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "ttl",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "method",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "url",
					Description: `The URL`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `The region the endpoint is located in.`,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "id",
					Description: `Computed md5 hash based on the generated url`,
				},
				resource.Attribute{
					Name:        "container",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "object",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "ttl",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "method",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "url",
					Description: `The URL`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `The region the endpoint is located in.`,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_orchestration_stack_v1",
			Category:         "Orchestration / Heat",
			ShortDescription: `Manages a V1 stack resource within OpenStack.`,
			Description:      ``,
			Icon:             "stack-gray.svg",
			Keywords: []string{
				"orchestration",
				"heat",
				"stack",
				"v1",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to create the stack. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used. Changing this creates a new stack.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Required) A unique name for the stack. It must start with an alphabetic character. Changing this updates the stack's name.`,
				},
				resource.Attribute{
					Name:        "template_opts",
					Description: `(Required) Template key/value pairs to associate with the stack which contains either the template file or url. Allowed keys: Bin, URL, Files. Changing this updates the existing stack Template Opts.`,
				},
				resource.Attribute{
					Name:        "environment_opts",
					Description: `(Optional) Environment key/value pairs to associate with the stack which contains details for the environment of the stack. Allowed keys: Bin, URL, Files. Changing this updates the existing stack Environment Opts.`,
				},
				resource.Attribute{
					Name:        "disable_rollback",
					Description: `(Optional) Enables or disables deletion of all stack resources when a stack creation fails. Default is true, meaning all resources are not deleted when stack creation fails.`,
				},
				resource.Attribute{
					Name:        "parameters",
					Description: `(Optional) User-defined key/value pairs as parameters to pass to the template. Changing this updates the existing stack parameters.`,
				},
				resource.Attribute{
					Name:        "timeout",
					Description: `(Optional) The timeout for stack action in minutes.`,
				},
				resource.Attribute{
					Name:        "tags",
					Description: `(Optional) A list of tags to assosciate with the Stack ## Attributes Reference The following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "disable_rollback",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "timeout",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "parameters",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "tags",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "capabilities",
					Description: `List of stack capabilities for stack.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `The description of the stack resource.`,
				},
				resource.Attribute{
					Name:        "notification_topics",
					Description: `List of notification topics for stack.`,
				},
				resource.Attribute{
					Name:        "status",
					Description: `The status of the stack.`,
				},
				resource.Attribute{
					Name:        "status_reason",
					Description: `The reason for the current status of the stack.`,
				},
				resource.Attribute{
					Name:        "template_description",
					Description: `The description of the stack template.`,
				},
				resource.Attribute{
					Name:        "outputs",
					Description: `A list of stack outputs.`,
				},
				resource.Attribute{
					Name:        "creation_time",
					Description: `The date and time when the resource was created. The date and time stamp format is ISO 8601: CCYY-MM-DDThh:mm:ss±hh:mm For example, 2015-08-27T09:49:58-05:00. The ±hh:mm value, if included, is the time zone as an offset from UTC.`,
				},
				resource.Attribute{
					Name:        "updated_time",
					Description: `The date and time when the resource was updated. The date and time stamp format is ISO 8601: CCYY-MM-DDThh:mm:ss±hh:mm For example, 2015-08-27T09:49:58-05:00. The ±hh:mm value, if included, is the time zone as an offset from UTC. ## Import stacks can be imported using the ` + "`" + `id` + "`" + `, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_orchestration_stack_v1.stack_1 ea257959-eeb1-4c10-8d33-26f0409a755d ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "disable_rollback",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "timeout",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "parameters",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "tags",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "capabilities",
					Description: `List of stack capabilities for stack.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `The description of the stack resource.`,
				},
				resource.Attribute{
					Name:        "notification_topics",
					Description: `List of notification topics for stack.`,
				},
				resource.Attribute{
					Name:        "status",
					Description: `The status of the stack.`,
				},
				resource.Attribute{
					Name:        "status_reason",
					Description: `The reason for the current status of the stack.`,
				},
				resource.Attribute{
					Name:        "template_description",
					Description: `The description of the stack template.`,
				},
				resource.Attribute{
					Name:        "outputs",
					Description: `A list of stack outputs.`,
				},
				resource.Attribute{
					Name:        "creation_time",
					Description: `The date and time when the resource was created. The date and time stamp format is ISO 8601: CCYY-MM-DDThh:mm:ss±hh:mm For example, 2015-08-27T09:49:58-05:00. The ±hh:mm value, if included, is the time zone as an offset from UTC.`,
				},
				resource.Attribute{
					Name:        "updated_time",
					Description: `The date and time when the resource was updated. The date and time stamp format is ISO 8601: CCYY-MM-DDThh:mm:ss±hh:mm For example, 2015-08-27T09:49:58-05:00. The ±hh:mm value, if included, is the time zone as an offset from UTC. ## Import stacks can be imported using the ` + "`" + `id` + "`" + `, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_orchestration_stack_v1.stack_1 ea257959-eeb1-4c10-8d33-26f0409a755d ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_sharedfilesystem_securityservice_v2",
			Category:         "Shared Filesystem / Manila",
			ShortDescription: `Configure a Shared File System security service.`,
			Description:      ``,
			Keywords: []string{
				"shared",
				"filesystem",
				"manila",
				"sharedfilesystem",
				"securityservice",
				"v2",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V2 Shared File System client. A Shared File System client is needed to create a security service. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used. Changing this creates a new security service.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Optional) The name of the security service. Changing this updates the name of the existing security service.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `(Optional) The human-readable description for the security service. Changing this updates the description of the existing security service.`,
				},
				resource.Attribute{
					Name:        "type",
					Description: `(Required) The security service type - can either be active\_directory, kerberos or ldap. Changing this updates the existing security service.`,
				},
				resource.Attribute{
					Name:        "dns_ip",
					Description: `(Optional) The security service DNS IP address that is used inside the tenant network.`,
				},
				resource.Attribute{
					Name:        "ou",
					Description: `(Optional) The security service ou. An organizational unit can be added to specify where the share ends up. New in Manila microversion 2.44.`,
				},
				resource.Attribute{
					Name:        "user",
					Description: `(Optional) The security service user or group name that is used by the tenant.`,
				},
				resource.Attribute{
					Name:        "password",
					Description: `(Optional) The user password, if you specify a user.`,
				},
				resource.Attribute{
					Name:        "domain",
					Description: `(Optional) The security service domain.`,
				},
				resource.Attribute{
					Name:        "server",
					Description: `(Optional) The security service host name or IP address. ## Attributes Reference`,
				},
				resource.Attribute{
					Name:        "id",
					Description: `The unique ID for the Security Service.`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `The owner of the Security Service.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "type",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "dns_ip",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "ou",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "user",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "password",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "domain",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "server",
					Description: `See Argument Reference above. ## Import This resource can be imported by specifying the ID of the security service: ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_sharedfilesystem_securityservice_v2.securityservice_1 id ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "id",
					Description: `The unique ID for the Security Service.`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `The owner of the Security Service.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "type",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "dns_ip",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "ou",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "user",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "password",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "domain",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "server",
					Description: `See Argument Reference above. ## Import This resource can be imported by specifying the ID of the security service: ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_sharedfilesystem_securityservice_v2.securityservice_1 id ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_sharedfilesystem_share_access_v2",
			Category:         "Shared Filesystem / Manila",
			ShortDescription: `Configure a Shared File System share access list.`,
			Description:      ``,
			Keywords: []string{
				"shared",
				"filesystem",
				"manila",
				"sharedfilesystem",
				"share",
				"access",
				"v2",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V2 Shared File System client. A Shared File System client is needed to create a share access. Changing this creates a new share access.`,
				},
				resource.Attribute{
					Name:        "share_id",
					Description: `(Required) The UUID of the share to which you are granted access.`,
				},
				resource.Attribute{
					Name:        "access_type",
					Description: `(Required) The access rule type. Can either be an ip, user, cert, or cephx. cephx support requires an OpenStack environment that supports Shared Filesystem microversion 2.13 (Mitaka) or later.`,
				},
				resource.Attribute{
					Name:        "access_to",
					Description: `(Required) The value that defines the access. Can either be an IP address or a username verified by configured Security Service of the Share Network.`,
				},
				resource.Attribute{
					Name:        "access_level",
					Description: `(Required) The access level to the share. Can either be ` + "`" + `rw` + "`" + ` or ` + "`" + `ro` + "`" + `. ## Attributes Reference`,
				},
				resource.Attribute{
					Name:        "id",
					Description: `The unique ID for the Share Access.`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "share_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "access_type",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "access_to",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "access_level",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "access_key",
					Description: `The access credential of the entity granted access.`,
				},
				resource.Attribute{
					Name:        "state",
					Description: `The share access state. ## Import This resource can be imported by specifying the ID of the share and the ID of the share access, separated by a slash, e.g.: ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_sharedfilesystem_share_access_v2.share_access_1 share_id/share_access_id ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "id",
					Description: `The unique ID for the Share Access.`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "share_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "access_type",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "access_to",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "access_level",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "access_key",
					Description: `The access credential of the entity granted access.`,
				},
				resource.Attribute{
					Name:        "state",
					Description: `The share access state. ## Import This resource can be imported by specifying the ID of the share and the ID of the share access, separated by a slash, e.g.: ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_sharedfilesystem_share_access_v2.share_access_1 share_id/share_access_id ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_sharedfilesystem_share_v2",
			Category:         "Shared Filesystem / Manila",
			ShortDescription: `Configure a Shared File System share.`,
			Description:      ``,
			Keywords: []string{
				"shared",
				"filesystem",
				"manila",
				"sharedfilesystem",
				"share",
				"v2",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V2 Shared File System client. A Shared File System client is needed to create a share. Changing this creates a new share.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Optional) The name of the share. Changing this updates the name of the existing share.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `(Optional) The human-readable description for the share. Changing this updates the description of the existing share.`,
				},
				resource.Attribute{
					Name:        "share_proto",
					Description: `(Required) The share protocol - can either be NFS, CIFS, CEPHFS, GLUSTERFS, HDFS or MAPRFS. Changing this creates a new share.`,
				},
				resource.Attribute{
					Name:        "size",
					Description: `(Required) The share size, in GBs. The requested share size cannot be greater than the allowed GB quota. Changing this resizes the existing share.`,
				},
				resource.Attribute{
					Name:        "share_type",
					Description: `(Optional) The share type name. If you omit this parameter, the default share type is used.`,
				},
				resource.Attribute{
					Name:        "snapshot_id",
					Description: `(Optional) The UUID of the share's base snapshot. Changing this creates a new share.`,
				},
				resource.Attribute{
					Name:        "is_public",
					Description: `(Optional) The level of visibility for the share. Set to true to make share public. Set to false to make it private. Default value is false. Changing this updates the existing share.`,
				},
				resource.Attribute{
					Name:        "metadata",
					Description: `(Optional) One or more metadata key and value pairs as a dictionary of strings.`,
				},
				resource.Attribute{
					Name:        "share_network_id",
					Description: `(Optional) The UUID of a share network where the share server exists or will be created. If ` + "`" + `share_network_id` + "`" + ` is not set and you provide a ` + "`" + `snapshot_id` + "`" + `, the share_network_id value from the snapshot is used. Changing this creates a new share.`,
				},
				resource.Attribute{
					Name:        "availability_zone",
					Description: `(Optional) The share availability zone. Changing this creates a new share. ## Attributes Reference`,
				},
				resource.Attribute{
					Name:        "id",
					Description: `The unique ID for the Share.`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `The owner of the Share.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "share_proto",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "size",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "share_type",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "snapshot_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "is_public",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "metadata",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "share_network_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "availability_zone",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "export_locations",
					Description: `A list of export locations. For example, when a share server has more than one network interface, it can have multiple export locations.`,
				},
				resource.Attribute{
					Name:        "has_replicas",
					Description: `Indicates whether a share has replicas or not.`,
				},
				resource.Attribute{
					Name:        "host",
					Description: `The share host name.`,
				},
				resource.Attribute{
					Name:        "replication_type",
					Description: `The share replication type.`,
				},
				resource.Attribute{
					Name:        "share_server_id",
					Description: `The UUID of the share server.`,
				},
				resource.Attribute{
					Name:        "all_metadata",
					Description: `The map of metadata, assigned on the share, which has been explicitly and implicitly added. ## Import This resource can be imported by specifying the ID of the share: ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_sharedfilesystem_share_v2.share_1 id ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "id",
					Description: `The unique ID for the Share.`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `The owner of the Share.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "share_proto",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "size",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "share_type",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "snapshot_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "is_public",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "metadata",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "share_network_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "availability_zone",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "export_locations",
					Description: `A list of export locations. For example, when a share server has more than one network interface, it can have multiple export locations.`,
				},
				resource.Attribute{
					Name:        "has_replicas",
					Description: `Indicates whether a share has replicas or not.`,
				},
				resource.Attribute{
					Name:        "host",
					Description: `The share host name.`,
				},
				resource.Attribute{
					Name:        "replication_type",
					Description: `The share replication type.`,
				},
				resource.Attribute{
					Name:        "share_server_id",
					Description: `The UUID of the share server.`,
				},
				resource.Attribute{
					Name:        "all_metadata",
					Description: `The map of metadata, assigned on the share, which has been explicitly and implicitly added. ## Import This resource can be imported by specifying the ID of the share: ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_sharedfilesystem_share_v2.share_1 id ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_sharedfilesystem_sharenetwork_v2",
			Category:         "Shared Filesystem / Manila",
			ShortDescription: `Configure a Shared File System share network.`,
			Description:      ``,
			Keywords: []string{
				"shared",
				"filesystem",
				"manila",
				"sharedfilesystem",
				"sharenetwork",
				"v2",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V2 Shared File System client. A Shared File System client is needed to create a share network. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used. Changing this creates a new share network.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Optional) The name for the share network. Changing this updates the name of the existing share network.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `(Optional) The human-readable description for the share network. Changing this updates the description of the existing share network.`,
				},
				resource.Attribute{
					Name:        "neutron_net_id",
					Description: `(Required) The UUID of a neutron network when setting up or updating a share network. Changing this updates the existing share network if it's not used by shares.`,
				},
				resource.Attribute{
					Name:        "neutron_subnet_id",
					Description: `(Required) The UUID of the neutron subnet when setting up or updating a share network. Changing this updates the existing share network if it's not used by shares.`,
				},
				resource.Attribute{
					Name:        "security_service_ids",
					Description: `(Optional) The list of security service IDs to associate with the share network. The security service must be specified by ID and not name. ## Attributes Reference`,
				},
				resource.Attribute{
					Name:        "id",
					Description: `The unique ID for the Share Network.`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `The owner of the Share Network.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "neutron_net_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "neutron_subnet_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "security_service_ids",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "network_type",
					Description: `The share network type. Can either be VLAN, VXLAN, GRE, or flat.`,
				},
				resource.Attribute{
					Name:        "segmentation_id",
					Description: `The share network segmentation ID.`,
				},
				resource.Attribute{
					Name:        "cidr",
					Description: `The share network CIDR.`,
				},
				resource.Attribute{
					Name:        "ip_version",
					Description: `The IP version of the share network. Can either be 4 or 6. ## Import This resource can be imported by specifying the ID of the share network: ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_sharedfilesystem_sharenetwork_v2.sharenetwork_1 id ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "id",
					Description: `The unique ID for the Share Network.`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `The owner of the Share Network.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "neutron_net_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "neutron_subnet_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "security_service_ids",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "network_type",
					Description: `The share network type. Can either be VLAN, VXLAN, GRE, or flat.`,
				},
				resource.Attribute{
					Name:        "segmentation_id",
					Description: `The share network segmentation ID.`,
				},
				resource.Attribute{
					Name:        "cidr",
					Description: `The share network CIDR.`,
				},
				resource.Attribute{
					Name:        "ip_version",
					Description: `The IP version of the share network. Can either be 4 or 6. ## Import This resource can be imported by specifying the ID of the share network: ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_sharedfilesystem_sharenetwork_v2.sharenetwork_1 id ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_taas_tap_mirror_v2",
			Category:         "TaaS / Neutron",
			ShortDescription: `Manages a V2 Neutron Tap Mirror resource within OpenStack tap-as-a-service extension.`,
			Description:      ``,
			Keywords: []string{
				"taas",
				"neutron",
				"tap",
				"mirror",
				"v2",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V2 Networking client. A Networking client is needed to create an endpoint group. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used. Changing this creates a new group.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Optional) The name of the Tap Mirror. Changing this updates the name of the existing Tap Mirror.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `(Optional) The human-readable description for the Tap Mirror. Changing this updates the description of the existing Tap Mirror.`,
				},
				resource.Attribute{
					Name:        "tenant_id",
					Description: `(Optional) The owner of the Tap Mirror. Required if admin wants to create a Tap Mirror for another project. Changing this creates a new Tap Mirror.`,
				},
				resource.Attribute{
					Name:        "port_id",
					Description: `(Required) The Port ID of the Tap Mirror, this will be the source of the mirrored traffic, and this traffic will be tunneled into the GRE or ERSPAN v1 tunnel. The tunnel itself is not starting from this port. Changing this creates a new Tap Mirror.`,
				},
				resource.Attribute{
					Name:        "mirror_type",
					Description: `(Required) The type of the mirroring, can be ` + "`" + `gre` + "`" + ` or ` + "`" + `erspanv1` + "`" + `. Changing this creates a new Tap Mirror.`,
				},
				resource.Attribute{
					Name:        "remote_ip",
					Description: `(Required) The remote IP of the Tap Mirror, this will be the remote end of the GRE or ERSPAN v1 tunnel. Changing this creates a new Tap Mirror.`,
				},
				resource.Attribute{
					Name:        "directions",
					Description: `(Required) A block declaring the directions to be mirrored and their identifiers. One block has to be declared with at least one direction. Changing this creates a new Tap Mirror. The ` + "`" + `directions` + "`" + ` block supports:`,
				},
				resource.Attribute{
					Name:        "in",
					Description: `(Optional) Declares ingress traffic to the port will be mirrored. The value is the identifier of the ERSPAN or GRE session between the source and destination, this must be unique within the project.`,
				},
				resource.Attribute{
					Name:        "out",
					Description: `(Optional) Declares egress traffic will be mirrored. The value is the identifier of the ERSPAN or GRE session between the source and destination, this must be unique within the project. ## Attributes Reference The following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "id",
					Description: `Id of the Tap Mirror.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `Id of the OpenStack project.`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "tenant_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "port_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "mirror_type",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "tenant_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "directions",
					Description: `See Argument Reference above. ## Import Tap Mirrors can be imported using the ` + "`" + `id` + "`" + `, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_taas_tap_mirror_v2.tap_mirror_1 0837b488-f0e2-4689-99b3-e3ed531f9b10 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "id",
					Description: `Id of the Tap Mirror.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `Id of the OpenStack project.`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "tenant_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "port_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "mirror_type",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "tenant_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "directions",
					Description: `See Argument Reference above. ## Import Tap Mirrors can be imported using the ` + "`" + `id` + "`" + `, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_taas_tap_mirror_v2.tap_mirror_1 0837b488-f0e2-4689-99b3-e3ed531f9b10 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_vpnaas_endpoint_group_v2",
			Category:         "VPNaaS / Neutron",
			ShortDescription: `Manages a V2 Neutron Endpoint Group resource within OpenStack.`,
			Description:      ``,
			Keywords: []string{
				"vpnaas",
				"neutron",
				"endpoint",
				"group",
				"v2",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V2 Networking client. A Networking client is needed to create an endpoint group. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used. Changing this creates a new group.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Optional) The name of the group. Changing this updates the name of the existing group.`,
				},
				resource.Attribute{
					Name:        "tenant_id",
					Description: `(Optional) The owner of the group. Required if admin wants to create an endpoint group for another project. Changing this creates a new group.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `(Optional) The human-readable description for the group. Changing this updates the description of the existing group.`,
				},
				resource.Attribute{
					Name:        "type",
					Description: `The type of the endpoints in the group. A valid value is subnet, cidr, network, router, or vlan. Changing this creates a new group.`,
				},
				resource.Attribute{
					Name:        "endpoints",
					Description: `List of endpoints of the same type, for the endpoint group. The values will depend on the type. Changing this creates a new group.`,
				},
				resource.Attribute{
					Name:        "value_specs",
					Description: `(Optional) Map of additional options. ## Attributes Reference The following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "tenant_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "type",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "endpoints",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "value_specs",
					Description: `See Argument Reference above. ## Import Groups can be imported using the ` + "`" + `id` + "`" + `, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_vpnaas_endpoint_group_v2.group_1 832cb7f3-59fe-40cf-8f64-8350ffc03272 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "tenant_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "type",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "endpoints",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "value_specs",
					Description: `See Argument Reference above. ## Import Groups can be imported using the ` + "`" + `id` + "`" + `, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_vpnaas_endpoint_group_v2.group_1 832cb7f3-59fe-40cf-8f64-8350ffc03272 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_vpnaas_ike_policy_v2",
			Category:         "VPNaaS / Neutron",
			ShortDescription: `Manages a V2 Neutron IKE policy resource within OpenStack.`,
			Description:      ``,
			Keywords: []string{
				"vpnaas",
				"neutron",
				"ike",
				"policy",
				"v2",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V2 Networking client. A Networking client is needed to create a VPN service. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used. Changing this creates a new service.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Optional) The name of the policy. Changing this updates the name of the existing policy.`,
				},
				resource.Attribute{
					Name:        "tenant_id",
					Description: `(Optional) The owner of the policy. Required if admin wants to create a service for another policy. Changing this creates a new policy.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `(Optional) The human-readable description for the policy. Changing this updates the description of the existing policy.`,
				},
				resource.Attribute{
					Name:        "auth_algorithm",
					Description: `(Optional) The authentication hash algorithm. Valid values are sha1, sha256, sha384, sha512, aes-xcbc, aes-cmac. Default is sha1. Changing this updates the algorithm of the existing policy.`,
				},
				resource.Attribute{
					Name:        "encryption_algorithm",
					Description: `(Optional) The encryption algorithm. Valid values are 3des, aes-128, aes-192, aes-256, aes-KKK-ctr, aes-KKK-ccm-II, aes-KKK-gcm-II (with KKK = 128/192/256 bits key size and II = 8/12/16 octets ICV). The default value is aes-128. Changing this updates the existing policy.`,
				},
				resource.Attribute{
					Name:        "pfs",
					Description: `(Optional) The perfect forward secrecy mode. Valid values are group2, group5 and group14 to group31. Default is group5. Changing this updates the existing policy.`,
				},
				resource.Attribute{
					Name:        "phase1_negotiation_mode",
					Description: `(Optional) The IKE mode. A valid value is main, which is the default. Changing this updates the existing policy.`,
				},
				resource.Attribute{
					Name:        "ike_version",
					Description: `(Optional) The IKE version. A valid value is v1 or v2. Default is v1. Changing this updates the existing policy.`,
				},
				resource.Attribute{
					Name:        "lifetime",
					Description: `(Optional) The lifetime of the security association. Consists of Unit and Value. - ` + "`" + `unit` + "`" + ` - (Optional) The units for the lifetime of the security association. Can be either seconds or kilobytes. Default is seconds. - ` + "`" + `value` + "`" + ` - (Optional) The value for the lifetime of the security association. Must be a positive integer. Default is 3600.`,
				},
				resource.Attribute{
					Name:        "value_specs",
					Description: `(Optional) Map of additional options. ## Attributes Reference The following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "tenant_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "auth_algorithm",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "encapsulation_mode",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "encryption_algorithm",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "pfs",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "transform_protocol",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "lifetime",
					Description: `See Argument Reference above. - ` + "`" + `unit` + "`" + ` - See Argument Reference above. - ` + "`" + `value` + "`" + ` - See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "value_specs",
					Description: `See Argument Reference above. ## Import Services can be imported using the ` + "`" + `id` + "`" + `, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_vpnaas_ike_policy_v2.policy_1 832cb7f3-59fe-40cf-8f64-8350ffc03272 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "tenant_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "auth_algorithm",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "encapsulation_mode",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "encryption_algorithm",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "pfs",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "transform_protocol",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "lifetime",
					Description: `See Argument Reference above. - ` + "`" + `unit` + "`" + ` - See Argument Reference above. - ` + "`" + `value` + "`" + ` - See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "value_specs",
					Description: `See Argument Reference above. ## Import Services can be imported using the ` + "`" + `id` + "`" + `, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_vpnaas_ike_policy_v2.policy_1 832cb7f3-59fe-40cf-8f64-8350ffc03272 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_vpnaas_ipsec_policy_v2",
			Category:         "VPNaaS / Neutron",
			ShortDescription: `Manages a V2 Neutron IPSec policy resource within OpenStack.`,
			Description:      ``,
			Keywords: []string{
				"vpnaas",
				"neutron",
				"ipsec",
				"policy",
				"v2",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V2 Networking client. A Networking client is needed to create an IPSec policy. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used. Changing this creates a new policy.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Optional) The name of the policy. Changing this updates the name of the existing policy.`,
				},
				resource.Attribute{
					Name:        "tenant_id",
					Description: `(Optional) The owner of the policy. Required if admin wants to create a policy for another project. Changing this creates a new policy.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `(Optional) The human-readable description for the policy. Changing this updates the description of the existing policy.`,
				},
				resource.Attribute{
					Name:        "auth_algorithm",
					Description: `(Optional) The authentication hash algorithm. Valid values are sha1, sha256, sha384, sha512, aes-xcbc, aes-cmac. Default is sha1. Changing this updates the algorithm of the existing policy.`,
				},
				resource.Attribute{
					Name:        "encapsulation_mode",
					Description: `(Optional) The encapsulation mode. Valid values are tunnel and transport. Default is tunnel. Changing this updates the existing policy.`,
				},
				resource.Attribute{
					Name:        "encryption_algorithm",
					Description: `(Optional) The encryption algorithm. Valid values are 3des, aes-128, aes-192, aes-256, aes-KKK-ctr, aes-KKK-ccm-II, aes-KKK-gcm-II (with KKK = 128/192/256 bits key size and II = 8/12/16 octets ICV). The default value is aes-128. Changing this updates the existing policy.`,
				},
				resource.Attribute{
					Name:        "pfs",
					Description: `(Optional) The perfect forward secrecy mode. Valid values are group2, group5 and group14 to group31. Default is group5. Changing this updates the existing policy.`,
				},
				resource.Attribute{
					Name:        "transform_protocol",
					Description: `(Optional) The transform protocol. Valid values are esp, ah and ah-esp. Changing this updates the existing policy. Default is ESP.`,
				},
				resource.Attribute{
					Name:        "lifetime",
					Description: `(Optional) The lifetime of the security association. Consists of Unit and Value. - ` + "`" + `unit` + "`" + ` - (Optional) The units for the lifetime of the security association. Can be either seconds or kilobytes. Default is seconds. - ` + "`" + `value` + "`" + ` - (Optional) The value for the lifetime of the security association. Must be a positive integer. Default is 3600.`,
				},
				resource.Attribute{
					Name:        "value_specs",
					Description: `(Optional) Map of additional options. ## Attributes Reference The following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "tenant_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "auth_algorithm",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "encapsulation_mode",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "encryption_algorithm",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "pfs",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "transform_protocol",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "lifetime",
					Description: `See Argument Reference above. - ` + "`" + `unit` + "`" + ` - See Argument Reference above. - ` + "`" + `value` + "`" + ` - See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "value_specs",
					Description: `See Argument Reference above. ## Import Policies can be imported using the ` + "`" + `id` + "`" + `, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_vpnaas_ipsec_policy_v2.policy_1 832cb7f3-59fe-40cf-8f64-8350ffc03272 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "tenant_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "auth_algorithm",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "encapsulation_mode",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "encryption_algorithm",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "pfs",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "transform_protocol",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "lifetime",
					Description: `See Argument Reference above. - ` + "`" + `unit` + "`" + ` - See Argument Reference above. - ` + "`" + `value` + "`" + ` - See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "value_specs",
					Description: `See Argument Reference above. ## Import Policies can be imported using the ` + "`" + `id` + "`" + `, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_vpnaas_ipsec_policy_v2.policy_1 832cb7f3-59fe-40cf-8f64-8350ffc03272 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_vpnaas_service_v2",
			Category:         "VPNaaS / Neutron",
			ShortDescription: `Manages a V2 Neutron VPN service resource within OpenStack.`,
			Description:      ``,
			Icon:             "vpn-gray.svg",
			Keywords: []string{
				"vpnaas",
				"neutron",
				"service",
				"v2",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V2 Networking client. A Networking client is needed to create a VPN service. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used. Changing this creates a new service.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Optional) The name of the service. Changing this updates the name of the existing service.`,
				},
				resource.Attribute{
					Name:        "tenant_id",
					Description: `(Optional) The owner of the service. Required if admin wants to create a service for another project. Changing this creates a new service.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `(Optional) The human-readable description for the service. Changing this updates the description of the existing service.`,
				},
				resource.Attribute{
					Name:        "admin_state_up",
					Description: `(Optional) The administrative state of the resource. Can either be up(true) or down(false). Changing this updates the administrative state of the existing service.`,
				},
				resource.Attribute{
					Name:        "subnet_id",
					Description: `(Optional) SubnetID is the ID of the subnet. Default is null.`,
				},
				resource.Attribute{
					Name:        "router_id",
					Description: `(Required) The ID of the router. Changing this creates a new service.`,
				},
				resource.Attribute{
					Name:        "value_specs",
					Description: `(Optional) Map of additional options. ## Attributes Reference The following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "tenant_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "router_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "admin_state_up",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "subnet_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "status",
					Description: `Indicates whether IPsec VPN service is currently operational. Values are ACTIVE, DOWN, BUILD, ERROR, PENDING_CREATE, PENDING_UPDATE, or PENDING_DELETE.`,
				},
				resource.Attribute{
					Name:        "external_v6_ip",
					Description: `The read-only external (public) IPv6 address that is used for the VPN service.`,
				},
				resource.Attribute{
					Name:        "external_v4_ip",
					Description: `The read-only external (public) IPv4 address that is used for the VPN service.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "value_specs",
					Description: `See Argument Reference above. ## Import Services can be imported using the ` + "`" + `id` + "`" + `, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_vpnaas_service_v2.service_1 832cb7f3-59fe-40cf-8f64-8350ffc03272 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "tenant_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "router_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "admin_state_up",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "subnet_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "status",
					Description: `Indicates whether IPsec VPN service is currently operational. Values are ACTIVE, DOWN, BUILD, ERROR, PENDING_CREATE, PENDING_UPDATE, or PENDING_DELETE.`,
				},
				resource.Attribute{
					Name:        "external_v6_ip",
					Description: `The read-only external (public) IPv6 address that is used for the VPN service.`,
				},
				resource.Attribute{
					Name:        "external_v4_ip",
					Description: `The read-only external (public) IPv4 address that is used for the VPN service.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "value_specs",
					Description: `See Argument Reference above. ## Import Services can be imported using the ` + "`" + `id` + "`" + `, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_vpnaas_service_v2.service_1 832cb7f3-59fe-40cf-8f64-8350ffc03272 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_vpnaas_site_connection_v2",
			Category:         "VPNaaS / Neutron",
			ShortDescription: `Manages a V2 Neutron IPSec site connection resource within OpenStack.`,
			Description:      ``,
			Keywords: []string{
				"vpnaas",
				"neutron",
				"site",
				"connection",
				"v2",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V2 Networking client. A Networking client is needed to create an IPSec site connection. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used. Changing this creates a new site connection.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Optional) The name of the connection. Changing this updates the name of the existing connection.`,
				},
				resource.Attribute{
					Name:        "tenant_id",
					Description: `(Optional) The owner of the connection. Required if admin wants to create a connection for another project. Changing this creates a new connection.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `(Optional) The human-readable description for the connection. Changing this updates the description of the existing connection.`,
				},
				resource.Attribute{
					Name:        "admin_state_up",
					Description: `(Optional) The administrative state of the resource. Can either be up(true) or down(false). Changing this updates the administrative state of the existing connection.`,
				},
				resource.Attribute{
					Name:        "ikepolicy_id",
					Description: `(Required) The ID of the IKE policy. Changing this creates a new connection.`,
				},
				resource.Attribute{
					Name:        "vpnservice_id",
					Description: `(Required) The ID of the VPN service. Changing this creates a new connection.`,
				},
				resource.Attribute{
					Name:        "local_ep_group_id",
					Description: `(Optional) The ID for the endpoint group that contains private subnets for the local side of the connection. You must specify this parameter with the peer_ep_group_id parameter unless in backward- compatible mode where peer_cidrs is provided with a subnet_id for the VPN service. Changing this updates the existing connection.`,
				},
				resource.Attribute{
					Name:        "ipsecpolicy_id",
					Description: `(Required) The ID of the IPsec policy. Changing this creates a new connection.`,
				},
				resource.Attribute{
					Name:        "peer_id",
					Description: `(Required) The peer router identity for authentication. A valid value is an IPv4 address, IPv6 address, e-mail address, key ID, or FQDN. Typically, this value matches the peer_address value. Changing this updates the existing policy.`,
				},
				resource.Attribute{
					Name:        "peer_ep_group_id",
					Description: `(Optional) The ID for the endpoint group that contains private CIDRs in the form < net_address > / < prefix > for the peer side of the connection. You must specify this parameter with the local_ep_group_id parameter unless in backward-compatible mode where peer_cidrs is provided with a subnet_id for the VPN service.`,
				},
				resource.Attribute{
					Name:        "local_id",
					Description: `(Optional) An ID to be used instead of the external IP address for a virtual router used in traffic between instances on different networks in east-west traffic. Most often, local ID would be domain name, email address, etc. If this is not configured then the external IP address will be used as the ID.`,
				},
				resource.Attribute{
					Name:        "peer_address",
					Description: `(Required) The peer gateway public IPv4 or IPv6 address or FQDN.`,
				},
				resource.Attribute{
					Name:        "psk",
					Description: `(Required) The pre-shared key. A valid value is any string.`,
				},
				resource.Attribute{
					Name:        "initiator",
					Description: `(Optional) A valid value is response-only or bi-directional. Default is bi-directional.`,
				},
				resource.Attribute{
					Name:        "peer_cidrs",
					Description: `(Optional) Unique list of valid peer private CIDRs in the form < net_address > / < prefix > .`,
				},
				resource.Attribute{
					Name:        "dpd",
					Description: `(Optional) A dictionary with dead peer detection (DPD) protocol controls. - ` + "`" + `action` + "`" + ` - (Optional) The dead peer detection (DPD) action. A valid value is clear, hold, restart, disabled, or restart-by-peer. Default value is hold. - ` + "`" + `timeout` + "`" + ` - (Optional) The dead peer detection (DPD) timeout in seconds. A valid value is a positive integer that is greater than the DPD interval value. Default is 120. - ` + "`" + `interval` + "`" + ` - (Optional) The dead peer detection (DPD) interval, in seconds. A valid value is a positive integer. Default is 30.`,
				},
				resource.Attribute{
					Name:        "mtu",
					Description: `(Optional) The maximum transmission unit (MTU) value to address fragmentation. Minimum value is 68 for IPv4, and 1280 for IPv6.`,
				},
				resource.Attribute{
					Name:        "value_specs",
					Description: `(Optional) Map of additional options. ## Attributes Reference The following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "tenant_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "admin_state_up",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "dpd",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "psk",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "initiator",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "peer_address",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "peer_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "peer_cidrs",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "mtu",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "local_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "peer_ep_group_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "ipsecpolicy_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "vpnservice_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "ikepolicy_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "value_specs",
					Description: `See Argument Reference above. ## Import Site Connections can be imported using the ` + "`" + `id` + "`" + `, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_vpnaas_site_connection_v2.conn_1 832cb7f3-59fe-40cf-8f64-8350ffc03272 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "tenant_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "admin_state_up",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "dpd",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "psk",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "initiator",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "peer_address",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "peer_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "peer_cidrs",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "mtu",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "local_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "peer_ep_group_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "ipsecpolicy_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "vpnservice_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "ikepolicy_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "value_specs",
					Description: `See Argument Reference above. ## Import Site Connections can be imported using the ` + "`" + `id` + "`" + `, e.g. ` + "`" + `` + "`" + `` + "`" + ` $ terraform import openstack_vpnaas_site_connection_v2.conn_1 832cb7f3-59fe-40cf-8f64-8350ffc03272 ` + "`" + `` + "`" + `` + "`" + ``,
				},
			},
		},
	}

	resourcesMap = map[string]int{

		"openstack_bgpvpn_network_associate_v2":              0,
		"openstack_bgpvpn_port_associate_v2":                 1,
		"openstack_bgpvpn_router_associate_v2":               2,
		"openstack_bgpvpn_v2":                                3,
		"openstack_blockstorage_qos_association_v3":          4,
		"openstack_blockstorage_qos_v3":                      5,
		"openstack_blockstorage_quotaset_v3":                 6,
		"openstack_blockstorage_volume_attach_v3":            7,
		"openstack_blockstorage_volume_type_access_v3":       8,
		"openstack_blockstorage_volume_type_v3":              9,
		"openstack_blockstorage_volume_v3":                   10,
		"openstack_compute_aggregate_v2":                     11,
		"openstack_compute_flavor_access_v2":                 12,
		"openstack_compute_flavor_v2":                        13,
		"openstack_compute_instance_v2":                      14,
		"openstack_compute_interface_attach_v2":              15,
		"openstack_compute_keypair_v2":                       16,
		"openstack_compute_quotaset_v2":                      17,
		"openstack_compute_servergroup_v2":                   18,
		"openstack_compute_volume_attach_v2":                 19,
		"openstack_containerinfra_cluster_v1":                20,
		"openstack_containerinfra_clustertemplate_v1":        21,
		"openstack_containerinfra_nodegroup_v1":              22,
		"openstack_db_configuration_v1":                      23,
		"openstack_db_database_v1":                           24,
		"openstack_db_instance_v1":                           25,
		"openstack_db_user_v1":                               26,
		"openstack_dns_quota_v2":                             27,
		"openstack_dns_recordset_v2":                         28,
		"openstack_dns_transfer_accept_v2":                   29,
		"openstack_dns_transfer_request_v2":                  30,
		"openstack_dns_zone_share_v2":                        31,
		"openstack_dns_zone_v2":                              32,
		"openstack_fw_group_v2":                              33,
		"openstack_fw_policy_v2":                             34,
		"openstack_fw_rule_v2":                               35,
		"openstack_identity_application_credential_v3":       36,
		"openstack_identity_ec2_credential_v3":               37,
		"openstack_identity_endpoint_v3":                     38,
		"openstack_identity_group_v3":                        39,
		"openstack_identity_inherit_role_assignment_v3":      40,
		"openstack_identity_limit_v3":                        41,
		"openstack_identity_project_v3":                      42,
		"openstack_identity_registered_limit_v3":             43,
		"openstack_identity_role_assignment_v3":              44,
		"openstack_identity_role_v3":                         45,
		"openstack_identity_service_v3":                      46,
		"openstack_identity_user_membership_v3":              47,
		"openstack_identity_user_v3":                         48,
		"openstack_images_image_access_accept_v2":            49,
		"openstack_images_image_access_v2":                   50,
		"openstack_images_image_v2":                          51,
		"openstack_keymanager_container_v1":                  52,
		"openstack_keymanager_order_v1":                      53,
		"openstack_keymanager_secret_v1":                     54,
		"openstack_lb_flavor_v2":                             55,
		"openstack_lb_flavorprofile_v2":                      56,
		"openstack_lb_l7policy_v2":                           57,
		"openstack_lb_l7rule_v2":                             58,
		"openstack_lb_listener_v2":                           59,
		"openstack_lb_loadbalancer_v2":                       60,
		"openstack_lb_member_v2":                             61,
		"openstack_lb_members_v2":                            62,
		"openstack_lb_monitor_v2":                            63,
		"openstack_lb_pool_v2":                               64,
		"openstack_lb_quota_v2":                              65,
		"openstack_networking_address_group_v2":              66,
		"openstack_networking_addressscope_v2":               67,
		"openstack_networking_bgp_peer_v2":                   68,
		"openstack_networking_bgp_speaker_v2":                69,
		"openstack_networking_floatingip_associate_v2":       70,
		"openstack_networking_floatingip_v2":                 71,
		"openstack_networking_network_v2":                    72,
		"openstack_networking_port_secgroup_associate_v2":    73,
		"openstack_networking_port_v2":                       74,
		"openstack_networking_portforwarding_v2":             75,
		"openstack_networking_qos_bandwidth_limit_rule_v2":   76,
		"openstack_networking_qos_dscp_marking_rule_v2":      77,
		"openstack_networking_qos_minimum_bandwidth_rule_v2": 78,
		"openstack_networking_qos_policy_v2":                 79,
		"openstack_networking_quota_v2":                      80,
		"openstack_networking_rbac_policy_v2":                81,
		"openstack_networking_router_interface_v2":           82,
		"openstack_networking_router_route_v2":               83,
		"openstack_networking_router_routes_v2":              84,
		"openstack_networking_router_v2":                     85,
		"openstack_networking_secgroup_rule_v2":              86,
		"openstack_networking_secgroup_v2":                   87,
		"openstack_networking_segment_v2":                    88,
		"openstack_networking_subnet_route_v2":               89,
		"openstack_networking_subnet_v2":                     90,
		"openstack_networking_subnetpool_v2":                 91,
		"openstack_networking_trunk_v2":                      92,
		"openstack_objectstorage_account_v1":                 93,
		"openstack_objectstorage_container_v1":               94,
		"openstack_objectstorage_object_v1":                  95,
		"openstack_objectstorage_tempurl_v1":                 96,
		"openstack_orchestration_stack_v1":                   97,
		"openstack_sharedfilesystem_securityservice_v2":      98,
		"openstack_sharedfilesystem_share_access_v2":         99,
		"openstack_sharedfilesystem_share_v2":                100,
		"openstack_sharedfilesystem_sharenetwork_v2":         101,
		"openstack_taas_tap_mirror_v2":                       102,
		"openstack_vpnaas_endpoint_group_v2":                 103,
		"openstack_vpnaas_ike_policy_v2":                     104,
		"openstack_vpnaas_ipsec_policy_v2":                   105,
		"openstack_vpnaas_service_v2":                        106,
		"openstack_vpnaas_site_connection_v2":                107,
	}
)

func GetResource(r string) (*resource.Resource, error) {
	rs, ok := resourcesMap[r]
	if !ok {
		return nil, fmt.Errorf("resource %q not found", r)
	}
	return Resources[rs], nil
}
