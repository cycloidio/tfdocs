package openstack

import (
	"fmt"

	"github.com/cycloidio/tfdocs/resource"
)

var (
	DataSources = []*resource.Resource{

		&resource.Resource{
			Name:             "",
			Type:             "openstack_blockstorage_availability_zones_v3",
			Category:         "Block Storage / Cinder",
			ShortDescription: `Get a list of Block Storage availability zones from OpenStack`,
			Description:      ``,
			Keywords: []string{
				"block",
				"storage",
				"cinder",
				"blockstorage",
				"availability",
				"zones",
				"v3",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the Block Storage client. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used.`,
				},
				resource.Attribute{
					Name:        "state",
					Description: `(Optional) The ` + "`" + `state` + "`" + ` of the availability zones to match. Can either be ` + "`" + `available` + "`" + ` or ` + "`" + `unavailable` + "`" + `. Default is ` + "`" + `available` + "`" + `. ## Attributes Reference ` + "`" + `id` + "`" + ` is set to hash of the returned zone list. In addition, the following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "state",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "names",
					Description: `The names of the availability zones, ordered alphanumerically, that match the queried ` + "`" + `state` + "`" + `.`,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "state",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "names",
					Description: `The names of the availability zones, ordered alphanumerically, that match the queried ` + "`" + `state` + "`" + `.`,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_blockstorage_quotaset_v3",
			Category:         "Block Storage / Cinder",
			ShortDescription: `Get information on a BlockStorage Quotaset v3 of a project.`,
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
					Description: `(Optional) The region in which to obtain the V3 Blockstorage client. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `(Required) The id of the project to retrieve the quotaset. ## Attributes Reference The following attributes are exported:`,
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
					Description: `The number of volumes that are allowed.`,
				},
				resource.Attribute{
					Name:        "snapshots",
					Description: `The number of snapshots that are allowed.`,
				},
				resource.Attribute{
					Name:        "gigabytes",
					Description: `The size (GB) of volumes and snapshots that are allowed.`,
				},
				resource.Attribute{
					Name:        "per_volume_gigabytes",
					Description: `The size (GB) of volumes that are allowed for each volume.`,
				},
				resource.Attribute{
					Name:        "backups",
					Description: `The number of backups that are allowed.`,
				},
				resource.Attribute{
					Name:        "backup_gigabytes",
					Description: `The size (GB) of backups that are allowed.`,
				},
				resource.Attribute{
					Name:        "groups",
					Description: `The number of groups that are allowed.`,
				},
				resource.Attribute{
					Name:        "volume_type_quota",
					Description: `Map with gigabytes_{volume_type}, snapshots_{volume_type}, volumes_{volume_type} for each volume type.`,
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
					Description: `The number of volumes that are allowed.`,
				},
				resource.Attribute{
					Name:        "snapshots",
					Description: `The number of snapshots that are allowed.`,
				},
				resource.Attribute{
					Name:        "gigabytes",
					Description: `The size (GB) of volumes and snapshots that are allowed.`,
				},
				resource.Attribute{
					Name:        "per_volume_gigabytes",
					Description: `The size (GB) of volumes that are allowed for each volume.`,
				},
				resource.Attribute{
					Name:        "backups",
					Description: `The number of backups that are allowed.`,
				},
				resource.Attribute{
					Name:        "backup_gigabytes",
					Description: `The size (GB) of backups that are allowed.`,
				},
				resource.Attribute{
					Name:        "groups",
					Description: `The number of groups that are allowed.`,
				},
				resource.Attribute{
					Name:        "volume_type_quota",
					Description: `Map with gigabytes_{volume_type}, snapshots_{volume_type}, volumes_{volume_type} for each volume type.`,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_blockstorage_snapshot_v3",
			Category:         "Block Storage / Cinder",
			ShortDescription: `Get information on an OpenStack Snapshot.`,
			Description:      ``,
			Keywords: []string{
				"block",
				"storage",
				"cinder",
				"blockstorage",
				"snapshot",
				"v3",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V3 Block Storage client. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Optional) The name of the snapshot.`,
				},
				resource.Attribute{
					Name:        "status",
					Description: `(Optional) The status of the snapshot.`,
				},
				resource.Attribute{
					Name:        "volume_id",
					Description: `(Optional) The ID of the snapshot's volume.`,
				},
				resource.Attribute{
					Name:        "most_recent",
					Description: `(Optional) Pick the most recently created snapshot if there are multiple results. ## Attributes Reference The following attributes are exported:`,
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
					Name:        "status",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "volume_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `The snapshot's description.`,
				},
				resource.Attribute{
					Name:        "size",
					Description: `The size of the snapshot.`,
				},
				resource.Attribute{
					Name:        "metadata",
					Description: `The snapshot's metadata.`,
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
					Name:        "status",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "volume_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `The snapshot's description.`,
				},
				resource.Attribute{
					Name:        "size",
					Description: `The size of the snapshot.`,
				},
				resource.Attribute{
					Name:        "metadata",
					Description: `The snapshot's metadata.`,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_blockstorage_volume_v3",
			Category:         "Block Storage / Cinder",
			ShortDescription: `Get information on an OpenStack Volume.`,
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
					Description: `(Optional) The region in which to obtain the V3 Block Storage client. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Optional) The name of the volume.`,
				},
				resource.Attribute{
					Name:        "status",
					Description: `(Optional) The status of the volume.`,
				},
				resource.Attribute{
					Name:        "metadata",
					Description: `(Optional) Metadata key/value pairs associated with the volume. ## Attributes Reference ` + "`" + `id` + "`" + ` is set to the ID of the found volume. In addition, the following attributes are exported:`,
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
					Name:        "status",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "metadata",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "volume_type",
					Description: `The type of the volume.`,
				},
				resource.Attribute{
					Name:        "bootable",
					Description: `Indicates if the volume is bootable.`,
				},
				resource.Attribute{
					Name:        "size",
					Description: `The size of the volume in GBs.`,
				},
				resource.Attribute{
					Name:        "source_volume_id",
					Description: `The ID of the volume from which the current volume was created.`,
				},
				resource.Attribute{
					Name:        "host",
					Description: `The OpenStack host on which the volume is located.`,
				},
				resource.Attribute{
					Name:        "attachment",
					Description: `If a volume is attached to an instance, this attribute will display the Attachment ID, Instance ID, and the Device as the Instance sees it.`,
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
					Name:        "status",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "metadata",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "volume_type",
					Description: `The type of the volume.`,
				},
				resource.Attribute{
					Name:        "bootable",
					Description: `Indicates if the volume is bootable.`,
				},
				resource.Attribute{
					Name:        "size",
					Description: `The size of the volume in GBs.`,
				},
				resource.Attribute{
					Name:        "source_volume_id",
					Description: `The ID of the volume from which the current volume was created.`,
				},
				resource.Attribute{
					Name:        "host",
					Description: `The OpenStack host on which the volume is located.`,
				},
				resource.Attribute{
					Name:        "attachment",
					Description: `If a volume is attached to an instance, this attribute will display the Attachment ID, Instance ID, and the Device as the Instance sees it.`,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_compute_aggregate_v2",
			Category:         "Compute / Nova",
			ShortDescription: `Get information on Openstack Host Aggregate`,
			Description:      ``,
			Keywords: []string{
				"compute",
				"nova",
				"aggregate",
				"v2",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V2 Compute client. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Required) The name of the host aggregate. ## Attributes Reference ` + "`" + `id` + "`" + ` is set to the ID of the found Host Aggregate. In addition, the following attributes are exported:`,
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
					Name:        "zone",
					Description: `Availability zone of the Host Aggregate`,
				},
				resource.Attribute{
					Name:        "metadata",
					Description: `Metadata of the Host Aggregate`,
				},
				resource.Attribute{
					Name:        "hosts",
					Description: `List of Hypervisors contained in the Host Aggregate`,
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
					Name:        "zone",
					Description: `Availability zone of the Host Aggregate`,
				},
				resource.Attribute{
					Name:        "metadata",
					Description: `Metadata of the Host Aggregate`,
				},
				resource.Attribute{
					Name:        "hosts",
					Description: `List of Hypervisors contained in the Host Aggregate`,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_compute_availability_zones_v2",
			Category:         "Compute / Nova",
			ShortDescription: `Get a list of availability zones from OpenStack`,
			Description:      ``,
			Keywords: []string{
				"compute",
				"nova",
				"availability",
				"zones",
				"v2",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The ` + "`" + `region` + "`" + ` to fetch availability zones from, defaults to the provider's ` + "`" + `region` + "`" + ``,
				},
				resource.Attribute{
					Name:        "state",
					Description: `(Optional) The ` + "`" + `state` + "`" + ` of the availability zones to match, default ("available"). ## Attributes Reference ` + "`" + `id` + "`" + ` is set to hash of the returned zone list. In addition, the following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "names",
					Description: `The names of the availability zones, ordered alphanumerically, that match the queried ` + "`" + `state` + "`" + ``,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "names",
					Description: `The names of the availability zones, ordered alphanumerically, that match the queried ` + "`" + `state` + "`" + ``,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_compute_flavor_v2",
			Category:         "Compute / Nova",
			ShortDescription: `Get information on an OpenStack Flavor.`,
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
					Description: `(Optional) The region in which to obtain the V2 Compute client. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used.`,
				},
				resource.Attribute{
					Name:        "flavor_id",
					Description: `(Optional) The ID of the flavor. Conflicts with the ` + "`" + `name` + "`" + `, ` + "`" + `min_ram` + "`" + ` and ` + "`" + `min_disk` + "`" + ``,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Optional) The name of the flavor. Conflicts with the ` + "`" + `flavor_id` + "`" + `.`,
				},
				resource.Attribute{
					Name:        "min_ram",
					Description: `(Optional) The minimum amount of RAM (in megabytes). Conflicts with the ` + "`" + `flavor_id` + "`" + `.`,
				},
				resource.Attribute{
					Name:        "ram",
					Description: `(Optional) The exact amount of RAM (in megabytes).`,
				},
				resource.Attribute{
					Name:        "min_disk",
					Description: `(Optional) The minimum amount of disk (in gigabytes). Conflicts with the ` + "`" + `flavor_id` + "`" + `.`,
				},
				resource.Attribute{
					Name:        "disk",
					Description: `(Optional) The exact amount of disk (in gigabytes).`,
				},
				resource.Attribute{
					Name:        "vcpus",
					Description: `(Optional) The amount of VCPUs.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `(Optional) The description of the flavor.`,
				},
				resource.Attribute{
					Name:        "swap",
					Description: `(Optional) The amount of swap (in gigabytes).`,
				},
				resource.Attribute{
					Name:        "rx_tx_factor",
					Description: `(Optional) The ` + "`" + `rx_tx_factor` + "`" + ` of the flavor.`,
				},
				resource.Attribute{
					Name:        "is_public",
					Description: `(Optional) The flavor visibility. ## Attributes Reference ` + "`" + `id` + "`" + ` is set to the ID of the found flavor. In addition, the following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "extra_specs",
					Description: `Key/Value pairs of metadata for the flavor.`,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "extra_specs",
					Description: `Key/Value pairs of metadata for the flavor.`,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_compute_hypervisor_v2",
			Category:         "Compute / Nova",
			ShortDescription: `Get information on Openstack Hypervisor`,
			Description:      ``,
			Keywords: []string{
				"compute",
				"nova",
				"hypervisor",
				"v2",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V2 Compute client. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used.`,
				},
				resource.Attribute{
					Name:        "hostname",
					Description: `(Optional) The hostname of the hypervisor. ## Attributes Reference ` + "`" + `id` + "`" + ` is set to the ID of the found Hypervisor. In addition, the following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "hostname",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "host_ip",
					Description: `The IP address of the Hypervisor`,
				},
				resource.Attribute{
					Name:        "state",
					Description: `The state of the hypervisor (` + "`" + `up` + "`" + ` or ` + "`" + `down` + "`" + `)`,
				},
				resource.Attribute{
					Name:        "status",
					Description: `The status of the hypervisor (` + "`" + `enabled` + "`" + ` or ` + "`" + `disabled` + "`" + `)`,
				},
				resource.Attribute{
					Name:        "type",
					Description: `The type of the hypervisor (example: ` + "`" + `QEMU` + "`" + `)`,
				},
				resource.Attribute{
					Name:        "vcpus",
					Description: `The number of virtual CPUs the hypervisor can provide`,
				},
				resource.Attribute{
					Name:        "memory",
					Description: `The number in MegaBytes of memory the hypervisor can provide`,
				},
				resource.Attribute{
					Name:        "disk",
					Description: `The amount in GigaBytes of local storage the hypervisor can provide`,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "hostname",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "host_ip",
					Description: `The IP address of the Hypervisor`,
				},
				resource.Attribute{
					Name:        "state",
					Description: `The state of the hypervisor (` + "`" + `up` + "`" + ` or ` + "`" + `down` + "`" + `)`,
				},
				resource.Attribute{
					Name:        "status",
					Description: `The status of the hypervisor (` + "`" + `enabled` + "`" + ` or ` + "`" + `disabled` + "`" + `)`,
				},
				resource.Attribute{
					Name:        "type",
					Description: `The type of the hypervisor (example: ` + "`" + `QEMU` + "`" + `)`,
				},
				resource.Attribute{
					Name:        "vcpus",
					Description: `The number of virtual CPUs the hypervisor can provide`,
				},
				resource.Attribute{
					Name:        "memory",
					Description: `The number in MegaBytes of memory the hypervisor can provide`,
				},
				resource.Attribute{
					Name:        "disk",
					Description: `The amount in GigaBytes of local storage the hypervisor can provide`,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_compute_instance_v2",
			Category:         "Compute / Nova",
			ShortDescription: `Get information on an OpenStack Instance`,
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
					Description: `(Optional) The region in which to obtain the V2 Compute client. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used.`,
				},
				resource.Attribute{
					Name:        "id",
					Description: `(Required) The UUID of the instance ## Attributes Reference In addition to the above, the following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `The name of the server.`,
				},
				resource.Attribute{
					Name:        "image_id",
					Description: `The image ID used to create the server.`,
				},
				resource.Attribute{
					Name:        "image_name",
					Description: `The image name used to create the server.`,
				},
				resource.Attribute{
					Name:        "flavor_id",
					Description: `The flavor ID used to create the server.`,
				},
				resource.Attribute{
					Name:        "flavor_name",
					Description: `The flavor name used to create the server.`,
				},
				resource.Attribute{
					Name:        "user_data",
					Description: `The user data added when the server was created.`,
				},
				resource.Attribute{
					Name:        "security_groups",
					Description: `An array of security group names associated with this server.`,
				},
				resource.Attribute{
					Name:        "availability_zone",
					Description: `The availability zone of this server.`,
				},
				resource.Attribute{
					Name:        "network",
					Description: `An array of maps, detailed below.`,
				},
				resource.Attribute{
					Name:        "access_ip_v4",
					Description: `The first IPv4 address assigned to this server.`,
				},
				resource.Attribute{
					Name:        "access_ip_v6",
					Description: `The first IPv6 address assigned to this server.`,
				},
				resource.Attribute{
					Name:        "key_pair",
					Description: `The name of the key pair assigned to this server.`,
				},
				resource.Attribute{
					Name:        "tags",
					Description: `A set of string tags assigned to this server.`,
				},
				resource.Attribute{
					Name:        "metadata",
					Description: `A set of key/value pairs made available to the server.`,
				},
				resource.Attribute{
					Name:        "created",
					Description: `The creation time of the instance.`,
				},
				resource.Attribute{
					Name:        "updated",
					Description: `The time when the instance was last updated. The ` + "`" + `network` + "`" + ` block is defined as:`,
				},
				resource.Attribute{
					Name:        "uuid",
					Description: `The UUID of the network`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `The name of the network`,
				},
				resource.Attribute{
					Name:        "fixed_ip_v4",
					Description: `The IPv4 address assigned to this network port.`,
				},
				resource.Attribute{
					Name:        "fixed_ip_v6",
					Description: `The IPv6 address assigned to this network port.`,
				},
				resource.Attribute{
					Name:        "port",
					Description: `The port UUID for this network`,
				},
				resource.Attribute{
					Name:        "mac",
					Description: `The MAC address assigned to this network interface.`,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `The name of the server.`,
				},
				resource.Attribute{
					Name:        "image_id",
					Description: `The image ID used to create the server.`,
				},
				resource.Attribute{
					Name:        "image_name",
					Description: `The image name used to create the server.`,
				},
				resource.Attribute{
					Name:        "flavor_id",
					Description: `The flavor ID used to create the server.`,
				},
				resource.Attribute{
					Name:        "flavor_name",
					Description: `The flavor name used to create the server.`,
				},
				resource.Attribute{
					Name:        "user_data",
					Description: `The user data added when the server was created.`,
				},
				resource.Attribute{
					Name:        "security_groups",
					Description: `An array of security group names associated with this server.`,
				},
				resource.Attribute{
					Name:        "availability_zone",
					Description: `The availability zone of this server.`,
				},
				resource.Attribute{
					Name:        "network",
					Description: `An array of maps, detailed below.`,
				},
				resource.Attribute{
					Name:        "access_ip_v4",
					Description: `The first IPv4 address assigned to this server.`,
				},
				resource.Attribute{
					Name:        "access_ip_v6",
					Description: `The first IPv6 address assigned to this server.`,
				},
				resource.Attribute{
					Name:        "key_pair",
					Description: `The name of the key pair assigned to this server.`,
				},
				resource.Attribute{
					Name:        "tags",
					Description: `A set of string tags assigned to this server.`,
				},
				resource.Attribute{
					Name:        "metadata",
					Description: `A set of key/value pairs made available to the server.`,
				},
				resource.Attribute{
					Name:        "created",
					Description: `The creation time of the instance.`,
				},
				resource.Attribute{
					Name:        "updated",
					Description: `The time when the instance was last updated. The ` + "`" + `network` + "`" + ` block is defined as:`,
				},
				resource.Attribute{
					Name:        "uuid",
					Description: `The UUID of the network`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `The name of the network`,
				},
				resource.Attribute{
					Name:        "fixed_ip_v4",
					Description: `The IPv4 address assigned to this network port.`,
				},
				resource.Attribute{
					Name:        "fixed_ip_v6",
					Description: `The IPv6 address assigned to this network port.`,
				},
				resource.Attribute{
					Name:        "port",
					Description: `The port UUID for this network`,
				},
				resource.Attribute{
					Name:        "mac",
					Description: `The MAC address assigned to this network interface.`,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_compute_keypair_v2",
			Category:         "Compute / Nova",
			ShortDescription: `Get information on an OpenStack Keypair.`,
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
					Description: `(Optional) The region in which to obtain the V2 Compute client. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Required) The unique name of the keypair.`,
				},
				resource.Attribute{
					Name:        "user_id",
					Description: `(Optional) The user id of the owner of the key pair. This parameter can be specified only if the provider is configured to use the credentials of an OpenStack administrator. ## Attributes Reference The following attributes are exported:`,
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
					Name:        "user_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "fingerprint",
					Description: `The fingerprint of the OpenSSH key.`,
				},
				resource.Attribute{
					Name:        "public_key",
					Description: `The OpenSSH-formatted public key of the keypair.`,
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
					Name:        "user_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "fingerprint",
					Description: `The fingerprint of the OpenSSH key.`,
				},
				resource.Attribute{
					Name:        "public_key",
					Description: `The OpenSSH-formatted public key of the keypair.`,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_compute_limits_v2",
			Category:         "Compute / Nova",
			ShortDescription: `Get information on a Compute Limits of a project.`,
			Description:      ``,
			Keywords: []string{
				"compute",
				"nova",
				"limits",
				"v2",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V2 Compute client. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `(Required) The id of the project to retrieve the limits. ## Attributes Reference The following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "max_total_cores",
					Description: `The number of allowed server cores for the tenant.`,
				},
				resource.Attribute{
					Name:        "max_image_meta",
					Description: `The number of allowed metadata items for each image. Starting from version 2.39 this field is dropped from ‘os-limits’ response, because ‘image-metadata’ proxy API was deprecated. Available until version 2.38.`,
				},
				resource.Attribute{
					Name:        "max_server_meta",
					Description: `The number of allowed server groups for the tenant.`,
				},
				resource.Attribute{
					Name:        "max_personality",
					Description: `The number of allowed injected files for the tenant. Available until version 2.56.`,
				},
				resource.Attribute{
					Name:        "max_personality_size",
					Description: `The number of allowed bytes of content for each injected file. Available until version 2.56.`,
				},
				resource.Attribute{
					Name:        "max_total_keypairs",
					Description: `The number of allowed key pairs for the user.`,
				},
				resource.Attribute{
					Name:        "max_security_groups",
					Description: `The number of allowed security groups for the tenant. Available until version 2.35.`,
				},
				resource.Attribute{
					Name:        "max_security_group_rules",
					Description: `The number of allowed rules for each security group. Available until version 2.35.`,
				},
				resource.Attribute{
					Name:        "max_server_groups",
					Description: `The number of allowed server groups for the tenant.`,
				},
				resource.Attribute{
					Name:        "max_server_group_members",
					Description: `The number of allowed members for each server group.`,
				},
				resource.Attribute{
					Name:        "max_total_floating_ips",
					Description: `The number of allowed floating IP addresses for each tenant. Available until version 2.35.`,
				},
				resource.Attribute{
					Name:        "max_total_instances",
					Description: `The number of allowed servers for the tenant.`,
				},
				resource.Attribute{
					Name:        "max_total_ram_size",
					Description: `The number of allowed floating IP addresses for the tenant. Available until version 2.35.`,
				},
				resource.Attribute{
					Name:        "total_cores_used",
					Description: `The number of used server cores in the tenant.`,
				},
				resource.Attribute{
					Name:        "total_instances_used",
					Description: `The number of used server cores in the tenant.`,
				},
				resource.Attribute{
					Name:        "total_floating_ips_used",
					Description: `The number of used floating IP addresses in the tenant.`,
				},
				resource.Attribute{
					Name:        "total_ram_used",
					Description: `The amount of used server RAM in the tenant.`,
				},
				resource.Attribute{
					Name:        "total_security_groups_used",
					Description: `The number of used security groups in the tenant. Available until version 2.35.`,
				},
				resource.Attribute{
					Name:        "total_server_groups_used",
					Description: `The number of used server groups in each tenant.`,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "project_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "max_total_cores",
					Description: `The number of allowed server cores for the tenant.`,
				},
				resource.Attribute{
					Name:        "max_image_meta",
					Description: `The number of allowed metadata items for each image. Starting from version 2.39 this field is dropped from ‘os-limits’ response, because ‘image-metadata’ proxy API was deprecated. Available until version 2.38.`,
				},
				resource.Attribute{
					Name:        "max_server_meta",
					Description: `The number of allowed server groups for the tenant.`,
				},
				resource.Attribute{
					Name:        "max_personality",
					Description: `The number of allowed injected files for the tenant. Available until version 2.56.`,
				},
				resource.Attribute{
					Name:        "max_personality_size",
					Description: `The number of allowed bytes of content for each injected file. Available until version 2.56.`,
				},
				resource.Attribute{
					Name:        "max_total_keypairs",
					Description: `The number of allowed key pairs for the user.`,
				},
				resource.Attribute{
					Name:        "max_security_groups",
					Description: `The number of allowed security groups for the tenant. Available until version 2.35.`,
				},
				resource.Attribute{
					Name:        "max_security_group_rules",
					Description: `The number of allowed rules for each security group. Available until version 2.35.`,
				},
				resource.Attribute{
					Name:        "max_server_groups",
					Description: `The number of allowed server groups for the tenant.`,
				},
				resource.Attribute{
					Name:        "max_server_group_members",
					Description: `The number of allowed members for each server group.`,
				},
				resource.Attribute{
					Name:        "max_total_floating_ips",
					Description: `The number of allowed floating IP addresses for each tenant. Available until version 2.35.`,
				},
				resource.Attribute{
					Name:        "max_total_instances",
					Description: `The number of allowed servers for the tenant.`,
				},
				resource.Attribute{
					Name:        "max_total_ram_size",
					Description: `The number of allowed floating IP addresses for the tenant. Available until version 2.35.`,
				},
				resource.Attribute{
					Name:        "total_cores_used",
					Description: `The number of used server cores in the tenant.`,
				},
				resource.Attribute{
					Name:        "total_instances_used",
					Description: `The number of used server cores in the tenant.`,
				},
				resource.Attribute{
					Name:        "total_floating_ips_used",
					Description: `The number of used floating IP addresses in the tenant.`,
				},
				resource.Attribute{
					Name:        "total_ram_used",
					Description: `The amount of used server RAM in the tenant.`,
				},
				resource.Attribute{
					Name:        "total_security_groups_used",
					Description: `The number of used security groups in the tenant. Available until version 2.35.`,
				},
				resource.Attribute{
					Name:        "total_server_groups_used",
					Description: `The number of used server groups in each tenant.`,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_compute_quotaset_v2",
			Category:         "Compute / Nova",
			ShortDescription: `Get information on a Compute Quotaset of a project.`,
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
					Description: `(Optional) The region in which to obtain the V2 Compute client. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `(Required) The id of the project to retrieve the quotaset. ## Attributes Reference The following attributes are exported:`,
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
					Name:        "cores",
					Description: `The number of allowed server cores.`,
				},
				resource.Attribute{
					Name:        "instances",
					Description: `The number of allowed servers.`,
				},
				resource.Attribute{
					Name:        "key_pairs",
					Description: `The number of allowed key pairs for each user.`,
				},
				resource.Attribute{
					Name:        "metadata_items",
					Description: `The number of allowed metadata items for each server.`,
				},
				resource.Attribute{
					Name:        "ram",
					Description: `The amount of allowed server RAM, in MiB.`,
				},
				resource.Attribute{
					Name:        "server_groups",
					Description: `The number of allowed server groups.`,
				},
				resource.Attribute{
					Name:        "server_group_members",
					Description: `The number of allowed members for each server group.`,
				},
				resource.Attribute{
					Name:        "fixed_ips",
					Description: `The number of allowed fixed IP addresses. Available until version 2.35.`,
				},
				resource.Attribute{
					Name:        "floating_ips",
					Description: `The number of allowed floating IP addresses. Available until version 2.35.`,
				},
				resource.Attribute{
					Name:        "security_group_rules",
					Description: `The number of allowed rules for each security group. Available until version 2.35.`,
				},
				resource.Attribute{
					Name:        "security_groups",
					Description: `The number of allowed security groups. Available until version 2.35.`,
				},
				resource.Attribute{
					Name:        "injected_file_content_bytes",
					Description: `The number of allowed bytes of content for each injected file. Available until version 2.56.`,
				},
				resource.Attribute{
					Name:        "injected_file_path_bytes",
					Description: `The number of allowed bytes for each injected file path. Available until version 2.56.`,
				},
				resource.Attribute{
					Name:        "injected_files",
					Description: `The number of allowed injected files. Available until version 2.56.`,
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
					Name:        "cores",
					Description: `The number of allowed server cores.`,
				},
				resource.Attribute{
					Name:        "instances",
					Description: `The number of allowed servers.`,
				},
				resource.Attribute{
					Name:        "key_pairs",
					Description: `The number of allowed key pairs for each user.`,
				},
				resource.Attribute{
					Name:        "metadata_items",
					Description: `The number of allowed metadata items for each server.`,
				},
				resource.Attribute{
					Name:        "ram",
					Description: `The amount of allowed server RAM, in MiB.`,
				},
				resource.Attribute{
					Name:        "server_groups",
					Description: `The number of allowed server groups.`,
				},
				resource.Attribute{
					Name:        "server_group_members",
					Description: `The number of allowed members for each server group.`,
				},
				resource.Attribute{
					Name:        "fixed_ips",
					Description: `The number of allowed fixed IP addresses. Available until version 2.35.`,
				},
				resource.Attribute{
					Name:        "floating_ips",
					Description: `The number of allowed floating IP addresses. Available until version 2.35.`,
				},
				resource.Attribute{
					Name:        "security_group_rules",
					Description: `The number of allowed rules for each security group. Available until version 2.35.`,
				},
				resource.Attribute{
					Name:        "security_groups",
					Description: `The number of allowed security groups. Available until version 2.35.`,
				},
				resource.Attribute{
					Name:        "injected_file_content_bytes",
					Description: `The number of allowed bytes of content for each injected file. Available until version 2.56.`,
				},
				resource.Attribute{
					Name:        "injected_file_path_bytes",
					Description: `The number of allowed bytes for each injected file path. Available until version 2.56.`,
				},
				resource.Attribute{
					Name:        "injected_files",
					Description: `The number of allowed injected files. Available until version 2.56.`,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_compute_servergroup_v2",
			Category:         "Compute / Nova",
			ShortDescription: `Get information on an OpenStack server group.`,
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
					Description: `(Optional) The region in which to obtain the V2 Compute client. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Required) The name of the server group. ## Attributes Reference ` + "`" + `id` + "`" + ` is set to the ID of the found server group. In addition, the following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "user_id",
					Description: `User ID of the server group.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `Project ID of the server group.`,
				},
				resource.Attribute{
					Name:        "policies",
					Description: `Policy name associated with the server group.`,
				},
				resource.Attribute{
					Name:        "rules",
					Description: `Rules which are applied to specified policy.`,
				},
				resource.Attribute{
					Name:        "members",
					Description: `The instances that are part of this server group.`,
				},
				resource.Attribute{
					Name:        "metadata",
					Description: `Metadata of the server group.`,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "user_id",
					Description: `User ID of the server group.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `Project ID of the server group.`,
				},
				resource.Attribute{
					Name:        "policies",
					Description: `Policy name associated with the server group.`,
				},
				resource.Attribute{
					Name:        "rules",
					Description: `Rules which are applied to specified policy.`,
				},
				resource.Attribute{
					Name:        "members",
					Description: `The instances that are part of this server group.`,
				},
				resource.Attribute{
					Name:        "metadata",
					Description: `Metadata of the server group.`,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_containerinfra_cluster_v1",
			Category:         "Container Infra / Magnum",
			ShortDescription: `Get information on an OpenStack Magnum cluster.`,
			Description:      ``,
			Keywords: []string{
				"container",
				"infra",
				"magnum",
				"containerinfra",
				"cluster",
				"v1",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V1 Container Infra client. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Required) The name of the cluster. ## Attributes Reference ` + "`" + `id` + "`" + ` is set to the ID of the found cluster. In addition, the following attributes are exported:`,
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
					Description: `The project of the cluster.`,
				},
				resource.Attribute{
					Name:        "user_id",
					Description: `The user of the cluster.`,
				},
				resource.Attribute{
					Name:        "created_at",
					Description: `The time at which cluster was created.`,
				},
				resource.Attribute{
					Name:        "updated_at",
					Description: `The time at which cluster was updated.`,
				},
				resource.Attribute{
					Name:        "api_address",
					Description: `COE API address.`,
				},
				resource.Attribute{
					Name:        "coe_version",
					Description: `COE software version.`,
				},
				resource.Attribute{
					Name:        "cluster_template_id",
					Description: `The UUID of the V1 Container Infra cluster template.`,
				},
				resource.Attribute{
					Name:        "create_timeout",
					Description: `The timeout (in minutes) for creating the cluster.`,
				},
				resource.Attribute{
					Name:        "discovery_url",
					Description: `The URL used for cluster node discovery.`,
				},
				resource.Attribute{
					Name:        "docker_volume_size",
					Description: `The size (in GB) of the Docker volume.`,
				},
				resource.Attribute{
					Name:        "flavor",
					Description: `The flavor for the nodes of the cluster.`,
				},
				resource.Attribute{
					Name:        "master_flavor",
					Description: `The flavor for the master nodes.`,
				},
				resource.Attribute{
					Name:        "keypair",
					Description: `The name of the Compute service SSH keypair.`,
				},
				resource.Attribute{
					Name:        "labels",
					Description: `The list of key value pairs representing additional properties of the cluster.`,
				},
				resource.Attribute{
					Name:        "master_count",
					Description: `The number of master nodes for the cluster.`,
				},
				resource.Attribute{
					Name:        "master_lb_enabled",
					Description: `Whether a load balancer is created for the master cluster nodes.`,
				},
				resource.Attribute{
					Name:        "node_count",
					Description: `The number of nodes for the cluster.`,
				},
				resource.Attribute{
					Name:        "fixed_network",
					Description: `The fixed network that is attached to the cluster.`,
				},
				resource.Attribute{
					Name:        "fixed_subnet",
					Description: `The fixed subnet that is attached to the cluster.`,
				},
				resource.Attribute{
					Name:        "master_addresses",
					Description: `IP addresses of the master node of the cluster.`,
				},
				resource.Attribute{
					Name:        "node_addresses",
					Description: `IP addresses of the node of the cluster.`,
				},
				resource.Attribute{
					Name:        "stack_id",
					Description: `UUID of the Orchestration service stack.`,
				},
				resource.Attribute{
					Name:        "kubeconfig",
					Description: `The Kubernetes cluster's credentials`,
				},
				resource.Attribute{
					Name:        "raw_config",
					Description: `The raw kubeconfig file`,
				},
				resource.Attribute{
					Name:        "host",
					Description: `The cluster's API server URL`,
				},
				resource.Attribute{
					Name:        "cluster_ca_certificate",
					Description: `The cluster's CA certificate`,
				},
				resource.Attribute{
					Name:        "client_key",
					Description: `The client's RSA key`,
				},
				resource.Attribute{
					Name:        "client_certificate",
					Description: `The client's certificate`,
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
					Description: `The project of the cluster.`,
				},
				resource.Attribute{
					Name:        "user_id",
					Description: `The user of the cluster.`,
				},
				resource.Attribute{
					Name:        "created_at",
					Description: `The time at which cluster was created.`,
				},
				resource.Attribute{
					Name:        "updated_at",
					Description: `The time at which cluster was updated.`,
				},
				resource.Attribute{
					Name:        "api_address",
					Description: `COE API address.`,
				},
				resource.Attribute{
					Name:        "coe_version",
					Description: `COE software version.`,
				},
				resource.Attribute{
					Name:        "cluster_template_id",
					Description: `The UUID of the V1 Container Infra cluster template.`,
				},
				resource.Attribute{
					Name:        "create_timeout",
					Description: `The timeout (in minutes) for creating the cluster.`,
				},
				resource.Attribute{
					Name:        "discovery_url",
					Description: `The URL used for cluster node discovery.`,
				},
				resource.Attribute{
					Name:        "docker_volume_size",
					Description: `The size (in GB) of the Docker volume.`,
				},
				resource.Attribute{
					Name:        "flavor",
					Description: `The flavor for the nodes of the cluster.`,
				},
				resource.Attribute{
					Name:        "master_flavor",
					Description: `The flavor for the master nodes.`,
				},
				resource.Attribute{
					Name:        "keypair",
					Description: `The name of the Compute service SSH keypair.`,
				},
				resource.Attribute{
					Name:        "labels",
					Description: `The list of key value pairs representing additional properties of the cluster.`,
				},
				resource.Attribute{
					Name:        "master_count",
					Description: `The number of master nodes for the cluster.`,
				},
				resource.Attribute{
					Name:        "master_lb_enabled",
					Description: `Whether a load balancer is created for the master cluster nodes.`,
				},
				resource.Attribute{
					Name:        "node_count",
					Description: `The number of nodes for the cluster.`,
				},
				resource.Attribute{
					Name:        "fixed_network",
					Description: `The fixed network that is attached to the cluster.`,
				},
				resource.Attribute{
					Name:        "fixed_subnet",
					Description: `The fixed subnet that is attached to the cluster.`,
				},
				resource.Attribute{
					Name:        "master_addresses",
					Description: `IP addresses of the master node of the cluster.`,
				},
				resource.Attribute{
					Name:        "node_addresses",
					Description: `IP addresses of the node of the cluster.`,
				},
				resource.Attribute{
					Name:        "stack_id",
					Description: `UUID of the Orchestration service stack.`,
				},
				resource.Attribute{
					Name:        "kubeconfig",
					Description: `The Kubernetes cluster's credentials`,
				},
				resource.Attribute{
					Name:        "raw_config",
					Description: `The raw kubeconfig file`,
				},
				resource.Attribute{
					Name:        "host",
					Description: `The cluster's API server URL`,
				},
				resource.Attribute{
					Name:        "cluster_ca_certificate",
					Description: `The cluster's CA certificate`,
				},
				resource.Attribute{
					Name:        "client_key",
					Description: `The client's RSA key`,
				},
				resource.Attribute{
					Name:        "client_certificate",
					Description: `The client's certificate`,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_containerinfra_clustertemplate_v1",
			Category:         "Container Infra / Magnum",
			ShortDescription: `Get information on an OpenStack Magnum cluster template.`,
			Description:      ``,
			Keywords: []string{
				"container",
				"infra",
				"magnum",
				"containerinfra",
				"clustertemplate",
				"v1",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V1 Container Infra client. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Required) The name of the cluster template. ## Attributes Reference ` + "`" + `id` + "`" + ` is set to the ID of the found cluster template. In addition, the following attributes are exported:`,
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
					Description: `The project of the cluster template.`,
				},
				resource.Attribute{
					Name:        "user_id",
					Description: `The user of the cluster template.`,
				},
				resource.Attribute{
					Name:        "created_at",
					Description: `The time at which cluster template was created.`,
				},
				resource.Attribute{
					Name:        "updated_at",
					Description: `The time at which cluster template was updated.`,
				},
				resource.Attribute{
					Name:        "apiserver_port",
					Description: `The API server port for the Container Orchestration Engine for this cluster template.`,
				},
				resource.Attribute{
					Name:        "coe",
					Description: `The Container Orchestration Engine for this cluster template.`,
				},
				resource.Attribute{
					Name:        "cluster_distro",
					Description: `The distro for the cluster (fedora-atomic, coreos, etc.).`,
				},
				resource.Attribute{
					Name:        "dns_nameserver",
					Description: `Address of the DNS nameserver that is used in nodes of the cluster.`,
				},
				resource.Attribute{
					Name:        "docker_storage_driver",
					Description: `Docker storage driver. Changing this updates the Docker storage driver of the existing cluster template.`,
				},
				resource.Attribute{
					Name:        "docker_volume_size",
					Description: `The size (in GB) of the Docker volume.`,
				},
				resource.Attribute{
					Name:        "external_network_id",
					Description: `The ID of the external network that will be used for the cluster.`,
				},
				resource.Attribute{
					Name:        "fixed_network",
					Description: `The fixed network that will be attached to the cluster.`,
				},
				resource.Attribute{
					Name:        "fixed_subnet",
					Description: `=The fixed subnet that will be attached to the cluster.`,
				},
				resource.Attribute{
					Name:        "flavor",
					Description: `The flavor for the nodes of the cluster.`,
				},
				resource.Attribute{
					Name:        "master_flavor",
					Description: `The flavor for the master nodes.`,
				},
				resource.Attribute{
					Name:        "floating_ip_enabled",
					Description: `Indicates whether created cluster should create IP floating IP for every node or not.`,
				},
				resource.Attribute{
					Name:        "http_proxy",
					Description: `The address of a proxy for receiving all HTTP requests and relay them.`,
				},
				resource.Attribute{
					Name:        "https_proxy",
					Description: `The address of a proxy for receiving all HTTPS requests and relay them.`,
				},
				resource.Attribute{
					Name:        "image",
					Description: `The reference to an image that is used for nodes of the cluster.`,
				},
				resource.Attribute{
					Name:        "insecure_registry",
					Description: `The insecure registry URL for the cluster template.`,
				},
				resource.Attribute{
					Name:        "keypair_id",
					Description: `The name of the Compute service SSH keypair.`,
				},
				resource.Attribute{
					Name:        "labels",
					Description: `The list of key value pairs representing additional properties of the cluster template.`,
				},
				resource.Attribute{
					Name:        "master_lb_enabled",
					Description: `Indicates whether created cluster should has a loadbalancer for master nodes or not.`,
				},
				resource.Attribute{
					Name:        "network_driver",
					Description: `The name of the driver for the container network.`,
				},
				resource.Attribute{
					Name:        "no_proxy",
					Description: `A comma-separated list of IP addresses that shouldn't be used in the cluster.`,
				},
				resource.Attribute{
					Name:        "public",
					Description: `Indicates whether cluster template should be public.`,
				},
				resource.Attribute{
					Name:        "registry_enabled",
					Description: `Indicates whether Docker registry is enabled in the cluster.`,
				},
				resource.Attribute{
					Name:        "server_type",
					Description: `The server type for the cluster template.`,
				},
				resource.Attribute{
					Name:        "tls_disabled",
					Description: `Indicates whether the TLS should be disabled in the cluster.`,
				},
				resource.Attribute{
					Name:        "volume_driver",
					Description: `The name of the driver that is used for the volumes of the cluster nodes.`,
				},
				resource.Attribute{
					Name:        "hidden",
					Description: `Indicates whether the ClusterTemplate is hidden or not.`,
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
					Description: `The project of the cluster template.`,
				},
				resource.Attribute{
					Name:        "user_id",
					Description: `The user of the cluster template.`,
				},
				resource.Attribute{
					Name:        "created_at",
					Description: `The time at which cluster template was created.`,
				},
				resource.Attribute{
					Name:        "updated_at",
					Description: `The time at which cluster template was updated.`,
				},
				resource.Attribute{
					Name:        "apiserver_port",
					Description: `The API server port for the Container Orchestration Engine for this cluster template.`,
				},
				resource.Attribute{
					Name:        "coe",
					Description: `The Container Orchestration Engine for this cluster template.`,
				},
				resource.Attribute{
					Name:        "cluster_distro",
					Description: `The distro for the cluster (fedora-atomic, coreos, etc.).`,
				},
				resource.Attribute{
					Name:        "dns_nameserver",
					Description: `Address of the DNS nameserver that is used in nodes of the cluster.`,
				},
				resource.Attribute{
					Name:        "docker_storage_driver",
					Description: `Docker storage driver. Changing this updates the Docker storage driver of the existing cluster template.`,
				},
				resource.Attribute{
					Name:        "docker_volume_size",
					Description: `The size (in GB) of the Docker volume.`,
				},
				resource.Attribute{
					Name:        "external_network_id",
					Description: `The ID of the external network that will be used for the cluster.`,
				},
				resource.Attribute{
					Name:        "fixed_network",
					Description: `The fixed network that will be attached to the cluster.`,
				},
				resource.Attribute{
					Name:        "fixed_subnet",
					Description: `=The fixed subnet that will be attached to the cluster.`,
				},
				resource.Attribute{
					Name:        "flavor",
					Description: `The flavor for the nodes of the cluster.`,
				},
				resource.Attribute{
					Name:        "master_flavor",
					Description: `The flavor for the master nodes.`,
				},
				resource.Attribute{
					Name:        "floating_ip_enabled",
					Description: `Indicates whether created cluster should create IP floating IP for every node or not.`,
				},
				resource.Attribute{
					Name:        "http_proxy",
					Description: `The address of a proxy for receiving all HTTP requests and relay them.`,
				},
				resource.Attribute{
					Name:        "https_proxy",
					Description: `The address of a proxy for receiving all HTTPS requests and relay them.`,
				},
				resource.Attribute{
					Name:        "image",
					Description: `The reference to an image that is used for nodes of the cluster.`,
				},
				resource.Attribute{
					Name:        "insecure_registry",
					Description: `The insecure registry URL for the cluster template.`,
				},
				resource.Attribute{
					Name:        "keypair_id",
					Description: `The name of the Compute service SSH keypair.`,
				},
				resource.Attribute{
					Name:        "labels",
					Description: `The list of key value pairs representing additional properties of the cluster template.`,
				},
				resource.Attribute{
					Name:        "master_lb_enabled",
					Description: `Indicates whether created cluster should has a loadbalancer for master nodes or not.`,
				},
				resource.Attribute{
					Name:        "network_driver",
					Description: `The name of the driver for the container network.`,
				},
				resource.Attribute{
					Name:        "no_proxy",
					Description: `A comma-separated list of IP addresses that shouldn't be used in the cluster.`,
				},
				resource.Attribute{
					Name:        "public",
					Description: `Indicates whether cluster template should be public.`,
				},
				resource.Attribute{
					Name:        "registry_enabled",
					Description: `Indicates whether Docker registry is enabled in the cluster.`,
				},
				resource.Attribute{
					Name:        "server_type",
					Description: `The server type for the cluster template.`,
				},
				resource.Attribute{
					Name:        "tls_disabled",
					Description: `Indicates whether the TLS should be disabled in the cluster.`,
				},
				resource.Attribute{
					Name:        "volume_driver",
					Description: `The name of the driver that is used for the volumes of the cluster nodes.`,
				},
				resource.Attribute{
					Name:        "hidden",
					Description: `Indicates whether the ClusterTemplate is hidden or not.`,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_containerinfra_nodegroup_v1",
			Category:         "Container Infra / Magnum",
			ShortDescription: `Get information on an OpenStack Magnum node group.`,
			Description:      ``,
			Keywords: []string{
				"container",
				"infra",
				"magnum",
				"containerinfra",
				"nodegroup",
				"v1",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V1 Container Infra client. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used.`,
				},
				resource.Attribute{
					Name:        "cluster_id",
					Description: `(Required) The name of the OpenStack Magnum cluster.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Required) The name of the node group. ## Attributes Reference ` + "`" + `id` + "`" + ` is set to the ID of the found node group. In addition, the following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `The project of the node group.`,
				},
				resource.Attribute{
					Name:        "created_at",
					Description: `The time at which the node group was created.`,
				},
				resource.Attribute{
					Name:        "updated_at",
					Description: `The time at which the node group was updated.`,
				},
				resource.Attribute{
					Name:        "docker_volume_size",
					Description: `The size (in GB) of the Docker volume.`,
				},
				resource.Attribute{
					Name:        "labels",
					Description: `The list of key value pairs representing additional properties of the node group.`,
				},
				resource.Attribute{
					Name:        "role",
					Description: `The role of the node group.`,
				},
				resource.Attribute{
					Name:        "node_count",
					Description: `The number of nodes for the node group.`,
				},
				resource.Attribute{
					Name:        "min_node_count",
					Description: `The minimum number of nodes for the node group.`,
				},
				resource.Attribute{
					Name:        "max_node_count",
					Description: `The maximum number of nodes for the node group.`,
				},
				resource.Attribute{
					Name:        "image",
					Description: `The reference to an image that is used for nodes of the node group.`,
				},
				resource.Attribute{
					Name:        "flavor",
					Description: `The flavor for the nodes of the node group.`,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `The project of the node group.`,
				},
				resource.Attribute{
					Name:        "created_at",
					Description: `The time at which the node group was created.`,
				},
				resource.Attribute{
					Name:        "updated_at",
					Description: `The time at which the node group was updated.`,
				},
				resource.Attribute{
					Name:        "docker_volume_size",
					Description: `The size (in GB) of the Docker volume.`,
				},
				resource.Attribute{
					Name:        "labels",
					Description: `The list of key value pairs representing additional properties of the node group.`,
				},
				resource.Attribute{
					Name:        "role",
					Description: `The role of the node group.`,
				},
				resource.Attribute{
					Name:        "node_count",
					Description: `The number of nodes for the node group.`,
				},
				resource.Attribute{
					Name:        "min_node_count",
					Description: `The minimum number of nodes for the node group.`,
				},
				resource.Attribute{
					Name:        "max_node_count",
					Description: `The maximum number of nodes for the node group.`,
				},
				resource.Attribute{
					Name:        "image",
					Description: `The reference to an image that is used for nodes of the node group.`,
				},
				resource.Attribute{
					Name:        "flavor",
					Description: `The flavor for the nodes of the node group.`,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_dns_zone_share_v2",
			Category:         "DNS / Designate",
			ShortDescription: `Data source for retrieving shared DNS zone in the OpenStack DNS Service (Designate V2).`,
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
					Description: `(Optional) The region in which to obtain the V2 DNS client. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used. Changing this creates a new DNS zone share data source.`,
				},
				resource.Attribute{
					Name:        "zone_id",
					Description: `(Required) The ID of the DNS zone for which to get share.`,
				},
				resource.Attribute{
					Name:        "share_id",
					Description: `(Optional) The ID of the DNS zone share to retrieve. If provided, the data source returns only the share with this ID.`,
				},
				resource.Attribute{
					Name:        "all_projects",
					Description: `(Optional) If set to ` + "`" + `true` + "`" + `, the data source will search across all projects. If set to ` + "`" + `false` + "`" + `, it will only search within the current project. Defaults to ` + "`" + `false` + "`" + `.`,
				},
				resource.Attribute{
					Name:        "target_project_id",
					Description: `(Optional) If provided, the data source returns the share with this target project ID.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `(Optional) The owner project ID. If omitted, it is derived from the zone share details. ## Attributes Reference ` + "`" + `id` + "`" + ` is set to the ID of the found DNS share. In addition, the following attributes are exported:`,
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
					Name:        "share_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "all_projects",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "target_project_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "share_id",
					Description: `The ID of the zone share.`,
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
					Name:        "share_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "all_projects",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "target_project_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "share_id",
					Description: `The ID of the zone share.`,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_dns_zone_v2",
			Category:         "DNS / Designate",
			ShortDescription: `Get information on an OpenStack DNS Zone.`,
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
					Description: `(Optional) The region in which to obtain the V2 DNS client. A DNS client is needed to retrieve zone ids. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Optional) The name of the zone.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `(Optional) The ID of the project the DNS zone is obtained from, sets ` + "`" + `X-Auth-Sudo-Tenant-ID` + "`" + ` header (requires an assigned user role in target project)`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `(Optional) A description of the zone.`,
				},
				resource.Attribute{
					Name:        "email",
					Description: `(Optional) The email contact for the zone record.`,
				},
				resource.Attribute{
					Name:        "status",
					Description: `(Optional) The zone's status.`,
				},
				resource.Attribute{
					Name:        "ttl",
					Description: `(Optional) The time to live (TTL) of the zone.`,
				},
				resource.Attribute{
					Name:        "type",
					Description: `(Optional) The type of the zone. Can either be ` + "`" + `PRIMARY` + "`" + ` or ` + "`" + `SECONDARY` + "`" + `.`,
				},
				resource.Attribute{
					Name:        "all_projects",
					Description: `(Optional) Try to obtain zone ID by listing all projects (requires admin role by default, depends on your policy configuration) ## Attributes Reference ` + "`" + `id` + "`" + ` is set to the ID of the found zone. In addition, the following attributes are exported:`,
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
					Name:        "email",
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
					Name:        "status",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "attributes",
					Description: `Attributes of the DNS Service scheduler.`,
				},
				resource.Attribute{
					Name:        "masters",
					Description: `An array of master DNS servers. When ` + "`" + `type` + "`" + ` is ` + "`" + `SECONDARY` + "`" + `.`,
				},
				resource.Attribute{
					Name:        "created_at",
					Description: `The time the zone was created.`,
				},
				resource.Attribute{
					Name:        "updated_at",
					Description: `The time the zone was last updated.`,
				},
				resource.Attribute{
					Name:        "transferred_at",
					Description: `The time the zone was transferred.`,
				},
				resource.Attribute{
					Name:        "version",
					Description: `The version of the zone.`,
				},
				resource.Attribute{
					Name:        "serial",
					Description: `The serial number of the zone.`,
				},
				resource.Attribute{
					Name:        "pool_id",
					Description: `The ID of the pool hosting the zone.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `The project ID that owns the zone.`,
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
					Name:        "email",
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
					Name:        "status",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "attributes",
					Description: `Attributes of the DNS Service scheduler.`,
				},
				resource.Attribute{
					Name:        "masters",
					Description: `An array of master DNS servers. When ` + "`" + `type` + "`" + ` is ` + "`" + `SECONDARY` + "`" + `.`,
				},
				resource.Attribute{
					Name:        "created_at",
					Description: `The time the zone was created.`,
				},
				resource.Attribute{
					Name:        "updated_at",
					Description: `The time the zone was last updated.`,
				},
				resource.Attribute{
					Name:        "transferred_at",
					Description: `The time the zone was transferred.`,
				},
				resource.Attribute{
					Name:        "version",
					Description: `The version of the zone.`,
				},
				resource.Attribute{
					Name:        "serial",
					Description: `The serial number of the zone.`,
				},
				resource.Attribute{
					Name:        "pool_id",
					Description: `The ID of the pool hosting the zone.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `The project ID that owns the zone.`,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_fw_group_v2",
			Category:         "FWaaS / Neutron",
			ShortDescription: `Get information on an OpenStack Firewall Group V2.`,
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
					Description: `(Optional) The region in which to obtain the V2 Neutron client. A Neutron client is needed to retrieve firewall group ids. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Optional) The name of the firewall group.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `(Optional) Human-readable description of the firewall group.`,
				},
				resource.Attribute{
					Name:        "group_id",
					Description: `(Optional) The ID of the firewall group.`,
				},
				resource.Attribute{
					Name:        "tenant_id",
					Description: `(Optional) - This argument conflicts and is interchangeable with ` + "`" + `project_id` + "`" + `. The owner of the firewall group.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `(Optional) - This argument conflicts and is interchangeable with ` + "`" + `tenant_id` + "`" + `. The owner of the firewall group.`,
				},
				resource.Attribute{
					Name:        "shared",
					Description: `(Optional) The sharing status of the firewall group.`,
				},
				resource.Attribute{
					Name:        "admin_state_up",
					Description: `(Optional) Administrative up/down status for the firewall group.`,
				},
				resource.Attribute{
					Name:        "ingress_firewall_policy_id",
					Description: `(Optional) The ingress policy ID of the firewall group.`,
				},
				resource.Attribute{
					Name:        "egress_firewall_policy_id",
					Description: `(Optional) The egress policy ID of the firewall group.`,
				},
				resource.Attribute{
					Name:        "status",
					Description: `(Optional) Enabled status for the firewall group. ## Attributes Reference The following attributes are exported:`,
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
					Name:        "group_id",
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
					Name:        "shared",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "admin_state_up",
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
					Name:        "ports",
					Description: `Ports associated with the firewall group.`,
				},
				resource.Attribute{
					Name:        "status",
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
					Name:        "description",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "group_id",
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
					Name:        "shared",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "admin_state_up",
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
					Name:        "ports",
					Description: `Ports associated with the firewall group.`,
				},
				resource.Attribute{
					Name:        "status",
					Description: `See Argument Reference above.`,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_fw_policy_v2",
			Category:         "FWaaS / Neutron",
			ShortDescription: `Get information on an OpenStack Firewall Policy V2.`,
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
					Description: `(Optional) The region in which to obtain the V2 Neutron client. A Neutron client is needed to retrieve firewall policy ids. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Optional) The name of the firewall policy.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `(Optional) Human-readable description of the policy.`,
				},
				resource.Attribute{
					Name:        "policy_id",
					Description: `(Optional) The ID of the firewall policy.`,
				},
				resource.Attribute{
					Name:        "tenant_id",
					Description: `(Optional) - This argument conflicts and is interchangeable with ` + "`" + `project_id` + "`" + `. The owner of the firewall policy.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `(Optional) - This argument conflicts and is interchangeable with ` + "`" + `tenant_id` + "`" + `. The owner of the firewall policy.`,
				},
				resource.Attribute{
					Name:        "shared",
					Description: `(Optional) Whether this policy is shared across all projects.`,
				},
				resource.Attribute{
					Name:        "audited",
					Description: `(Optional) Whether this policy has been audited. ## Attributes Reference The following attributes are exported:`,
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
					Name:        "policy_id",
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
					Name:        "shared",
					Description: `The sharing status of the firewall policy.`,
				},
				resource.Attribute{
					Name:        "audited",
					Description: `The audit status of the firewall policy.`,
				},
				resource.Attribute{
					Name:        "rules",
					Description: `The array of one or more firewall rules that comprise the policy.`,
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
					Name:        "policy_id",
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
					Name:        "shared",
					Description: `The sharing status of the firewall policy.`,
				},
				resource.Attribute{
					Name:        "audited",
					Description: `The audit status of the firewall policy.`,
				},
				resource.Attribute{
					Name:        "rules",
					Description: `The array of one or more firewall rules that comprise the policy.`,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_fw_rule_v2",
			Category:         "FWaaS / Neutron",
			ShortDescription: `Get information on an OpenStack Firewall Rule V2.`,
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
					Description: `(Optional) The region in which to obtain the V2 Neutron client. A Neutron client is needed to retrieve firewall policy ids. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used.`,
				},
				resource.Attribute{
					Name:        "rule_id",
					Description: `(Optional) The ID of the firewall rule.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Optional) The name of the firewall rule.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `(Optional) The description of the firewall rule.`,
				},
				resource.Attribute{
					Name:        "tenant_id",
					Description: `(Optional) - This argument conflicts and is interchangeable with ` + "`" + `project_id` + "`" + `. The owner of the firewall rule.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `(Optional) - This argument conflicts and is interchangeable with ` + "`" + `tenant_id` + "`" + `. The owner of the firewall rule.`,
				},
				resource.Attribute{
					Name:        "protocol",
					Description: `(Optional) The protocol type on which the firewall rule operates.`,
				},
				resource.Attribute{
					Name:        "action",
					Description: `(Optional) Action to be taken when the firewall rule matches.`,
				},
				resource.Attribute{
					Name:        "ip_version",
					Description: `(Optional) IP version, either 4 (default) or 6.`,
				},
				resource.Attribute{
					Name:        "source_ip_address",
					Description: `(Optional) The source IP address on which the firewall rule operates.`,
				},
				resource.Attribute{
					Name:        "source_port",
					Description: `(Optional) The source port on which the firewall rule operates.`,
				},
				resource.Attribute{
					Name:        "destination_ip_address",
					Description: `(Optional) The destination IP address on which the firewall rule operates.`,
				},
				resource.Attribute{
					Name:        "destination_port",
					Description: `(Optional) The destination port on which the firewall rule operates.`,
				},
				resource.Attribute{
					Name:        "shared",
					Description: `The sharing status of the firewall policy.`,
				},
				resource.Attribute{
					Name:        "enabled",
					Description: `Enabled status for the firewall rule. ## Attributes Reference The following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "rule_id",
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
					Name:        "source_port",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "destination_ip_address",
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
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "firewall_policy_id",
					Description: `The ID of the firewall policy the rule belongs to.`,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "rule_id",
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
					Name:        "source_port",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "destination_ip_address",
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
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "firewall_policy_id",
					Description: `The ID of the firewall policy the rule belongs to.`,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_identity_auth_scope_v3",
			Category:         "Identity / Keystone",
			ShortDescription: `Get authentication information from the current authenticated scope.`,
			Description:      ``,
			Keywords: []string{
				"identity",
				"keystone",
				"auth",
				"scope",
				"v3",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "name",
					Description: `(Required) The name of the scope. This is an arbitrary name which is only used as a unique identifier so an actual token isn't used as the ID.`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V3 Identity client. A Identity client is needed to retrieve tokens IDs. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used.`,
				},
				resource.Attribute{
					Name:        "set_token_id",
					Description: `(Optional) A boolean argument that determines whether to export the current auth scope token ID. When set to ` + "`" + `true` + "`" + `, the ` + "`" + `token_id` + "`" + ` attribute will contain an unencrypted token that can be used for further API calls.`,
				},
				resource.Attribute{
					Name:        "user_name",
					Description: `The username of the scope.`,
				},
				resource.Attribute{
					Name:        "user_id",
					Description: `The user ID the of the scope.`,
				},
				resource.Attribute{
					Name:        "user_domain_name",
					Description: `The domain name of the user.`,
				},
				resource.Attribute{
					Name:        "user_domain_id",
					Description: `The domain ID of the user.`,
				},
				resource.Attribute{
					Name:        "domain_name",
					Description: `The domain name of the scope.`,
				},
				resource.Attribute{
					Name:        "domain_id",
					Description: `The domain ID of the scope.`,
				},
				resource.Attribute{
					Name:        "project_name",
					Description: `The project name of the scope.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `The project ID of the scope.`,
				},
				resource.Attribute{
					Name:        "project_domain_name",
					Description: `The domain name of the project.`,
				},
				resource.Attribute{
					Name:        "project_domain_id",
					Description: `The domain ID of the project.`,
				},
				resource.Attribute{
					Name:        "token_id",
					Description: `The token ID of the scope.`,
				},
				resource.Attribute{
					Name:        "roles",
					Description: `A list of roles in the current scope. See reference below.`,
				},
				resource.Attribute{
					Name:        "service_catalog",
					Description: `A list of service catalog entries returned with the token. The ` + "`" + `roles` + "`" + ` block contains:`,
				},
				resource.Attribute{
					Name:        "role_id",
					Description: `The ID of the role.`,
				},
				resource.Attribute{
					Name:        "role_name",
					Description: `The name of the role. The ` + "`" + `service_catalog` + "`" + ` block contains:`,
				},
				resource.Attribute{
					Name:        "id",
					Description: `The ID of the service.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `The name of the service.`,
				},
				resource.Attribute{
					Name:        "type",
					Description: `The type of the service.`,
				},
				resource.Attribute{
					Name:        "endpoints",
					Description: `A list of endpoints for the service. The ` + "`" + `endpoints` + "`" + ` block contains:`,
				},
				resource.Attribute{
					Name:        "id",
					Description: `The ID of the endpoint.`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `The region of the endpoint.`,
				},
				resource.Attribute{
					Name:        "region_id",
					Description: `The region ID of the endpoint.`,
				},
				resource.Attribute{
					Name:        "interface",
					Description: `The interface of the endpoint.`,
				},
				resource.Attribute{
					Name:        "url",
					Description: `The URL of the endpoint.`,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "user_name",
					Description: `The username of the scope.`,
				},
				resource.Attribute{
					Name:        "user_id",
					Description: `The user ID the of the scope.`,
				},
				resource.Attribute{
					Name:        "user_domain_name",
					Description: `The domain name of the user.`,
				},
				resource.Attribute{
					Name:        "user_domain_id",
					Description: `The domain ID of the user.`,
				},
				resource.Attribute{
					Name:        "domain_name",
					Description: `The domain name of the scope.`,
				},
				resource.Attribute{
					Name:        "domain_id",
					Description: `The domain ID of the scope.`,
				},
				resource.Attribute{
					Name:        "project_name",
					Description: `The project name of the scope.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `The project ID of the scope.`,
				},
				resource.Attribute{
					Name:        "project_domain_name",
					Description: `The domain name of the project.`,
				},
				resource.Attribute{
					Name:        "project_domain_id",
					Description: `The domain ID of the project.`,
				},
				resource.Attribute{
					Name:        "token_id",
					Description: `The token ID of the scope.`,
				},
				resource.Attribute{
					Name:        "roles",
					Description: `A list of roles in the current scope. See reference below.`,
				},
				resource.Attribute{
					Name:        "service_catalog",
					Description: `A list of service catalog entries returned with the token. The ` + "`" + `roles` + "`" + ` block contains:`,
				},
				resource.Attribute{
					Name:        "role_id",
					Description: `The ID of the role.`,
				},
				resource.Attribute{
					Name:        "role_name",
					Description: `The name of the role. The ` + "`" + `service_catalog` + "`" + ` block contains:`,
				},
				resource.Attribute{
					Name:        "id",
					Description: `The ID of the service.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `The name of the service.`,
				},
				resource.Attribute{
					Name:        "type",
					Description: `The type of the service.`,
				},
				resource.Attribute{
					Name:        "endpoints",
					Description: `A list of endpoints for the service. The ` + "`" + `endpoints` + "`" + ` block contains:`,
				},
				resource.Attribute{
					Name:        "id",
					Description: `The ID of the endpoint.`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `The region of the endpoint.`,
				},
				resource.Attribute{
					Name:        "region_id",
					Description: `The region ID of the endpoint.`,
				},
				resource.Attribute{
					Name:        "interface",
					Description: `The interface of the endpoint.`,
				},
				resource.Attribute{
					Name:        "url",
					Description: `The URL of the endpoint.`,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_identity_endpoint_v3",
			Category:         "Identity / Keystone",
			ShortDescription: `Get information on an OpenStack Endpoint.`,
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
					Description: `(Optional) The name of the endpoint.`,
				},
				resource.Attribute{
					Name:        "endpoint_region",
					Description: `(Optional) The region the endpoint is assigned to. The ` + "`" + `region` + "`" + ` and ` + "`" + `endpoint_region` + "`" + ` can be different.`,
				},
				resource.Attribute{
					Name:        "service_id",
					Description: `(Optional) The service id this endpoint belongs to.`,
				},
				resource.Attribute{
					Name:        "service_name",
					Description: `(Optional) The service name of the endpoint.`,
				},
				resource.Attribute{
					Name:        "service_type",
					Description: `(Optional) The service type of the endpoint.`,
				},
				resource.Attribute{
					Name:        "interface",
					Description: `(Optional) The endpoint interface. Valid values are ` + "`" + `public` + "`" + `, ` + "`" + `internal` + "`" + `, and ` + "`" + `admin` + "`" + `. Default value is ` + "`" + `public` + "`" + ` ## Attributes Reference ` + "`" + `id` + "`" + ` is set to the ID of the found endpoint. In addition, the following attributes are exported:`,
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
					Name:        "service_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "service_name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "service_type",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "interface",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "url",
					Description: `The endpoint URL.`,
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
					Name:        "service_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "service_name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "service_type",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "interface",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "url",
					Description: `The endpoint URL.`,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_identity_group_v3",
			Category:         "Identity / Keystone",
			ShortDescription: `Get information on an OpenStack Group.`,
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
					Name:        "domain_id",
					Description: `(Optional) The domain the group belongs to.`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V3 Keystone client. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used. ## Attributes Reference ` + "`" + `id` + "`" + ` is set to the ID of the found group. In addition, the following attributes are exported:`,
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
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `A description of the group.`,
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
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `A description of the group.`,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_identity_project_ids_v3",
			Category:         "Identity / Keystone",
			ShortDescription: `Provides a list of OpenStack Project IDs.`,
			Description:      ``,
			Keywords: []string{
				"identity",
				"keystone",
				"project",
				"ids",
				"v3",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V3 Keystone client. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Optional) The name of the project. Cannot be used simultaneously with ` + "`" + `name_regex` + "`" + `.`,
				},
				resource.Attribute{
					Name:        "name_regex",
					Description: `(Optional) The regular expression of the name of the project. Cannot be used simultaneously with ` + "`" + `name` + "`" + `. Unlike filtering by ` + "`" + `name` + "`" + ` the ` + "`" + `name_regex` + "`" + ` filtering does by client on the result of OpenStack search query.`,
				},
				resource.Attribute{
					Name:        "domain_id",
					Description: `(Optional) The domain projects belongs to.`,
				},
				resource.Attribute{
					Name:        "enabled",
					Description: `(Optional) Whether the project is enabled or disabled. Valid values are ` + "`" + `true` + "`" + ` and ` + "`" + `false` + "`" + `. Default is ` + "`" + `true` + "`" + `.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Optional) The name of the project.`,
				},
				resource.Attribute{
					Name:        "parent_id",
					Description: `(Optional) The parent of the project.`,
				},
				resource.Attribute{
					Name:        "tags",
					Description: `(Optional) Tags for the project. ## Attributes Reference ` + "`" + `ids` + "`" + ` is set to the list of Openstack Project IDs.`,
				},
			},
			Attributes: []resource.Attribute{},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_identity_project_v3",
			Category:         "Identity / Keystone",
			ShortDescription: `Get information on an OpenStack Project.`,
			Description:      ``,
			Keywords: []string{
				"identity",
				"keystone",
				"project",
				"v3",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V3 Keystone client. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used.`,
				},
				resource.Attribute{
					Name:        "domain_id",
					Description: `(Optional) The domain this project belongs to.`,
				},
				resource.Attribute{
					Name:        "enabled",
					Description: `(Optional) Whether the project is enabled or disabled. Valid values are ` + "`" + `true` + "`" + ` and ` + "`" + `false` + "`" + `.`,
				},
				resource.Attribute{
					Name:        "is_domain",
					Description: `(Optional) Whether this project is a domain. Valid values are ` + "`" + `true` + "`" + ` and ` + "`" + `false` + "`" + `.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Optional) The name of the project.`,
				},
				resource.Attribute{
					Name:        "parent_id",
					Description: `(Optional) The parent of this project.`,
				},
				resource.Attribute{
					Name:        "tags",
					Description: `(Optional) Tags for the project.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `(Optional) The id of the project. Conflicts with any of the above arguments. ## Attributes Reference ` + "`" + `id` + "`" + ` is set to the ID of the found project. In addition, the following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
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
					Name:        "project_id",
					Description: `See Argument Reference above.`,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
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
					Name:        "project_id",
					Description: `See Argument Reference above.`,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_identity_role_v3",
			Category:         "Identity / Keystone",
			ShortDescription: `Get information on an OpenStack Role.`,
			Description:      ``,
			Keywords: []string{
				"identity",
				"keystone",
				"role",
				"v3",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V3 Keystone client. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Required) The name of the role.`,
				},
				resource.Attribute{
					Name:        "domain_id",
					Description: `(Optional) The domain the role belongs to. ## Attributes Reference ` + "`" + `id` + "`" + ` is set to the ID of the found role. In addition, the following attributes are exported:`,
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
					Name:        "domain_id",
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
					Name:        "domain_id",
					Description: `See Argument Reference above.`,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_identity_service_v3",
			Category:         "Identity / Keystone",
			ShortDescription: `Get information on an OpenStack Service.`,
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
					Description: `(Optional) The service name.`,
				},
				resource.Attribute{
					Name:        "type",
					Description: `(Optional) The service type.`,
				},
				resource.Attribute{
					Name:        "enabled",
					Description: `(Optional) The service status. ## Attributes Reference ` + "`" + `id` + "`" + ` is set to the ID of the found service. In addition, the following attributes are exported:`,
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
					Description: `The service description.`,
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
					Description: `The service description.`,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_identity_user_v3",
			Category:         "Identity / Keystone",
			ShortDescription: `Get information on an OpenStack User.`,
			Description:      ``,
			Keywords: []string{
				"identity",
				"keystone",
				"user",
				"v3",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V3 Keystone client. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used.`,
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
					Name:        "idp_id",
					Description: `(Optional) The identity provider ID of the user.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Optional) The name of the user.`,
				},
				resource.Attribute{
					Name:        "password_expires_at",
					Description: `(Optional) Query for expired passwords. See the [OpenStack API docs](https://developer.openstack.org/api-ref/identity/v3/#list-users) for more information on the query format.`,
				},
				resource.Attribute{
					Name:        "protocol_id",
					Description: `(Optional) The protocol ID of the user.`,
				},
				resource.Attribute{
					Name:        "unique_id",
					Description: `(Optional) The unique ID of the user. ## Attributes Reference The following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "default_project_id",
					Description: `See Argument Reference above.`,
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
					Name:        "idp_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "password_expires_at",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "protocol_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "unique_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `A description of the user.`,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "default_project_id",
					Description: `See Argument Reference above.`,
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
					Name:        "idp_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "password_expires_at",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "protocol_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "unique_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `A description of the user.`,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_images_image_ids_v2",
			Category:         "Images / Glance",
			ShortDescription: `Provides a list of Openstack Image IDs`,
			Description:      ``,
			Keywords: []string{
				"images",
				"glance",
				"image",
				"ids",
				"v2",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V2 Glance client. A Glance client is needed to create an Image that can be used with a compute instance. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used.`,
				},
				resource.Attribute{
					Name:        "member_status",
					Description: `(Optional) The status of the image. Must be one of "accepted", "pending", "rejected", or "all".`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Optional) The name of the image. Cannot be used simultaneously with ` + "`" + `name_regex` + "`" + `.`,
				},
				resource.Attribute{
					Name:        "name_regex",
					Description: `(Optional) The regular expressian of the name of the image. Cannot be used simultaneously with ` + "`" + `name` + "`" + `. Unlike filtering by ` + "`" + `name` + "`" + ` the ` + "`" + `name_regex` + "`" + ` filtering does by client on the result of OpenStack search query.`,
				},
				resource.Attribute{
					Name:        "owner",
					Description: `(Optional) The owner (UUID) of the image.`,
				},
				resource.Attribute{
					Name:        "properties",
					Description: `(Optional) a map of key/value pairs to match an image with. All specified properties must be matched. Unlike other options filtering by ` + "`" + `properties` + "`" + ` does by client on the result of OpenStack search query.`,
				},
				resource.Attribute{
					Name:        "size_min",
					Description: `(Optional) The minimum size (in bytes) of the image to return.`,
				},
				resource.Attribute{
					Name:        "size_max",
					Description: `(Optional) The maximum size (in bytes) of the image to return.`,
				},
				resource.Attribute{
					Name:        "sort",
					Description: `(Optional) Sorts the response by one or more attribute and sort direction combinations. You can also set multiple sort keys and directions. Default direction is ` + "`" + `desc` + "`" + `. Use the comma (,) character to separate multiple values. For example expression ` + "`" + `sort = "name:asc,status"` + "`" + ` sorts ascending by name and descending by status.`,
				},
				resource.Attribute{
					Name:        "tag",
					Description: `(Optional) Search for images with a specific tag.`,
				},
				resource.Attribute{
					Name:        "tags",
					Description: `(Optional) A list of tags required to be set on the image (all specified tags must be in the images tag list for it to be matched).`,
				},
				resource.Attribute{
					Name:        "visibility",
					Description: `(Optional) The visibility of the image. Must be one of "public", "private", "community", or "shared". Defaults to "private".`,
				},
				resource.Attribute{
					Name:        "hidden",
					Description: `(Optional) Whether or not the image is hidden from public list.`,
				},
				resource.Attribute{
					Name:        "container_format",
					Description: `(Optional) The container format of the image.`,
				},
				resource.Attribute{
					Name:        "disk_format",
					Description: `(Optional) The disk format of the image. ## Attributes Reference ` + "`" + `ids` + "`" + ` is set to the list of Openstack Image IDs.`,
				},
			},
			Attributes: []resource.Attribute{},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_images_image_v2",
			Category:         "Images / Glance",
			ShortDescription: `Get information on an OpenStack Image.`,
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
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V2 Glance client. A Glance client is needed to create an Image that can be used with a compute instance. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used.`,
				},
				resource.Attribute{
					Name:        "most_recent",
					Description: `(Optional) If more than one result is returned, use the most recent image.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Optional) The name of the image. Cannot be used simultaneously with ` + "`" + `name_regex` + "`" + `.`,
				},
				resource.Attribute{
					Name:        "name_regex",
					Description: `(Optional) The regular expressian of the name of the image. Cannot be used simultaneously with ` + "`" + `name` + "`" + `. Unlike filtering by ` + "`" + `name` + "`" + ` the ` + "`" + `name_regex` + "`" + ` filtering does by client on the result of OpenStack search query.`,
				},
				resource.Attribute{
					Name:        "owner",
					Description: `(Optional) The owner (UUID) of the image.`,
				},
				resource.Attribute{
					Name:        "properties",
					Description: `(Optional) a map of key/value pairs to match an image with. All specified properties must be matched. Unlike other options filtering by ` + "`" + `properties` + "`" + ` does by client on the result of OpenStack search query. Filtering is applied if server responce contains at least 2 images. In case there is only one image the ` + "`" + `properties` + "`" + ` ignores.`,
				},
				resource.Attribute{
					Name:        "size_min",
					Description: `(Optional) The minimum size (in bytes) of the image to return.`,
				},
				resource.Attribute{
					Name:        "size_max",
					Description: `(Optional) The maximum size (in bytes) of the image to return.`,
				},
				resource.Attribute{
					Name:        "sort",
					Description: `(Optional) Sorts the response by one or more attribute and sort direction combinations. You can also set multiple sort keys and directions. Default direction is ` + "`" + `desc` + "`" + `. Use the comma (,) character to separate multiple values. For example expression ` + "`" + `sort = "name:asc,status"` + "`" + ` sorts ascending by name and descending by status.`,
				},
				resource.Attribute{
					Name:        "tag",
					Description: `(Optional) Search for images with a specific tag.`,
				},
				resource.Attribute{
					Name:        "tags",
					Description: `(Optional) A list of tags required to be set on the image (all specified tags must be in the images tag list for it to be matched).`,
				},
				resource.Attribute{
					Name:        "visibility",
					Description: `(Optional) The visibility of the image. Must be one of "public", "private", "community", or "shared". Defaults to "private".`,
				},
				resource.Attribute{
					Name:        "hidden",
					Description: `(Optional) Whether or not the image is hidden from public list.`,
				},
				resource.Attribute{
					Name:        "member_status",
					Description: `(Optional) The status of the image. Must be one of "accepted", "pending", "rejected", or "all".`,
				},
				resource.Attribute{
					Name:        "container_format",
					Description: `(Optional) The container format of the image.`,
				},
				resource.Attribute{
					Name:        "disk_format",
					Description: `(Optional) The disk format of the image. ## Attributes Reference ` + "`" + `id` + "`" + ` is set to the ID of the found image. In addition, the following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "checksum",
					Description: `The checksum of the data associated with the image.`,
				},
				resource.Attribute{
					Name:        "created_at",
					Description: `The date the image was created.`,
				},
				resource.Attribute{
					Name:        "file",
					Description: `the trailing path after the glance endpoint that represent the location of the image or the path to retrieve it.`,
				},
				resource.Attribute{
					Name:        "metadata",
					Description: `The metadata associated with the image. Image metadata allow for meaningfully define the image properties and tags. See https://docs.openstack.org/glance/latest/user/metadefs-concepts.html.`,
				},
				resource.Attribute{
					Name:        "min_disk_gb",
					Description: `The minimum amount of disk space required to use the image.`,
				},
				resource.Attribute{
					Name:        "min_ram_mb",
					Description: `The minimum amount of ram required to use the image.`,
				},
				resource.Attribute{
					Name:        "properties",
					Description: `Freeform information about the image.`,
				},
				resource.Attribute{
					Name:        "protected",
					Description: `Whether or not the image is protected.`,
				},
				resource.Attribute{
					Name:        "schema",
					Description: `The path to the JSON-schema that represent the image`,
				},
				resource.Attribute{
					Name:        "size_bytes",
					Description: `The size of the image (in bytes).`,
				},
				resource.Attribute{
					Name:        "tags",
					Description: `The tags list of the image.`,
				},
				resource.Attribute{
					Name:        "updated_at",
					Description: `The date the image was last updated.`,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "checksum",
					Description: `The checksum of the data associated with the image.`,
				},
				resource.Attribute{
					Name:        "created_at",
					Description: `The date the image was created.`,
				},
				resource.Attribute{
					Name:        "file",
					Description: `the trailing path after the glance endpoint that represent the location of the image or the path to retrieve it.`,
				},
				resource.Attribute{
					Name:        "metadata",
					Description: `The metadata associated with the image. Image metadata allow for meaningfully define the image properties and tags. See https://docs.openstack.org/glance/latest/user/metadefs-concepts.html.`,
				},
				resource.Attribute{
					Name:        "min_disk_gb",
					Description: `The minimum amount of disk space required to use the image.`,
				},
				resource.Attribute{
					Name:        "min_ram_mb",
					Description: `The minimum amount of ram required to use the image.`,
				},
				resource.Attribute{
					Name:        "properties",
					Description: `Freeform information about the image.`,
				},
				resource.Attribute{
					Name:        "protected",
					Description: `Whether or not the image is protected.`,
				},
				resource.Attribute{
					Name:        "schema",
					Description: `The path to the JSON-schema that represent the image`,
				},
				resource.Attribute{
					Name:        "size_bytes",
					Description: `The size of the image (in bytes).`,
				},
				resource.Attribute{
					Name:        "tags",
					Description: `The tags list of the image.`,
				},
				resource.Attribute{
					Name:        "updated_at",
					Description: `The date the image was last updated.`,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_keymanager_container_v1",
			Category:         "Key Manager / Barbican",
			ShortDescription: `Get information on a V1 Barbican container resource within OpenStack.`,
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
					Description: `(Optional) The region in which to obtain the V1 KeyManager client. A KeyManager client is needed to fetch a container. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Optional) The Container name. ## Attributes Reference The following attributes are exported:`,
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
					Description: `The container type.`,
				},
				resource.Attribute{
					Name:        "secret_refs",
					Description: `A set of dictionaries containing references to secrets. The structure is described below.`,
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
					Description: `The list of the container consumers. The structure is described below.`,
				},
				resource.Attribute{
					Name:        "acl",
					Description: `The list of ACLs assigned to a container. The ` + "`" + `read` + "`" + ` structure is described below. The ` + "`" + `secret_refs` + "`" + ` block supports:`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `The name of the secret reference. The reference names must correspond the container type, more details are available [here](https://docs.openstack.org/barbican/stein/api/reference/containers.html).`,
				},
				resource.Attribute{
					Name:        "secret_ref",
					Description: `The secret reference / where to find the secret, URL. The ` + "`" + `consumers` + "`" + ` block supports:`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `The name of the consumer.`,
				},
				resource.Attribute{
					Name:        "url",
					Description: `The consumer URL. The ` + "`" + `acl` + "`" + ` ` + "`" + `read` + "`" + ` attribute supports:`,
				},
				resource.Attribute{
					Name:        "project_access",
					Description: `Whether the container is accessible project wide.`,
				},
				resource.Attribute{
					Name:        "users",
					Description: `The list of user IDs, which are allowed to access the container, when ` + "`" + `project_access` + "`" + ` is set to ` + "`" + `false` + "`" + `.`,
				},
				resource.Attribute{
					Name:        "created_at",
					Description: `The date the container ACL was created.`,
				},
				resource.Attribute{
					Name:        "updated_at",
					Description: `The date the container ACL was last updated.`,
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
					Description: `The container type.`,
				},
				resource.Attribute{
					Name:        "secret_refs",
					Description: `A set of dictionaries containing references to secrets. The structure is described below.`,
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
					Description: `The list of the container consumers. The structure is described below.`,
				},
				resource.Attribute{
					Name:        "acl",
					Description: `The list of ACLs assigned to a container. The ` + "`" + `read` + "`" + ` structure is described below. The ` + "`" + `secret_refs` + "`" + ` block supports:`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `The name of the secret reference. The reference names must correspond the container type, more details are available [here](https://docs.openstack.org/barbican/stein/api/reference/containers.html).`,
				},
				resource.Attribute{
					Name:        "secret_ref",
					Description: `The secret reference / where to find the secret, URL. The ` + "`" + `consumers` + "`" + ` block supports:`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `The name of the consumer.`,
				},
				resource.Attribute{
					Name:        "url",
					Description: `The consumer URL. The ` + "`" + `acl` + "`" + ` ` + "`" + `read` + "`" + ` attribute supports:`,
				},
				resource.Attribute{
					Name:        "project_access",
					Description: `Whether the container is accessible project wide.`,
				},
				resource.Attribute{
					Name:        "users",
					Description: `The list of user IDs, which are allowed to access the container, when ` + "`" + `project_access` + "`" + ` is set to ` + "`" + `false` + "`" + `.`,
				},
				resource.Attribute{
					Name:        "created_at",
					Description: `The date the container ACL was created.`,
				},
				resource.Attribute{
					Name:        "updated_at",
					Description: `The date the container ACL was last updated.`,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_keymanager_secret_v1",
			Category:         "Key Manager / Barbican",
			ShortDescription: `Get information on a V1 Barbican secret resource within OpenStack.`,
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
					Description: `(Optional) The region in which to obtain the V1 KeyManager client. A KeyManager client is needed to fetch a secret. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Optional) The Secret name.`,
				},
				resource.Attribute{
					Name:        "bit_length",
					Description: `(Optional) The Secret bit length.`,
				},
				resource.Attribute{
					Name:        "algorithm",
					Description: `(Optional) The Secret algorithm.`,
				},
				resource.Attribute{
					Name:        "mode",
					Description: `(Optional) The Secret mode.`,
				},
				resource.Attribute{
					Name:        "secret_type",
					Description: `(Optional) The Secret type. For more information see [Secret types](https://docs.openstack.org/barbican/latest/api/reference/secret_types.html).`,
				},
				resource.Attribute{
					Name:        "acl_only",
					Description: `(Optional) Select the Secret with an ACL that contains the user. Project scope is ignored. Defaults to ` + "`" + `false` + "`" + `.`,
				},
				resource.Attribute{
					Name:        "expiration_filter",
					Description: `(Optional) Date filter to select the Secret with expiration matching the specified criteria. See Date Filters below for more detail.`,
				},
				resource.Attribute{
					Name:        "created_at_filter",
					Description: `(Optional) Date filter to select the Secret with created matching the specified criteria. See Date Filters below for more detail.`,
				},
				resource.Attribute{
					Name:        "updated_at_filter",
					Description: `(Optional) Date filter to select the Secret with updated matching the specified criteria. See Date Filters below for more detail. ## Date Filters The values for the ` + "`" + `expiration_filter` + "`" + `, ` + "`" + `created_at_filter` + "`" + `, and ` + "`" + `updated_at_filter` + "`" + ` parameters are comma-separated lists of time stamps in RFC3339 format. The time stamps can be prefixed with any of these comparison operators:`,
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
					Name:        "acl_only",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "expiration_filter",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "created_at_filter",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "updated_at_filter",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "payload",
					Description: `The secret payload.`,
				},
				resource.Attribute{
					Name:        "payload_content_type",
					Description: `The Secret content type.`,
				},
				resource.Attribute{
					Name:        "payload_content_encoding",
					Description: `The Secret encoding.`,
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
					Name:        "expiration",
					Description: `The date the secret will expire.`,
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
					Name:        "metadata",
					Description: `The map of metadata, assigned on the secret, which has been explicitly and implicitly added.`,
				},
				resource.Attribute{
					Name:        "acl",
					Description: `The list of ACLs assigned to a secret. The ` + "`" + `read` + "`" + ` structure is described below. The ` + "`" + `acl` + "`" + ` ` + "`" + `read` + "`" + ` attribute supports:`,
				},
				resource.Attribute{
					Name:        "project_access",
					Description: `Whether the secret is accessible project wide.`,
				},
				resource.Attribute{
					Name:        "users",
					Description: `The list of user IDs, which are allowed to access the secret, when ` + "`" + `project_access` + "`" + ` is set to ` + "`" + `false` + "`" + `.`,
				},
				resource.Attribute{
					Name:        "created_at",
					Description: `The date the secret ACL was created.`,
				},
				resource.Attribute{
					Name:        "updated_at",
					Description: `The date the secret ACL was last updated.`,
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
					Name:        "acl_only",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "expiration_filter",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "created_at_filter",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "updated_at_filter",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "payload",
					Description: `The secret payload.`,
				},
				resource.Attribute{
					Name:        "payload_content_type",
					Description: `The Secret content type.`,
				},
				resource.Attribute{
					Name:        "payload_content_encoding",
					Description: `The Secret encoding.`,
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
					Name:        "expiration",
					Description: `The date the secret will expire.`,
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
					Name:        "metadata",
					Description: `The map of metadata, assigned on the secret, which has been explicitly and implicitly added.`,
				},
				resource.Attribute{
					Name:        "acl",
					Description: `The list of ACLs assigned to a secret. The ` + "`" + `read` + "`" + ` structure is described below. The ` + "`" + `acl` + "`" + ` ` + "`" + `read` + "`" + ` attribute supports:`,
				},
				resource.Attribute{
					Name:        "project_access",
					Description: `Whether the secret is accessible project wide.`,
				},
				resource.Attribute{
					Name:        "users",
					Description: `The list of user IDs, which are allowed to access the secret, when ` + "`" + `project_access` + "`" + ` is set to ` + "`" + `false` + "`" + `.`,
				},
				resource.Attribute{
					Name:        "created_at",
					Description: `The date the secret ACL was created.`,
				},
				resource.Attribute{
					Name:        "updated_at",
					Description: `The date the secret ACL was last updated.`,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_lb_flavor_v2",
			Category:         "Load Balancing as a Service / Octavia",
			ShortDescription: `Get information on an OpenStack Load Balancer Flavor.`,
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
					Description: `(Optional) The region in which to obtain the V2 Load Balancer client. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used.`,
				},
				resource.Attribute{
					Name:        "flavor_id",
					Description: `(Optional) The ID of the flavor. Exactly one of ` + "`" + `name` + "`" + `, ` + "`" + `flavor_id` + "`" + ` is required to be set.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Optional) The name of the flavor. Exactly one of ` + "`" + `name` + "`" + `, ` + "`" + `flavor_id` + "`" + ` is required to be set. ## Attributes Reference ` + "`" + `id` + "`" + ` is set to the ID of the found flavor. In addition, the following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `The name of the flavor.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `The description of the flavor.`,
				},
				resource.Attribute{
					Name:        "flavor_id",
					Description: `The ID of the flavor.`,
				},
				resource.Attribute{
					Name:        "flavor_profile_id",
					Description: `The ID of the flavor profile.`,
				},
				resource.Attribute{
					Name:        "enabled",
					Description: `Is the flavor enabled.`,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "name",
					Description: `The name of the flavor.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `The description of the flavor.`,
				},
				resource.Attribute{
					Name:        "flavor_id",
					Description: `The ID of the flavor.`,
				},
				resource.Attribute{
					Name:        "flavor_profile_id",
					Description: `The ID of the flavor profile.`,
				},
				resource.Attribute{
					Name:        "enabled",
					Description: `Is the flavor enabled.`,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_lb_flavorprofile_v2",
			Category:         "Load Balancing as a Service / Octavia",
			ShortDescription: `Get information on an OpenStack Load Balancer Flavorprofile.`,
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
					Description: `(Optional) The region in which to obtain the V2 Load Balancer client. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used.`,
				},
				resource.Attribute{
					Name:        "flavorprofile_id",
					Description: `(Optional) The ID of the flavorprofile. Conflicts with ` + "`" + `name` + "`" + ` and ` + "`" + `provider_name` + "`" + `.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Optional) The name of the flavorprofile. Conflicts with ` + "`" + `flavorprofile_id` + "`" + `.`,
				},
				resource.Attribute{
					Name:        "provider_name",
					Description: `(Optional) The name of the provider that the flavorprofile uses. Conflicts with ` + "`" + `flavorprofile_id` + "`" + `. ## Attributes Reference ` + "`" + `id` + "`" + ` is set to the ID of the found flavorprofile. In addition, the following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `The name of the flavorprofile.`,
				},
				resource.Attribute{
					Name:        "provider_name",
					Description: `The name of the provider that the flavorprofile uses.`,
				},
				resource.Attribute{
					Name:        "flavor_data",
					Description: `Extra data of the flavorprofile depending on the provider.`,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "name",
					Description: `The name of the flavorprofile.`,
				},
				resource.Attribute{
					Name:        "provider_name",
					Description: `The name of the provider that the flavorprofile uses.`,
				},
				resource.Attribute{
					Name:        "flavor_data",
					Description: `Extra data of the flavorprofile depending on the provider.`,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_lb_listener_v2",
			Category:         "Load Balancing as a Service / Octavia",
			ShortDescription: `Get information on an OpenStack Load Balancer Listener.`,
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
					Description: `(Optional) The region in which to obtain the V2 Load Balancer client. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used.`,
				},
				resource.Attribute{
					Name:        "listener_id",
					Description: `(Optional) The ID of the listener. Exactly one of ` + "`" + `name` + "`" + `, ` + "`" + `listener_id` + "`" + ` is required to be set.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Optional) The name of the listener. Exactly one of ` + "`" + `name` + "`" + `, ` + "`" + `listener_id` + "`" + ` is required to be set.`,
				},
				resource.Attribute{
					Name:        "tags",
					Description: `(Optional) A set of tags applied to the loadbalancer's listener. The loadbalancer' listener will be returned if it has all of the specified tags.`,
				},
				resource.Attribute{
					Name:        "loadbalancer_id",
					Description: `(Optional) The ID of the load balancer associated with the requested listener.`,
				},
				resource.Attribute{
					Name:        "protocol",
					Description: `The protocol of the requested listener.`,
				},
				resource.Attribute{
					Name:        "protocol_port",
					Description: `The port on which the requested listener accepts client traffic. ## Attributes Reference ` + "`" + `id` + "`" + ` is set to the ID of the found listener. In addition, the following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `The owner (project/tenant) ID of the listener.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `The name of the listener.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `The description of the listener.`,
				},
				resource.Attribute{
					Name:        "protocol",
					Description: `The protocol to loadbalance.`,
				},
				resource.Attribute{
					Name:        "protocol_port",
					Description: `The port on which to listen to client traffic that is associated with the Loadbalancer.`,
				},
				resource.Attribute{
					Name:        "default_pool_id",
					Description: `The UUID of default pool.`,
				},
				resource.Attribute{
					Name:        "default_pool",
					Description: `The default pool with which the Listener is associated.`,
				},
				resource.Attribute{
					Name:        "loadbalancers",
					Description: `A list of load balancer IDs.`,
				},
				resource.Attribute{
					Name:        "connection_limit",
					Description: `The maximum number of connections allowed for the Loadbalancer.`,
				},
				resource.Attribute{
					Name:        "sni_container_refs",
					Description: `The list of references to TLS secrets.`,
				},
				resource.Attribute{
					Name:        "default_tls_container_ref",
					Description: `A reference to a Barbican container of TLS secrets.`,
				},
				resource.Attribute{
					Name:        "admin_state_up",
					Description: `The administrative state of the Listener.`,
				},
				resource.Attribute{
					Name:        "pools",
					Description: `Pools are the pools which are part of this listener.`,
				},
				resource.Attribute{
					Name:        "l7policies",
					Description: `L7policies are the L7 policies which are part of this listener.`,
				},
				resource.Attribute{
					Name:        "provisioning_status",
					Description: `The provisioning status of the Listener.`,
				},
				resource.Attribute{
					Name:        "timeout_client_data",
					Description: `Frontend client inactivity timeout in milliseconds.`,
				},
				resource.Attribute{
					Name:        "timeout_member_data",
					Description: `Backend member inactivity timeout in milliseconds.`,
				},
				resource.Attribute{
					Name:        "timeout_member_connect",
					Description: `Backend member connection timeout in milliseconds.`,
				},
				resource.Attribute{
					Name:        "timeout_tcp_inspect",
					Description: `Time, in milliseconds, to wait for additional TCP packets for content inspection.`,
				},
				resource.Attribute{
					Name:        "insert_headers",
					Description: `A dictionary of optional headers to insert into the request before it is sent to the backend member.`,
				},
				resource.Attribute{
					Name:        "allowed_cidrs",
					Description: `A list of IPv4, IPv6 or mix of both CIDRs.`,
				},
				resource.Attribute{
					Name:        "tls_ciphers",
					Description: `List of ciphers in OpenSSL format (colon-separated).`,
				},
				resource.Attribute{
					Name:        "tls_versions",
					Description: `A list of TLS protocol versions.`,
				},
				resource.Attribute{
					Name:        "tags",
					Description: `Tags is a list of resource tags.`,
				},
				resource.Attribute{
					Name:        "alpn_protocols",
					Description: `A list of ALPN protocols.`,
				},
				resource.Attribute{
					Name:        "client_authentication",
					Description: `The TLS client authentication mode.`,
				},
				resource.Attribute{
					Name:        "client_ca_tls_container_ref",
					Description: `The ref of the key manager service secret containing a PEM format client CA certificate bundle for TERMINATED_HTTPS listeners.`,
				},
				resource.Attribute{
					Name:        "client_crl_container_ref",
					Description: `The URI of the key manager service secret containing a PEM format CA revocation list file for TERMINATED_HTTPS listeners.`,
				},
				resource.Attribute{
					Name:        "hsts_include_subdomains",
					Description: `Defines whether the includeSubDomains directive should be added to the Strict-Transport-Security HTTP response header.`,
				},
				resource.Attribute{
					Name:        "hsts_max_age",
					Description: `The value of the max_age directive for the Strict-Transport-Security HTTP response header.`,
				},
				resource.Attribute{
					Name:        "hsts_preload",
					Description: `Defines whether the preload directive should be added to the Strict-Transport-Security HTTP response header.`,
				},
				resource.Attribute{
					Name:        "operating_status",
					Description: `The operating status of the resource.`,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "project_id",
					Description: `The owner (project/tenant) ID of the listener.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `The name of the listener.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `The description of the listener.`,
				},
				resource.Attribute{
					Name:        "protocol",
					Description: `The protocol to loadbalance.`,
				},
				resource.Attribute{
					Name:        "protocol_port",
					Description: `The port on which to listen to client traffic that is associated with the Loadbalancer.`,
				},
				resource.Attribute{
					Name:        "default_pool_id",
					Description: `The UUID of default pool.`,
				},
				resource.Attribute{
					Name:        "default_pool",
					Description: `The default pool with which the Listener is associated.`,
				},
				resource.Attribute{
					Name:        "loadbalancers",
					Description: `A list of load balancer IDs.`,
				},
				resource.Attribute{
					Name:        "connection_limit",
					Description: `The maximum number of connections allowed for the Loadbalancer.`,
				},
				resource.Attribute{
					Name:        "sni_container_refs",
					Description: `The list of references to TLS secrets.`,
				},
				resource.Attribute{
					Name:        "default_tls_container_ref",
					Description: `A reference to a Barbican container of TLS secrets.`,
				},
				resource.Attribute{
					Name:        "admin_state_up",
					Description: `The administrative state of the Listener.`,
				},
				resource.Attribute{
					Name:        "pools",
					Description: `Pools are the pools which are part of this listener.`,
				},
				resource.Attribute{
					Name:        "l7policies",
					Description: `L7policies are the L7 policies which are part of this listener.`,
				},
				resource.Attribute{
					Name:        "provisioning_status",
					Description: `The provisioning status of the Listener.`,
				},
				resource.Attribute{
					Name:        "timeout_client_data",
					Description: `Frontend client inactivity timeout in milliseconds.`,
				},
				resource.Attribute{
					Name:        "timeout_member_data",
					Description: `Backend member inactivity timeout in milliseconds.`,
				},
				resource.Attribute{
					Name:        "timeout_member_connect",
					Description: `Backend member connection timeout in milliseconds.`,
				},
				resource.Attribute{
					Name:        "timeout_tcp_inspect",
					Description: `Time, in milliseconds, to wait for additional TCP packets for content inspection.`,
				},
				resource.Attribute{
					Name:        "insert_headers",
					Description: `A dictionary of optional headers to insert into the request before it is sent to the backend member.`,
				},
				resource.Attribute{
					Name:        "allowed_cidrs",
					Description: `A list of IPv4, IPv6 or mix of both CIDRs.`,
				},
				resource.Attribute{
					Name:        "tls_ciphers",
					Description: `List of ciphers in OpenSSL format (colon-separated).`,
				},
				resource.Attribute{
					Name:        "tls_versions",
					Description: `A list of TLS protocol versions.`,
				},
				resource.Attribute{
					Name:        "tags",
					Description: `Tags is a list of resource tags.`,
				},
				resource.Attribute{
					Name:        "alpn_protocols",
					Description: `A list of ALPN protocols.`,
				},
				resource.Attribute{
					Name:        "client_authentication",
					Description: `The TLS client authentication mode.`,
				},
				resource.Attribute{
					Name:        "client_ca_tls_container_ref",
					Description: `The ref of the key manager service secret containing a PEM format client CA certificate bundle for TERMINATED_HTTPS listeners.`,
				},
				resource.Attribute{
					Name:        "client_crl_container_ref",
					Description: `The URI of the key manager service secret containing a PEM format CA revocation list file for TERMINATED_HTTPS listeners.`,
				},
				resource.Attribute{
					Name:        "hsts_include_subdomains",
					Description: `Defines whether the includeSubDomains directive should be added to the Strict-Transport-Security HTTP response header.`,
				},
				resource.Attribute{
					Name:        "hsts_max_age",
					Description: `The value of the max_age directive for the Strict-Transport-Security HTTP response header.`,
				},
				resource.Attribute{
					Name:        "hsts_preload",
					Description: `Defines whether the preload directive should be added to the Strict-Transport-Security HTTP response header.`,
				},
				resource.Attribute{
					Name:        "operating_status",
					Description: `The operating status of the resource.`,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_lb_loadbalancer_v2",
			Category:         "Load Balancing as a Service / Octavia",
			ShortDescription: `Get information on an OpenStack Load Balancer.`,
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
					Description: `(Optional) The region in which to obtain the V2 Load Balancer client. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used.`,
				},
				resource.Attribute{
					Name:        "loadbalancer_id",
					Description: `(Optional) The ID of the loadbalancer. Exactly one of ` + "`" + `name` + "`" + `, ` + "`" + `loadbalancer_id` + "`" + ` is required to be set.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Optional) The name of the loadbalancer. Exactly one of ` + "`" + `name` + "`" + `, ` + "`" + `loadbalancer_id` + "`" + ` is required to be set.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `(Optional) The human-readable description for the loadbalancer.`,
				},
				resource.Attribute{
					Name:        "vip_address",
					Description: `(Optional) The IP address of the loadbalancer's virtual IP (VIP).`,
				},
				resource.Attribute{
					Name:        "tags",
					Description: `(Optional) A set of tags applied to the loadbalancer. The load balancer will be returned if it has all of the specified tags.`,
				},
				resource.Attribute{
					Name:        "tags_any",
					Description: `(Optional) A set of tags. The load balancer will be returned if it has at least one of the specified tags.`,
				},
				resource.Attribute{
					Name:        "tags_not",
					Description: `(Optional) A set of tags. The load balancer will be returned if it does not have all of the specified tags.`,
				},
				resource.Attribute{
					Name:        "tags_not_any",
					Description: `(Optional) A set of tags. The load balancer will be returned if it does not have any of the specified tags. ## Attributes Reference ` + "`" + `id` + "`" + ` is set to the ID of the found loadbalancer. In addition, the following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `The name of the loadbalancer.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `The description of the loadbalancer.`,
				},
				resource.Attribute{
					Name:        "admin_state_up",
					Description: `The administrative state of the loadbalancer (true/false).`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `The owner (project/tenant) ID of the loadbalancer.`,
				},
				resource.Attribute{
					Name:        "provisioning_status",
					Description: `The provisioning status of the loadbalancer.`,
				},
				resource.Attribute{
					Name:        "operating_status",
					Description: `The operating status of the loadbalancer.`,
				},
				resource.Attribute{
					Name:        "vip_address",
					Description: `The IP address of the loadbalancer’s virtual IP (VIP).`,
				},
				resource.Attribute{
					Name:        "vip_port_id",
					Description: `The port ID associated with the VIP.`,
				},
				resource.Attribute{
					Name:        "vip_subnet_id",
					Description: `The subnet ID associated with the VIP.`,
				},
				resource.Attribute{
					Name:        "vip_network_id",
					Description: `The network ID associated with the VIP.`,
				},
				resource.Attribute{
					Name:        "vip_qos_policy_id",
					Description: `The QoS policy ID associated with the VIP, if any.`,
				},
				resource.Attribute{
					Name:        "flavor_id",
					Description: `The flavor ID used by the loadbalancer.`,
				},
				resource.Attribute{
					Name:        "availability_zone",
					Description: `The availability zone of the loadbalancer.`,
				},
				resource.Attribute{
					Name:        "loadbalancer_provider",
					Description: `The loadbalancer driver/provider used by Octavia (for example, ` + "`" + `amphora` + "`" + `).`,
				},
				resource.Attribute{
					Name:        "tags",
					Description: `A set of tags applied to the loadbalancer.`,
				},
				resource.Attribute{
					Name:        "listeners",
					Description: `A list of listener IDs (UUIDs) associated with the loadbalancer.`,
				},
				resource.Attribute{
					Name:        "pools",
					Description: `A list of pool IDs (UUIDs) associated with the loadbalancer.`,
				},
				resource.Attribute{
					Name:        "additional_vips",
					Description: `A list of additional VIP IP addresses associated with the loadbalancer.`,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "name",
					Description: `The name of the loadbalancer.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `The description of the loadbalancer.`,
				},
				resource.Attribute{
					Name:        "admin_state_up",
					Description: `The administrative state of the loadbalancer (true/false).`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `The owner (project/tenant) ID of the loadbalancer.`,
				},
				resource.Attribute{
					Name:        "provisioning_status",
					Description: `The provisioning status of the loadbalancer.`,
				},
				resource.Attribute{
					Name:        "operating_status",
					Description: `The operating status of the loadbalancer.`,
				},
				resource.Attribute{
					Name:        "vip_address",
					Description: `The IP address of the loadbalancer’s virtual IP (VIP).`,
				},
				resource.Attribute{
					Name:        "vip_port_id",
					Description: `The port ID associated with the VIP.`,
				},
				resource.Attribute{
					Name:        "vip_subnet_id",
					Description: `The subnet ID associated with the VIP.`,
				},
				resource.Attribute{
					Name:        "vip_network_id",
					Description: `The network ID associated with the VIP.`,
				},
				resource.Attribute{
					Name:        "vip_qos_policy_id",
					Description: `The QoS policy ID associated with the VIP, if any.`,
				},
				resource.Attribute{
					Name:        "flavor_id",
					Description: `The flavor ID used by the loadbalancer.`,
				},
				resource.Attribute{
					Name:        "availability_zone",
					Description: `The availability zone of the loadbalancer.`,
				},
				resource.Attribute{
					Name:        "loadbalancer_provider",
					Description: `The loadbalancer driver/provider used by Octavia (for example, ` + "`" + `amphora` + "`" + `).`,
				},
				resource.Attribute{
					Name:        "tags",
					Description: `A set of tags applied to the loadbalancer.`,
				},
				resource.Attribute{
					Name:        "listeners",
					Description: `A list of listener IDs (UUIDs) associated with the loadbalancer.`,
				},
				resource.Attribute{
					Name:        "pools",
					Description: `A list of pool IDs (UUIDs) associated with the loadbalancer.`,
				},
				resource.Attribute{
					Name:        "additional_vips",
					Description: `A list of additional VIP IP addresses associated with the loadbalancer.`,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_lb_pool_v2",
			Category:         "Load Balancing as a Service / Octavia",
			ShortDescription: `Get information on an OpenStack Load Balancer Pool.`,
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
					Description: `(Optional) The region in which to obtain the V2 Load Balancer client. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used.`,
				},
				resource.Attribute{
					Name:        "pool_id",
					Description: `(Optional) The ID of the pool. Exactly one of ` + "`" + `name` + "`" + `, ` + "`" + `pool_id` + "`" + ` is required to be set.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Optional) The name of the pool. Exactly one of ` + "`" + `name` + "`" + `, ` + "`" + `pool_id` + "`" + ` is required to be set.`,
				},
				resource.Attribute{
					Name:        "tags",
					Description: `(Optional) A set of tags applied to the loadbalancer's pool. The loadbalancer' pool will be returned if it has all of the specified tags.`,
				},
				resource.Attribute{
					Name:        "loadbalancer_id",
					Description: `(Optional) The ID of the load balancer associated with the requested pool.`,
				},
				resource.Attribute{
					Name:        "protocol",
					Description: `The protocol of the requested pool.`,
				},
				resource.Attribute{
					Name:        "lb_method",
					Description: `The load balancing algorithm to distribute traffic to the pool's members. ## Attributes Reference ` + "`" + `id` + "`" + ` is set to the ID of the found pool. In addition, the following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `The owner (project/tenant) ID of the pool.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `The name of the pool.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `The description of the pool.`,
				},
				resource.Attribute{
					Name:        "protocol",
					Description: `The protocol to loadbalance.`,
				},
				resource.Attribute{
					Name:        "lb_method",
					Description: `The load-balancer algorithm, which is round-robin, least-connections, and so on.`,
				},
				resource.Attribute{
					Name:        "listeners",
					Description: `A list of listeners objects IDs.`,
				},
				resource.Attribute{
					Name:        "members",
					Description: `A list of member objects IDs.`,
				},
				resource.Attribute{
					Name:        "healthmonitor_id",
					Description: `The ID of associated health monitor.`,
				},
				resource.Attribute{
					Name:        "admin_state_up",
					Description: `The administrative state of the Pool, which is up (true) or down (false).`,
				},
				resource.Attribute{
					Name:        "loadbalancers",
					Description: `A list of load balancer objects IDs.`,
				},
				resource.Attribute{
					Name:        "session_persistence",
					Description: `Indicates whether connections in the same session will be processed by the same Pool member or not.`,
				},
				resource.Attribute{
					Name:        "alpn_protocols",
					Description: `A list of ALPN protocols.`,
				},
				resource.Attribute{
					Name:        "ca_tls_container_ref",
					Description: `The reference of the key manager service secret containing a PEM format CA certificate bundle for tls_enabled pools.`,
				},
				resource.Attribute{
					Name:        "crl_container_ref",
					Description: `The reference of the key manager service secret containing a PEM format CA revocation list file for tls_enabled pools.`,
				},
				resource.Attribute{
					Name:        "tls_enabled",
					Description: `When true connections to backend member servers will use TLS encryption.`,
				},
				resource.Attribute{
					Name:        "tls_ciphers",
					Description: `List of ciphers in OpenSSL format (colon-separated).`,
				},
				resource.Attribute{
					Name:        "tls_container_ref",
					Description: `The reference to the key manager service secret containing a PKCS12 format certificate/key bundle for tls_enabled pools for TLS client authentication to the member servers.`,
				},
				resource.Attribute{
					Name:        "tls_versions",
					Description: `A list of TLS protocol versions.`,
				},
				resource.Attribute{
					Name:        "provisioning_status",
					Description: `The provisioning status of the pool.`,
				},
				resource.Attribute{
					Name:        "operating_status",
					Description: `The operating status of the pool.`,
				},
				resource.Attribute{
					Name:        "tags",
					Description: `Tags is a list of resource tags.`,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "project_id",
					Description: `The owner (project/tenant) ID of the pool.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `The name of the pool.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `The description of the pool.`,
				},
				resource.Attribute{
					Name:        "protocol",
					Description: `The protocol to loadbalance.`,
				},
				resource.Attribute{
					Name:        "lb_method",
					Description: `The load-balancer algorithm, which is round-robin, least-connections, and so on.`,
				},
				resource.Attribute{
					Name:        "listeners",
					Description: `A list of listeners objects IDs.`,
				},
				resource.Attribute{
					Name:        "members",
					Description: `A list of member objects IDs.`,
				},
				resource.Attribute{
					Name:        "healthmonitor_id",
					Description: `The ID of associated health monitor.`,
				},
				resource.Attribute{
					Name:        "admin_state_up",
					Description: `The administrative state of the Pool, which is up (true) or down (false).`,
				},
				resource.Attribute{
					Name:        "loadbalancers",
					Description: `A list of load balancer objects IDs.`,
				},
				resource.Attribute{
					Name:        "session_persistence",
					Description: `Indicates whether connections in the same session will be processed by the same Pool member or not.`,
				},
				resource.Attribute{
					Name:        "alpn_protocols",
					Description: `A list of ALPN protocols.`,
				},
				resource.Attribute{
					Name:        "ca_tls_container_ref",
					Description: `The reference of the key manager service secret containing a PEM format CA certificate bundle for tls_enabled pools.`,
				},
				resource.Attribute{
					Name:        "crl_container_ref",
					Description: `The reference of the key manager service secret containing a PEM format CA revocation list file for tls_enabled pools.`,
				},
				resource.Attribute{
					Name:        "tls_enabled",
					Description: `When true connections to backend member servers will use TLS encryption.`,
				},
				resource.Attribute{
					Name:        "tls_ciphers",
					Description: `List of ciphers in OpenSSL format (colon-separated).`,
				},
				resource.Attribute{
					Name:        "tls_container_ref",
					Description: `The reference to the key manager service secret containing a PKCS12 format certificate/key bundle for tls_enabled pools for TLS client authentication to the member servers.`,
				},
				resource.Attribute{
					Name:        "tls_versions",
					Description: `A list of TLS protocol versions.`,
				},
				resource.Attribute{
					Name:        "provisioning_status",
					Description: `The provisioning status of the pool.`,
				},
				resource.Attribute{
					Name:        "operating_status",
					Description: `The operating status of the pool.`,
				},
				resource.Attribute{
					Name:        "tags",
					Description: `Tags is a list of resource tags.`,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_loadbalancer_flavor_v2",
			Category:         "Deprecated",
			ShortDescription: `Get information on an OpenStack Load Balancer Flavor.`,
			Description:      ``,
			Keywords: []string{
				"deprecated",
				"loadbalancer",
				"flavor",
				"v2",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V2 Load Balancer client. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used.`,
				},
				resource.Attribute{
					Name:        "flavor_id",
					Description: `(Optional) The ID of the flavor. Exactly one of ` + "`" + `name` + "`" + `, ` + "`" + `flavor_id` + "`" + ` is required to be set.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Optional) The name of the flavor. Exactly one of ` + "`" + `name` + "`" + `, ` + "`" + `flavor_id` + "`" + ` is required to be set. ## Attributes Reference ` + "`" + `id` + "`" + ` is set to the ID of the found flavor. In addition, the following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `The name of the flavor.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `The description of the flavor.`,
				},
				resource.Attribute{
					Name:        "flavor_id",
					Description: `The ID of the flavor.`,
				},
				resource.Attribute{
					Name:        "flavor_profile_id",
					Description: `The ID of the flavor profile.`,
				},
				resource.Attribute{
					Name:        "enabled",
					Description: `Is the flavor enabled.`,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "name",
					Description: `The name of the flavor.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `The description of the flavor.`,
				},
				resource.Attribute{
					Name:        "flavor_id",
					Description: `The ID of the flavor.`,
				},
				resource.Attribute{
					Name:        "flavor_profile_id",
					Description: `The ID of the flavor profile.`,
				},
				resource.Attribute{
					Name:        "enabled",
					Description: `Is the flavor enabled.`,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_networking_addressscope_v2",
			Category:         "Networking / Neutron",
			ShortDescription: `Get information on an OpenStack Address Scope.`,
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
					Description: `(Optional) The region in which to obtain the V2 Neutron client. A Neutron client is needed to retrieve address-scopes. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Optional) Name of the address-scope.`,
				},
				resource.Attribute{
					Name:        "ip_version",
					Description: `(Optional) IP version.`,
				},
				resource.Attribute{
					Name:        "shared",
					Description: `(Optional) Indicates whether this address-scope is shared across all projects.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `(Optional) The owner of the address-scope. ## Attributes Reference ` + "`" + `id` + "`" + ` is set to the ID of the found address-scope. In addition, the following attributes are exported:`,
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
					Description: `See Argument Reference above.`,
				},
			},
			Attributes: []resource.Attribute{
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
					Description: `See Argument Reference above.`,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_networking_floatingip_v2",
			Category:         "Networking / Neutron",
			ShortDescription: `Get information on an OpenStack Floating IP.`,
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
					Description: `(Optional) The region in which to obtain the V2 Neutron client. A Neutron client is needed to retrieve floating IP ids. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `(Optional) Human-readable description of the floating IP.`,
				},
				resource.Attribute{
					Name:        "address",
					Description: `(Optional) The IP address of the floating IP.`,
				},
				resource.Attribute{
					Name:        "pool",
					Description: `(Optional) The ID of the network from which the floating IP belongs to.`,
				},
				resource.Attribute{
					Name:        "port_id",
					Description: `(Optional) The ID of the port the floating IP is attached.`,
				},
				resource.Attribute{
					Name:        "status",
					Description: `status of the floating IP (ACTIVE/DOWN).`,
				},
				resource.Attribute{
					Name:        "fixed_ip",
					Description: `(Optional) The specific IP address of the internal port which should be associated with the floating IP.`,
				},
				resource.Attribute{
					Name:        "tags",
					Description: `(Optional) The list of floating IP tags to filter.`,
				},
				resource.Attribute{
					Name:        "tenant_id",
					Description: `(Optional) The owner of the floating IP. ## Attributes Reference ` + "`" + `id` + "`" + ` is set to the ID of the found floating IP. In addition, the following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "all_tags",
					Description: `A set of string tags applied on the floating IP.`,
				},
				resource.Attribute{
					Name:        "dns_name",
					Description: `The floating IP DNS name. Available, when Neutron DNS extension is enabled.`,
				},
				resource.Attribute{
					Name:        "dns_domain",
					Description: `The floating IP DNS domain. Available, when Neutron DNS extension is enabled.`,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "all_tags",
					Description: `A set of string tags applied on the floating IP.`,
				},
				resource.Attribute{
					Name:        "dns_name",
					Description: `The floating IP DNS name. Available, when Neutron DNS extension is enabled.`,
				},
				resource.Attribute{
					Name:        "dns_domain",
					Description: `The floating IP DNS domain. Available, when Neutron DNS extension is enabled.`,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_networking_network_v2",
			Category:         "Networking / Neutron",
			ShortDescription: `Get information on an OpenStack Network.`,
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
					Description: `(Optional) The region in which to obtain the V2 Neutron client. A Neutron client is needed to retrieve networks ids. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used.`,
				},
				resource.Attribute{
					Name:        "network_id",
					Description: `(Optional) The ID of the network.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Optional) The name of the network.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `(Optional) Human-readable description of the network.`,
				},
				resource.Attribute{
					Name:        "status",
					Description: `(Optional) The status of the network.`,
				},
				resource.Attribute{
					Name:        "external",
					Description: `(Optional) The external routing facility of the network.`,
				},
				resource.Attribute{
					Name:        "matching_subnet_cidr",
					Description: `(Optional) The CIDR of a subnet within the network.`,
				},
				resource.Attribute{
					Name:        "tenant_id",
					Description: `(Optional) The owner of the network.`,
				},
				resource.Attribute{
					Name:        "availability_zone_hints",
					Description: `(Optional) The availability zone candidates for the network.`,
				},
				resource.Attribute{
					Name:        "transparent_vlan",
					Description: `(Optional) The VLAN transparent attribute for the network.`,
				},
				resource.Attribute{
					Name:        "tags",
					Description: `(Optional) The list of network tags to filter.`,
				},
				resource.Attribute{
					Name:        "mtu",
					Description: `(Optional) The network MTU to filter. Available, when Neutron ` + "`" + `net-mtu` + "`" + ` extension is enabled. ## Attributes Reference ` + "`" + `id` + "`" + ` is set to the ID of the found network. In addition, the following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "admin_state_up",
					Description: `The administrative state of the network.`,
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
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "external",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "shared",
					Description: `Specifies whether the network resource can be accessed by any tenant or not.`,
				},
				resource.Attribute{
					Name:        "availability_zone_hints",
					Description: `The availability zone candidates for the network.`,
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
					Name:        "mtu",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "dns_domain",
					Description: `The network DNS domain. Available, when Neutron DNS extension is enabled`,
				},
				resource.Attribute{
					Name:        "subnets",
					Description: `A list of subnet IDs belonging to the network.`,
				},
				resource.Attribute{
					Name:        "all_tags",
					Description: `The set of string tags applied on the network.`,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "admin_state_up",
					Description: `The administrative state of the network.`,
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
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "external",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "shared",
					Description: `Specifies whether the network resource can be accessed by any tenant or not.`,
				},
				resource.Attribute{
					Name:        "availability_zone_hints",
					Description: `The availability zone candidates for the network.`,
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
					Name:        "mtu",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "dns_domain",
					Description: `The network DNS domain. Available, when Neutron DNS extension is enabled`,
				},
				resource.Attribute{
					Name:        "subnets",
					Description: `A list of subnet IDs belonging to the network.`,
				},
				resource.Attribute{
					Name:        "all_tags",
					Description: `The set of string tags applied on the network.`,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_networking_port_ids_v2",
			Category:         "Networking / Neutron",
			ShortDescription: `Provides a list of Openstack Port IDs.`,
			Description:      ``,
			Keywords: []string{
				"networking",
				"neutron",
				"port",
				"ids",
				"v2",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V2 Neutron client. A Neutron client is needed to retrieve port ids. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `(Optional) The owner of the port.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Optional) The name of the port.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `(Optional) Human-readable description of the port.`,
				},
				resource.Attribute{
					Name:        "admin_state_up",
					Description: `(Optional) The administrative state of the port.`,
				},
				resource.Attribute{
					Name:        "network_id",
					Description: `(Optional) The ID of the network the port belongs to.`,
				},
				resource.Attribute{
					Name:        "device_owner",
					Description: `(Optional) The device owner of the port.`,
				},
				resource.Attribute{
					Name:        "mac_address",
					Description: `(Optional) The MAC address of the port.`,
				},
				resource.Attribute{
					Name:        "device_id",
					Description: `(Optional) The ID of the device the port belongs to.`,
				},
				resource.Attribute{
					Name:        "fixed_ip",
					Description: `(Optional) The port IP address filter.`,
				},
				resource.Attribute{
					Name:        "status",
					Description: `(Optional) The status of the port.`,
				},
				resource.Attribute{
					Name:        "security_group_ids",
					Description: `(Optional) The list of port security group IDs to filter.`,
				},
				resource.Attribute{
					Name:        "tags",
					Description: `(Optional) The list of port tags to filter.`,
				},
				resource.Attribute{
					Name:        "sort_key",
					Description: `(Optional) Sort ports based on a certain key. Defaults to none.`,
				},
				resource.Attribute{
					Name:        "sort_direction",
					Description: `(Optional) Order the results in either ` + "`" + `asc` + "`" + ` or ` + "`" + `desc` + "`" + `. Defaults to none. ## Attributes Reference ` + "`" + `ids` + "`" + ` is set to the list of Openstack Port IDs.`,
				},
			},
			Attributes: []resource.Attribute{},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_networking_port_v2",
			Category:         "Networking / Neutron",
			ShortDescription: `Get information of an OpenStack Port.`,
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
					Description: `(Optional) The region in which to obtain the V2 Neutron client. A Neutron client is needed to retrieve port ids. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `(Optional) The owner of the port.`,
				},
				resource.Attribute{
					Name:        "port_id",
					Description: `(Optional) The ID of the port.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Optional) The name of the port.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `(Optional) Human-readable description of the port.`,
				},
				resource.Attribute{
					Name:        "admin_state_up",
					Description: `(Optional) The administrative state of the port.`,
				},
				resource.Attribute{
					Name:        "network_id",
					Description: `(Optional) The ID of the network the port belongs to.`,
				},
				resource.Attribute{
					Name:        "device_owner",
					Description: `(Optional) The device owner of the port.`,
				},
				resource.Attribute{
					Name:        "mac_address",
					Description: `(Optional) The MAC address of the port.`,
				},
				resource.Attribute{
					Name:        "device_id",
					Description: `(Optional) The ID of the device the port belongs to.`,
				},
				resource.Attribute{
					Name:        "fixed_ip",
					Description: `(Optional) The port IP address filter.`,
				},
				resource.Attribute{
					Name:        "status",
					Description: `(Optional) The status of the port.`,
				},
				resource.Attribute{
					Name:        "security_group_ids",
					Description: `(Optional) The list of port security group IDs to filter.`,
				},
				resource.Attribute{
					Name:        "tags",
					Description: `(Optional) The list of port tags to filter.`,
				},
				resource.Attribute{
					Name:        "dns_name",
					Description: `(Optional) The port DNS name to filter. Available, when Neutron DNS extension is enabled. ## Attributes Reference ` + "`" + `id` + "`" + ` is set to the ID of the found port. In addition, the following attributes are exported:`,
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
					Name:        "port_id",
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
					Name:        "network_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "device_owner",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "mac_address",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "device_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "allowed_address_pairs",
					Description: `An IP/MAC Address pair of additional IP addresses that can be active on this port. The structure is described below.`,
				},
				resource.Attribute{
					Name:        "all_fixed_ips",
					Description: `The collection of Fixed IP addresses on the port in the order returned by the Network v2 API.`,
				},
				resource.Attribute{
					Name:        "all_security_group_ids",
					Description: `The set of security group IDs applied on the port.`,
				},
				resource.Attribute{
					Name:        "all_tags",
					Description: `The set of string tags applied on the port.`,
				},
				resource.Attribute{
					Name:        "extra_dhcp_option",
					Description: `An extra DHCP option configured on the port. The structure is described below.`,
				},
				resource.Attribute{
					Name:        "binding",
					Description: `The port binding information. The structure is described below.`,
				},
				resource.Attribute{
					Name:        "dns_name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "dns_assignment",
					Description: `The list of maps representing port DNS assignments. The ` + "`" + `allowed_address_pairs` + "`" + ` attribute has fields below:`,
				},
				resource.Attribute{
					Name:        "ip_address",
					Description: `The additional IP address.`,
				},
				resource.Attribute{
					Name:        "mac_address",
					Description: `The additional MAC address. The ` + "`" + `extra_dhcp_option` + "`" + ` attribute has fields below:`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `Name of the DHCP option.`,
				},
				resource.Attribute{
					Name:        "value",
					Description: `Value of the DHCP option.`,
				},
				resource.Attribute{
					Name:        "ip_version",
					Description: `IP protocol version The ` + "`" + `binding` + "`" + ` attribute has fields below:`,
				},
				resource.Attribute{
					Name:        "host_id",
					Description: `The ID of the host, which has the allocatee port.`,
				},
				resource.Attribute{
					Name:        "profile",
					Description: `A JSON string containing the binding profile information.`,
				},
				resource.Attribute{
					Name:        "vnic_type",
					Description: `VNIC type for the port.`,
				},
				resource.Attribute{
					Name:        "vif_details",
					Description: `A map of JSON strings containing additional details for this specific binding.`,
				},
				resource.Attribute{
					Name:        "vif_type",
					Description: `The VNIC type of the port binding.`,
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
					Name:        "port_id",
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
					Name:        "network_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "device_owner",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "mac_address",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "device_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "allowed_address_pairs",
					Description: `An IP/MAC Address pair of additional IP addresses that can be active on this port. The structure is described below.`,
				},
				resource.Attribute{
					Name:        "all_fixed_ips",
					Description: `The collection of Fixed IP addresses on the port in the order returned by the Network v2 API.`,
				},
				resource.Attribute{
					Name:        "all_security_group_ids",
					Description: `The set of security group IDs applied on the port.`,
				},
				resource.Attribute{
					Name:        "all_tags",
					Description: `The set of string tags applied on the port.`,
				},
				resource.Attribute{
					Name:        "extra_dhcp_option",
					Description: `An extra DHCP option configured on the port. The structure is described below.`,
				},
				resource.Attribute{
					Name:        "binding",
					Description: `The port binding information. The structure is described below.`,
				},
				resource.Attribute{
					Name:        "dns_name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "dns_assignment",
					Description: `The list of maps representing port DNS assignments. The ` + "`" + `allowed_address_pairs` + "`" + ` attribute has fields below:`,
				},
				resource.Attribute{
					Name:        "ip_address",
					Description: `The additional IP address.`,
				},
				resource.Attribute{
					Name:        "mac_address",
					Description: `The additional MAC address. The ` + "`" + `extra_dhcp_option` + "`" + ` attribute has fields below:`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `Name of the DHCP option.`,
				},
				resource.Attribute{
					Name:        "value",
					Description: `Value of the DHCP option.`,
				},
				resource.Attribute{
					Name:        "ip_version",
					Description: `IP protocol version The ` + "`" + `binding` + "`" + ` attribute has fields below:`,
				},
				resource.Attribute{
					Name:        "host_id",
					Description: `The ID of the host, which has the allocatee port.`,
				},
				resource.Attribute{
					Name:        "profile",
					Description: `A JSON string containing the binding profile information.`,
				},
				resource.Attribute{
					Name:        "vnic_type",
					Description: `VNIC type for the port.`,
				},
				resource.Attribute{
					Name:        "vif_details",
					Description: `A map of JSON strings containing additional details for this specific binding.`,
				},
				resource.Attribute{
					Name:        "vif_type",
					Description: `The VNIC type of the port binding.`,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_networking_qos_bandwidth_limit_rule_v2",
			Category:         "Networking / Neutron",
			ShortDescription: `Get information on an OpenStack QoS Bandwidth limit rule.`,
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
					Description: `(Optional) The region in which to obtain the V2 Networking client. A Networking client is needed to create a Neutron QoS bandwidth limit rule. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used.`,
				},
				resource.Attribute{
					Name:        "qos_policy_id",
					Description: `(Required) The QoS policy reference.`,
				},
				resource.Attribute{
					Name:        "max_kbps",
					Description: `(Optional) The maximum kilobits per second of a QoS bandwidth limit rule.`,
				},
				resource.Attribute{
					Name:        "max_burst_kbps",
					Description: `(Optional) The maximum burst size in kilobits of a QoS bandwidth limit rule.`,
				},
				resource.Attribute{
					Name:        "direction",
					Description: `(Optional) The direction of traffic. ## Attributes Reference ` + "`" + `id` + "`" + ` is set to the ` + "`" + `qos_policy_id/bandwidth_limit_rule_id` + "`" + ` format of the found QoS bandwidth limit rule. In addition, the following attributes are exported:`,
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
					Description: `See Argument Reference above.`,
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
					Description: `See Argument Reference above.`,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_networking_qos_dscp_marking_rule_v2",
			Category:         "Networking / Neutron",
			ShortDescription: `Get information on an OpenStack QoS DSCP marking rule.`,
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
					Description: `(Optional) The region in which to obtain the V2 Networking client. A Networking client is needed to create a Neutron QoS DSCP marking rule. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used.`,
				},
				resource.Attribute{
					Name:        "qos_policy_id",
					Description: `(Required) The QoS policy reference.`,
				},
				resource.Attribute{
					Name:        "dscp_mark",
					Description: `(Optional) The value of a DSCP mark. ## Attributes Reference ` + "`" + `id` + "`" + ` is set to the ` + "`" + `qos_policy_id/dscp_marking_rule_id` + "`" + ` format of the found QoS DSCP marking rule. In addition, the following attributes are exported:`,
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
					Description: `See Argument Reference above.`,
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
					Description: `See Argument Reference above.`,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_networking_qos_minimum_bandwidth_rule_v2",
			Category:         "Networking / Neutron",
			ShortDescription: `Get information on an OpenStack QoS minimum bandwidth rule.`,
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
					Description: `(Optional) The region in which to obtain the V2 Networking client. A Networking client is needed to create a Neutron QoS minimum bandwidth rule. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used.`,
				},
				resource.Attribute{
					Name:        "qos_policy_id",
					Description: `(Required) The QoS policy reference.`,
				},
				resource.Attribute{
					Name:        "min_kbps",
					Description: `(Optional) The value of a minimum kbps bandwidth. ## Attributes Reference ` + "`" + `id` + "`" + ` is set to the ` + "`" + `qos_policy_id/minimum_bandwidth_rule_id` + "`" + ` format of the found QoS minimum bandwidth rule. In addition, the following attributes are exported:`,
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
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_networking_qos_policy_v2",
			Category:         "Networking / Neutron",
			ShortDescription: `Get information on an OpenStack QoS Policy.`,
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
					Description: `(Optional) The region in which to obtain the V2 Networking client. A Networking client is needed to retrieve a QoS policy ID. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Optional) The name of the QoS policy.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `(Optional) The owner of the QoS policy.`,
				},
				resource.Attribute{
					Name:        "shared",
					Description: `(Optional) Whether this QoS policy is shared across all projects.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `(Optional) The human-readable description for the QoS policy.`,
				},
				resource.Attribute{
					Name:        "is_default",
					Description: `(Optional) Whether the QoS policy is default policy or not.`,
				},
				resource.Attribute{
					Name:        "tags",
					Description: `(Optional) The list of QoS policy tags to filter. ## Attributes Reference ` + "`" + `id` + "`" + ` is set to the ID of the found QoS policy. In addition, the following attributes are exported:`,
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
					Name:        "all_tags",
					Description: `The set of string tags applied on the QoS policy.`,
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
					Name:        "all_tags",
					Description: `The set of string tags applied on the QoS policy.`,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_networking_quota_v2",
			Category:         "Networking / Neutron",
			ShortDescription: `Get information on a NEtworking Quota of a project.`,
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
					Description: `(Optional) The region in which to obtain the V2 Network client. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `(Required) The id of the project to retrieve the quota. ## Attributes Reference The following attributes are exported:`,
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
					Description: `The number of allowed floating ips.`,
				},
				resource.Attribute{
					Name:        "network",
					Description: `The number of allowed networks.`,
				},
				resource.Attribute{
					Name:        "port",
					Description: `The number of allowed ports.`,
				},
				resource.Attribute{
					Name:        "rbac_policy",
					Description: `The number of allowed rbac policies.`,
				},
				resource.Attribute{
					Name:        "router",
					Description: `The amount of allowed routers.`,
				},
				resource.Attribute{
					Name:        "security_group",
					Description: `The number of allowed security groups.`,
				},
				resource.Attribute{
					Name:        "security_group_rule",
					Description: `The number of allowed security group rules.`,
				},
				resource.Attribute{
					Name:        "subnet",
					Description: `The number of allowed subnets.`,
				},
				resource.Attribute{
					Name:        "subnetpool-",
					Description: `The number of allowed subnet pools.`,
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
					Description: `The number of allowed floating ips.`,
				},
				resource.Attribute{
					Name:        "network",
					Description: `The number of allowed networks.`,
				},
				resource.Attribute{
					Name:        "port",
					Description: `The number of allowed ports.`,
				},
				resource.Attribute{
					Name:        "rbac_policy",
					Description: `The number of allowed rbac policies.`,
				},
				resource.Attribute{
					Name:        "router",
					Description: `The amount of allowed routers.`,
				},
				resource.Attribute{
					Name:        "security_group",
					Description: `The number of allowed security groups.`,
				},
				resource.Attribute{
					Name:        "security_group_rule",
					Description: `The number of allowed security group rules.`,
				},
				resource.Attribute{
					Name:        "subnet",
					Description: `The number of allowed subnets.`,
				},
				resource.Attribute{
					Name:        "subnetpool-",
					Description: `The number of allowed subnet pools.`,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_networking_router_v2",
			Category:         "Networking / Neutron",
			ShortDescription: `Get information on an OpenStack Floating IP.`,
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
					Description: `(Optional) The region in which to obtain the V2 Neutron client. A Neutron client is needed to retrieve router ids. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used.`,
				},
				resource.Attribute{
					Name:        "router_id",
					Description: `(Optional) The UUID of the router resource.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Optional) The name of the router.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `(Optional) Human-readable description of the router.`,
				},
				resource.Attribute{
					Name:        "admin_state_up",
					Description: `(Optional) Administrative up/down status for the router (must be "true" or "false" if provided).`,
				},
				resource.Attribute{
					Name:        "distributed",
					Description: `(Optional) Indicates whether or not to get a distributed router.`,
				},
				resource.Attribute{
					Name:        "status",
					Description: `(Optional) The status of the router (ACTIVE/DOWN).`,
				},
				resource.Attribute{
					Name:        "tags",
					Description: `(Optional) The list of router tags to filter.`,
				},
				resource.Attribute{
					Name:        "tenant_id",
					Description: `(Optional) The owner of the router. ## Attributes Reference ` + "`" + `id` + "`" + ` is set to the ID of the found router. In addition, the following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "enable_snat",
					Description: `The value that points out if the Source NAT is enabled on the router.`,
				},
				resource.Attribute{
					Name:        "external_network_id",
					Description: `The network UUID of an external gateway for the router.`,
				},
				resource.Attribute{
					Name:        "external_qos_policy_id",
					Description: `The QoS policy UUID applied on the external gateway for the router.`,
				},
				resource.Attribute{
					Name:        "availability_zone_hints",
					Description: `The availability zone that is used to make router resources highly available.`,
				},
				resource.Attribute{
					Name:        "external_fixed_ip",
					Description: `The external fixed IPs of the router. The ` + "`" + `external_fixed_ip` + "`" + ` block supports:`,
				},
				resource.Attribute{
					Name:        "ip_address",
					Description: `The IP address to set on the router.`,
				},
				resource.Attribute{
					Name:        "routes",
					Description: `The list of static routes set on the router.`,
				},
				resource.Attribute{
					Name:        "all_tags",
					Description: `The set of string tags applied on the router.`,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "enable_snat",
					Description: `The value that points out if the Source NAT is enabled on the router.`,
				},
				resource.Attribute{
					Name:        "external_network_id",
					Description: `The network UUID of an external gateway for the router.`,
				},
				resource.Attribute{
					Name:        "external_qos_policy_id",
					Description: `The QoS policy UUID applied on the external gateway for the router.`,
				},
				resource.Attribute{
					Name:        "availability_zone_hints",
					Description: `The availability zone that is used to make router resources highly available.`,
				},
				resource.Attribute{
					Name:        "external_fixed_ip",
					Description: `The external fixed IPs of the router. The ` + "`" + `external_fixed_ip` + "`" + ` block supports:`,
				},
				resource.Attribute{
					Name:        "ip_address",
					Description: `The IP address to set on the router.`,
				},
				resource.Attribute{
					Name:        "routes",
					Description: `The list of static routes set on the router.`,
				},
				resource.Attribute{
					Name:        "all_tags",
					Description: `The set of string tags applied on the router.`,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_networking_secgroup_v2",
			Category:         "Networking / Neutron",
			ShortDescription: `Get information on an OpenStack Security Group.`,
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
					Description: `(Optional) The region in which to obtain the V2 Neutron client. A Neutron client is needed to retrieve security groups ids. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used.`,
				},
				resource.Attribute{
					Name:        "secgroup_id",
					Description: `(Optional) The ID of the security group.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Optional) The name of the security group.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `(Optional) Human-readable description the the subnet.`,
				},
				resource.Attribute{
					Name:        "tags",
					Description: `(Optional) The list of security group tags to filter.`,
				},
				resource.Attribute{
					Name:        "tenant_id",
					Description: `(Optional) The owner of the security group.`,
				},
				resource.Attribute{
					Name:        "stateful",
					Description: `(Optional) Whether the security group is stateful or not. ## Attributes Reference ` + "`" + `id` + "`" + ` is set to the ID of the found security group. In addition, the following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "all_tags",
					Description: `The set of string tags applied on the security group.`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "stateful",
					Description: `See Argument Reference above.`,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "name",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "all_tags",
					Description: `The set of string tags applied on the security group.`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "stateful",
					Description: `See Argument Reference above.`,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_networking_segment_v2",
			Category:         "Networking / Neutron",
			ShortDescription: `Get information on an OpenStack Network Segment.`,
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
					Description: `(Optional) The region in which to obtain the V2 Neutron client. A Neutron client is needed to retrieve networks ids. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used.`,
				},
				resource.Attribute{
					Name:        "segment_id",
					Description: `(Optional) The ID of the network segment`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Optional) The name of the network segment.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `(Optional) Human-readable description of the network segment.`,
				},
				resource.Attribute{
					Name:        "network_id",
					Description: `(Optional) The ID of the network.`,
				},
				resource.Attribute{
					Name:        "network_type",
					Description: `(Optional) The type of the network, such as ` + "`" + `vlan` + "`" + `, ` + "`" + `vxlan` + "`" + `, ` + "`" + `flat` + "`" + `, ` + "`" + `gre` + "`" + `, ` + "`" + `geneve` + "`" + `, or ` + "`" + `local` + "`" + `.`,
				},
				resource.Attribute{
					Name:        "physical_network",
					Description: `(Optional) The name of the physical network.`,
				},
				resource.Attribute{
					Name:        "segmentation_id",
					Description: `(Optional) The segmentation ID of the network segment.`,
				},
				resource.Attribute{
					Name:        "revision_sumber",
					Description: `(Optional) The revision number of the network segment. ## Attributes Reference ` + "`" + `id` + "`" + ` is set to the ID of the found network. In addition, the following attributes are exported:`,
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
					Name:        "segment_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "network_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "network_type",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "physical_network",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "segmentation_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "revision_number",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "created_at",
					Description: `The date and time when the network segment was created.`,
				},
				resource.Attribute{
					Name:        "updated_at",
					Description: `The date and time when the network segment was last updated.`,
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
					Name:        "segment_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "network_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "network_type",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "physical_network",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "segmentation_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "revision_number",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "created_at",
					Description: `The date and time when the network segment was created.`,
				},
				resource.Attribute{
					Name:        "updated_at",
					Description: `The date and time when the network segment was last updated.`,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_networking_subnet_ids_v2",
			Category:         "Networking / Neutron",
			ShortDescription: `Provides a list of Openstack Subnet IDs.`,
			Description:      ``,
			Keywords: []string{
				"networking",
				"neutron",
				"subnet",
				"ids",
				"v2",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V2 Neutron client. A Neutron client is needed to retrieve subnet ids. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Optional) The name of the subnet.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `(Optional) Human-readable description of the subnet.`,
				},
				resource.Attribute{
					Name:        "dhcp_enabled",
					Description: `(Optional) If the subnet has DHCP enabled.`,
				},
				resource.Attribute{
					Name:        "network_id",
					Description: `(Optional) The ID of the network the subnet belongs to.`,
				},
				resource.Attribute{
					Name:        "tenant_id",
					Description: `(Optional) The owner of the subnet.`,
				},
				resource.Attribute{
					Name:        "ip_version",
					Description: `(Optional) The IP version of the subnet (either 4 or 6).`,
				},
				resource.Attribute{
					Name:        "gateway_ip",
					Description: `(Optional) The IP of the subnet's gateway.`,
				},
				resource.Attribute{
					Name:        "cidr",
					Description: `(Optional) The CIDR of the subnet.`,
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
					Name:        "segment_id",
					Description: `(Optional) The ID of the segment the subnet belongs to. Available when neutron segment extension is enabled.`,
				},
				resource.Attribute{
					Name:        "subnetpool_id",
					Description: `(Optional) The ID of the subnetpool associated with the subnet.`,
				},
				resource.Attribute{
					Name:        "dns_publish_fixed_ip",
					Description: `(Optional) If the subnet publishes DNS records.`,
				},
				resource.Attribute{
					Name:        "tags",
					Description: `(Optional) The list of subnet tags to filter.`,
				},
				resource.Attribute{
					Name:        "sort_key",
					Description: `(Optional) Sort subnets based on a certain key. Defaults to none.`,
				},
				resource.Attribute{
					Name:        "sort_direction",
					Description: `(Optional) Order the results in either ` + "`" + `asc` + "`" + ` or ` + "`" + `desc` + "`" + `. Defaults to none. ## Attributes Reference ` + "`" + `ids` + "`" + ` is set to the list of Openstack Subnet IDs.`,
				},
			},
			Attributes: []resource.Attribute{},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_networking_subnet_v2",
			Category:         "Networking / Neutron",
			ShortDescription: `Get information on an OpenStack Subnet.`,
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
					Description: `(Optional) The region in which to obtain the V2 Neutron client. A Neutron client is needed to retrieve subnet ids. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Optional) The name of the subnet.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `(Optional) Human-readable description of the subnet.`,
				},
				resource.Attribute{
					Name:        "dhcp_enabled",
					Description: `(Optional) If the subnet has DHCP enabled.`,
				},
				resource.Attribute{
					Name:        "network_id",
					Description: `(Optional) The ID of the network the subnet belongs to.`,
				},
				resource.Attribute{
					Name:        "tenant_id",
					Description: `(Optional) The owner of the subnet.`,
				},
				resource.Attribute{
					Name:        "ip_version",
					Description: `(Optional) The IP version of the subnet (either 4 or 6).`,
				},
				resource.Attribute{
					Name:        "gateway_ip",
					Description: `(Optional) The IP of the subnet's gateway.`,
				},
				resource.Attribute{
					Name:        "cidr",
					Description: `(Optional) The CIDR of the subnet.`,
				},
				resource.Attribute{
					Name:        "subnet_id",
					Description: `(Optional) The ID of the subnet.`,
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
					Name:        "segment_id",
					Description: `(Optional) The ID of the segment the subnet belongs to. Available when neutron segment extension is enabled.`,
				},
				resource.Attribute{
					Name:        "subnetpool_id",
					Description: `(Optional) The ID of the subnetpool associated with the subnet.`,
				},
				resource.Attribute{
					Name:        "dns_publish_fixed_ip",
					Description: `(Optional) If the subnet publishes DNS records.`,
				},
				resource.Attribute{
					Name:        "tags",
					Description: `(Optional) The list of subnet tags to filter. ## Attributes Reference ` + "`" + `id` + "`" + ` is set to the ID of the found subnet. In addition, the following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "allocation_pools",
					Description: `Allocation pools of the subnet.`,
				},
				resource.Attribute{
					Name:        "enable_dhcp",
					Description: `Whether the subnet has DHCP enabled or not.`,
				},
				resource.Attribute{
					Name:        "dns_nameservers",
					Description: `DNS Nameservers of the subnet.`,
				},
				resource.Attribute{
					Name:        "service_types",
					Description: `Service types of the subnet.`,
				},
				resource.Attribute{
					Name:        "host_routes",
					Description: `Host Routes of the subnet.`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "all_tags",
					Description: `A set of string tags applied on the subnet.`,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "allocation_pools",
					Description: `Allocation pools of the subnet.`,
				},
				resource.Attribute{
					Name:        "enable_dhcp",
					Description: `Whether the subnet has DHCP enabled or not.`,
				},
				resource.Attribute{
					Name:        "dns_nameservers",
					Description: `DNS Nameservers of the subnet.`,
				},
				resource.Attribute{
					Name:        "service_types",
					Description: `Service types of the subnet.`,
				},
				resource.Attribute{
					Name:        "host_routes",
					Description: `Host Routes of the subnet.`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "all_tags",
					Description: `A set of string tags applied on the subnet.`,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_networking_subnetpool_v2",
			Category:         "Networking / Neutron",
			ShortDescription: `Get information on an OpenStack Subnetpool.`,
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
					Description: `(Optional) The region in which to obtain the V2 Networking client. A Networking client is needed to retrieve a subnetpool id. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Optional) The name of the subnetpool.`,
				},
				resource.Attribute{
					Name:        "default_quota",
					Description: `(Optional) The per-project quota on the prefix space that can be allocated from the subnetpool for project subnets.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `(Optional) The owner of the subnetpool.`,
				},
				resource.Attribute{
					Name:        "prefixes",
					Description: `(Optional) A list of subnet prefixes that are assigned to the subnetpool.`,
				},
				resource.Attribute{
					Name:        "default_prefixlen",
					Description: `(Optional) The size of the subnetpool default prefix length.`,
				},
				resource.Attribute{
					Name:        "min_prefixlen",
					Description: `(Optional) The size of the subnetpool min prefix length.`,
				},
				resource.Attribute{
					Name:        "max_prefixlen",
					Description: `(Optional) The size of the subnetpool max prefix length.`,
				},
				resource.Attribute{
					Name:        "address_scope_id",
					Description: `(Optional) The Neutron address scope that subnetpools is assigned to.`,
				},
				resource.Attribute{
					Name:        "ip_version",
					Description: `The IP protocol version.`,
				},
				resource.Attribute{
					Name:        "shared",
					Description: `(Optional) Whether this subnetpool is shared across all projects.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `(Optional) The human-readable description for the subnetpool.`,
				},
				resource.Attribute{
					Name:        "is_default",
					Description: `(Optional) Whether the subnetpool is default subnetpool or not.`,
				},
				resource.Attribute{
					Name:        "tags",
					Description: `(Optional) The list of subnetpool tags to filter. ## Attributes Reference ` + "`" + `id` + "`" + ` is set to the ID of the found subnetpool. In addition, the following attributes are exported:`,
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
					Name:        "all_tags",
					Description: `The set of string tags applied on the subnetpool.`,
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
					Name:        "all_tags",
					Description: `The set of string tags applied on the subnetpool.`,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_networking_trunk_v2",
			Category:         "Networking / Neutron",
			ShortDescription: `Get information of an OpenStack Trunk.`,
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
					Description: `(Optional) The region in which to obtain the V2 Neutron client. A Neutron client is needed to retrieve trunk ids. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `(Optional) The owner of the trunk.`,
				},
				resource.Attribute{
					Name:        "trunk_id",
					Description: `(Optional) The ID of the trunk.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Optional) The name of the trunk.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `(Optional) Human-readable description of the trunk.`,
				},
				resource.Attribute{
					Name:        "port_id",
					Description: `(Optional) The ID of the trunk parent port.`,
				},
				resource.Attribute{
					Name:        "admin_state_up",
					Description: `(Optional) The administrative state of the trunk.`,
				},
				resource.Attribute{
					Name:        "status",
					Description: `(Optional) The status of the trunk.`,
				},
				resource.Attribute{
					Name:        "tags",
					Description: `(Optional) The list of trunk tags to filter. ## Attributes Reference ` + "`" + `id` + "`" + ` is set to the ID of the found trunk. In addition, the following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "all_tags",
					Description: `The set of string tags applied on the trunk.`,
				},
				resource.Attribute{
					Name:        "sub_port",
					Description: `The set of the trunk subports. The structure of each subport is described below. The ` + "`" + `sub_port` + "`" + ` attribute has fields below:`,
				},
				resource.Attribute{
					Name:        "port_id",
					Description: `The ID of the trunk subport.`,
				},
				resource.Attribute{
					Name:        "segmentation_type",
					Description: `The segmenation tecnology used, e.g., "vlan".`,
				},
				resource.Attribute{
					Name:        "segmentation_id",
					Description: `The numeric id of the subport segment.`,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "all_tags",
					Description: `The set of string tags applied on the trunk.`,
				},
				resource.Attribute{
					Name:        "sub_port",
					Description: `The set of the trunk subports. The structure of each subport is described below. The ` + "`" + `sub_port` + "`" + ` attribute has fields below:`,
				},
				resource.Attribute{
					Name:        "port_id",
					Description: `The ID of the trunk subport.`,
				},
				resource.Attribute{
					Name:        "segmentation_type",
					Description: `The segmenation tecnology used, e.g., "vlan".`,
				},
				resource.Attribute{
					Name:        "segmentation_id",
					Description: `The numeric id of the subport segment.`,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_sharedfilesystem_availability_zones_v2",
			Category:         "Shared Filesystem / Manila",
			ShortDescription: `Get a list of Shared File System availability zones from OpenStack`,
			Description:      ``,
			Keywords: []string{
				"shared",
				"filesystem",
				"manila",
				"sharedfilesystem",
				"availability",
				"zones",
				"v2",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V2 Shared File System client. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used. ## Attributes Reference ` + "`" + `id` + "`" + ` is set to hash of the returned zone list. In addition, the following attributes are exported:`,
				},
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "names",
					Description: `The names of the availability zones, ordered alphanumerically.`,
				},
			},
			Attributes: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "names",
					Description: `The names of the availability zones, ordered alphanumerically.`,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_sharedfilesystem_share_v2",
			Category:         "Shared Filesystem / Manila",
			ShortDescription: `Get information on an Shared File System share.`,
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
					Description: `(Optional) The region in which to obtain the V2 Shared File System client. A Shared File System client is needed to read a share. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Optional) The name of the share.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `(Optional) The human-readable description for the share.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `(Optional) The owner of the share.`,
				},
				resource.Attribute{
					Name:        "snapshot_id",
					Description: `(Optional) The UUID of the share's base snapshot.`,
				},
				resource.Attribute{
					Name:        "share_network_id",
					Description: `(Optional) The UUID of the share's share network.`,
				},
				resource.Attribute{
					Name:        "export_location_path",
					Description: `(Optional) The export location path of the share. Available since Manila API version 2.35.`,
				},
				resource.Attribute{
					Name:        "metadata",
					Description: `(Optional) One or more metadata key and value pairs as a dictionary of strings.`,
				},
				resource.Attribute{
					Name:        "status",
					Description: `(Optional) A share status filter. A valid value is ` + "`" + `creating` + "`" + `, ` + "`" + `error` + "`" + `, ` + "`" + `available` + "`" + `, ` + "`" + `deleting` + "`" + `, ` + "`" + `error_deleting` + "`" + `, ` + "`" + `manage_starting` + "`" + `, ` + "`" + `manage_error` + "`" + `, ` + "`" + `unmanage_starting` + "`" + `, ` + "`" + `unmanage_error` + "`" + `, ` + "`" + `unmanaged` + "`" + `, ` + "`" + `extending` + "`" + `, ` + "`" + `extending_error` + "`" + `, ` + "`" + `shrinking` + "`" + `, ` + "`" + `shrinking_error` + "`" + `, or ` + "`" + `shrinking_possible_data_loss_error` + "`" + `.`,
				},
				resource.Attribute{
					Name:        "is_public",
					Description: `(Optional) The level of visibility for the share. length. ## Attributes Reference ` + "`" + `id` + "`" + ` is set to the ID of the found share. In addition, the following attributes are exported:`,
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
					Name:        "snapshot_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "share_network_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "export_location_path",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "metadata",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "status",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "is_public",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "availability_zone",
					Description: `The share availability zone.`,
				},
				resource.Attribute{
					Name:        "share_proto",
					Description: `The share protocol.`,
				},
				resource.Attribute{
					Name:        "size",
					Description: `The share size, in GBs.`,
				},
				resource.Attribute{
					Name:        "export_locations",
					Description: `A list of export locations. For example, when a share server has more than one network interface, it can have multiple export locations.`,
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
					Name:        "snapshot_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "share_network_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "export_location_path",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "metadata",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "status",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "is_public",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "availability_zone",
					Description: `The share availability zone.`,
				},
				resource.Attribute{
					Name:        "share_proto",
					Description: `The share protocol.`,
				},
				resource.Attribute{
					Name:        "size",
					Description: `The share size, in GBs.`,
				},
				resource.Attribute{
					Name:        "export_locations",
					Description: `A list of export locations. For example, when a share server has more than one network interface, it can have multiple export locations.`,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_sharedfilesystem_sharenetwork_v2",
			Category:         "Shared Filesystem / Manila",
			ShortDescription: `Get information on an Shared File System share network.`,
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
					Description: `(Optional) The region in which to obtain the V2 Shared File System client. A Shared File System client is needed to read a share network. If omitted, the ` + "`" + `region` + "`" + ` argument of the provider is used.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Optional) The name of the share network.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `(Optional) The human-readable description of the share network.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `(Optional) The owner of the share network.`,
				},
				resource.Attribute{
					Name:        "neutron_net_id",
					Description: `(Optional) The neutron network UUID of the share network.`,
				},
				resource.Attribute{
					Name:        "neutron_subnet_id",
					Description: `(Optional) The neutron subnet UUID of the share network.`,
				},
				resource.Attribute{
					Name:        "security_service_id",
					Description: `(Optional) The security service IDs associated with the share network.`,
				},
				resource.Attribute{
					Name:        "network_type",
					Description: `(Optional) The share network type. Can either be VLAN, VXLAN, GRE, or flat.`,
				},
				resource.Attribute{
					Name:        "segmentation_id",
					Description: `(Optional) The share network segmentation ID.`,
				},
				resource.Attribute{
					Name:        "cidr",
					Description: `(Optional) The share network CIDR.`,
				},
				resource.Attribute{
					Name:        "ip_version",
					Description: `(Optional) The IP version of the share network. Can either be 4 or 6. ## Attributes Reference ` + "`" + `id` + "`" + ` is set to the ID of the found share network . In addition, the following attributes are exported:`,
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
					Name:        "security_service_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "network_type",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "segmentation_id",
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
					Name:        "security_service_ids",
					Description: `The list of security service IDs associated with the share network.`,
				},
			},
			Attributes: []resource.Attribute{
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
					Name:        "security_service_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "network_type",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "segmentation_id",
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
					Name:        "security_service_ids",
					Description: `The list of security service IDs associated with the share network.`,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_sharedfilesystem_snapshot_v2",
			Category:         "Shared Filesystem / Manila",
			ShortDescription: `Get information on an Shared File System snapshot.`,
			Description:      ``,
			Keywords: []string{
				"shared",
				"filesystem",
				"manila",
				"sharedfilesystem",
				"snapshot",
				"v2",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V2 Shared File System client.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Optional) The name of the snapshot.`,
				},
				resource.Attribute{
					Name:        "description",
					Description: `(Optional) The human-readable description of the snapshot.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `(Optional) The owner of the snapshot.`,
				},
				resource.Attribute{
					Name:        "status",
					Description: `(Optional) A snapshot status filter. A valid value is ` + "`" + `available` + "`" + `, ` + "`" + `error` + "`" + `, ` + "`" + `creating` + "`" + `, ` + "`" + `deleting` + "`" + `, ` + "`" + `manage_starting` + "`" + `, ` + "`" + `manage_error` + "`" + `, ` + "`" + `unmanage_starting` + "`" + `, ` + "`" + `unmanage_error` + "`" + ` or ` + "`" + `error_deleting` + "`" + `. ## Attributes Reference ` + "`" + `id` + "`" + ` is set to the ID of the found snapshot. In addition, the following attributes are exported:`,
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
					Name:        "status",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "size",
					Description: `The snapshot size, in GBs.`,
				},
				resource.Attribute{
					Name:        "share_id",
					Description: `The UUID of the source share that was used to create the snapshot.`,
				},
				resource.Attribute{
					Name:        "share_proto",
					Description: `The file system protocol of a share snapshot.`,
				},
				resource.Attribute{
					Name:        "share_size",
					Description: `The share snapshot size, in GBs.`,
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
					Name:        "project_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "status",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "size",
					Description: `The snapshot size, in GBs.`,
				},
				resource.Attribute{
					Name:        "share_id",
					Description: `The UUID of the source share that was used to create the snapshot.`,
				},
				resource.Attribute{
					Name:        "share_proto",
					Description: `The file system protocol of a share snapshot.`,
				},
				resource.Attribute{
					Name:        "share_size",
					Description: `The share snapshot size, in GBs.`,
				},
			},
		},
		&resource.Resource{
			Name:             "",
			Type:             "openstack_workflow_workflow_v2",
			Category:         "Workflow / Mistral",
			ShortDescription: `Get information on a workflow.`,
			Description:      ``,
			Keywords: []string{
				"workflow",
				"mistral",
				"v2",
			},
			Arguments: []resource.Attribute{
				resource.Attribute{
					Name:        "region",
					Description: `(Optional) The region in which to obtain the V2 Workflow client.`,
				},
				resource.Attribute{
					Name:        "name",
					Description: `(Optional) The name of the workflow.`,
				},
				resource.Attribute{
					Name:        "namespace",
					Description: `(Optional) The namespace of the workflow.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `(Optional) The id of the project to retrieve the workflow. Requires admin privileges. ## Attributes Reference ` + "`" + `id` + "`" + ` is set to the ID of the found workflow. In addition, the following attributes are exported:`,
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
					Name:        "namespace",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "input",
					Description: `A set of input parameters required for workflow execution.`,
				},
				resource.Attribute{
					Name:        "definition",
					Description: `The workflow definition in Mistral v2 DSL.`,
				},
				resource.Attribute{
					Name:        "tags",
					Description: `A set of string tags for the workflow.`,
				},
				resource.Attribute{
					Name:        "scope",
					Description: `Scope (private or public).`,
				},
				resource.Attribute{
					Name:        "created_at",
					Description: `The date the workflow was created.`,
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
					Name:        "namespace",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "project_id",
					Description: `See Argument Reference above.`,
				},
				resource.Attribute{
					Name:        "input",
					Description: `A set of input parameters required for workflow execution.`,
				},
				resource.Attribute{
					Name:        "definition",
					Description: `The workflow definition in Mistral v2 DSL.`,
				},
				resource.Attribute{
					Name:        "tags",
					Description: `A set of string tags for the workflow.`,
				},
				resource.Attribute{
					Name:        "scope",
					Description: `Scope (private or public).`,
				},
				resource.Attribute{
					Name:        "created_at",
					Description: `The date the workflow was created.`,
				},
			},
		},
	}

	dataSourcesMap = map[string]int{

		"openstack_blockstorage_availability_zones_v3":       0,
		"openstack_blockstorage_quotaset_v3":                 1,
		"openstack_blockstorage_snapshot_v3":                 2,
		"openstack_blockstorage_volume_v3":                   3,
		"openstack_compute_aggregate_v2":                     4,
		"openstack_compute_availability_zones_v2":            5,
		"openstack_compute_flavor_v2":                        6,
		"openstack_compute_hypervisor_v2":                    7,
		"openstack_compute_instance_v2":                      8,
		"openstack_compute_keypair_v2":                       9,
		"openstack_compute_limits_v2":                        10,
		"openstack_compute_quotaset_v2":                      11,
		"openstack_compute_servergroup_v2":                   12,
		"openstack_containerinfra_cluster_v1":                13,
		"openstack_containerinfra_clustertemplate_v1":        14,
		"openstack_containerinfra_nodegroup_v1":              15,
		"openstack_dns_zone_share_v2":                        16,
		"openstack_dns_zone_v2":                              17,
		"openstack_fw_group_v2":                              18,
		"openstack_fw_policy_v2":                             19,
		"openstack_fw_rule_v2":                               20,
		"openstack_identity_auth_scope_v3":                   21,
		"openstack_identity_endpoint_v3":                     22,
		"openstack_identity_group_v3":                        23,
		"openstack_identity_project_ids_v3":                  24,
		"openstack_identity_project_v3":                      25,
		"openstack_identity_role_v3":                         26,
		"openstack_identity_service_v3":                      27,
		"openstack_identity_user_v3":                         28,
		"openstack_images_image_ids_v2":                      29,
		"openstack_images_image_v2":                          30,
		"openstack_keymanager_container_v1":                  31,
		"openstack_keymanager_secret_v1":                     32,
		"openstack_lb_flavor_v2":                             33,
		"openstack_lb_flavorprofile_v2":                      34,
		"openstack_lb_listener_v2":                           35,
		"openstack_lb_loadbalancer_v2":                       36,
		"openstack_lb_pool_v2":                               37,
		"openstack_loadbalancer_flavor_v2":                   38,
		"openstack_networking_addressscope_v2":               39,
		"openstack_networking_floatingip_v2":                 40,
		"openstack_networking_network_v2":                    41,
		"openstack_networking_port_ids_v2":                   42,
		"openstack_networking_port_v2":                       43,
		"openstack_networking_qos_bandwidth_limit_rule_v2":   44,
		"openstack_networking_qos_dscp_marking_rule_v2":      45,
		"openstack_networking_qos_minimum_bandwidth_rule_v2": 46,
		"openstack_networking_qos_policy_v2":                 47,
		"openstack_networking_quota_v2":                      48,
		"openstack_networking_router_v2":                     49,
		"openstack_networking_secgroup_v2":                   50,
		"openstack_networking_segment_v2":                    51,
		"openstack_networking_subnet_ids_v2":                 52,
		"openstack_networking_subnet_v2":                     53,
		"openstack_networking_subnetpool_v2":                 54,
		"openstack_networking_trunk_v2":                      55,
		"openstack_sharedfilesystem_availability_zones_v2":   56,
		"openstack_sharedfilesystem_share_v2":                57,
		"openstack_sharedfilesystem_sharenetwork_v2":         58,
		"openstack_sharedfilesystem_snapshot_v2":             59,
		"openstack_workflow_workflow_v2":                     60,
	}
)

func GetDataSource(r string) (*resource.Resource, error) {
	rs, ok := dataSourcesMap[r]
	if !ok {
		return nil, fmt.Errorf("datasource %q not found", r)
	}
	return DataSources[rs], nil
}
