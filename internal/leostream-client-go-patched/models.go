package leostream

// Centers -
type CenterSummary struct {
	ID           int64  `json:"id,omitempty"`
	Name         string `json:"name,omitempty"`
	Os           string `json:"os,omitempty"`
	Flavor       string `json:"flavor,omitempty"`
	Online       int64  `json:"online,omitempty"`
	Status       int64  `json:"status,omitempty"`
	Status_label string `json:"status_label,omitempty"`
	Center_type  string `json:"type,omitempty"`
	Type_label   string `json:"type_label,omitempty"`
}

// Center -
type Center struct {
	ID                int64            `json:"id,omitempty"`
	Status            int64            `json:"status,omitempty"`
	Center_definition CenterDefinition `json:"center_definition,omitempty"`
	Status_label      string           `json:"status_label,omitempty"`
	Uuid              string           `json:"uuid,omitempty"`
	Images            []AwsImage       `json:"images,omitempty"`
	Updated           string           `json:"updated,omitempty"`
	Online            int64            `json:"online,omitempty"`
	Needs_upgrade     int64            `json:"needs_upgrade,omitempty"`
	Center_info       *CenterInfo      `json:"center_info,omitempty"`
	Created           string           `json:"created,omitempty"`
	Active            int64            `json:"active,omitempty"`
}

// Center - stored
type CenterStored struct {
	Stored_data Center `json:"stored_data,omitempty"`
}

type CenterDefinition struct {
	Name                  string `json:"name,omitempty"`
	Type                  string `json:"type"`
	Type_label            string `json:"type_label"`
	Vc_datacenter         string `json:"vc_datacenter"`
	Vc_auth_method        string `json:"vc_auth_method"`
	Vc_name               string `json:"vc_name"`
	Vc_password           string `json:"vc_password,omitempty"`
	Proxy_address         string `json:"proxy_address"`
	Notes                 string `json:"notes"`
	Allow_rogue           int64  `json:"allow_rogue"`
	Init_unavailable      int64  `json:"init_unavailable"`
	New_as_deletable      int64  `json:"new_as_deletable"`
	Offer_vms             int64  `json:"off_vms,omitempty"`
	Poll_interval         int64  `json:"poll_interval"`
	Allow_rogue_policy_id int64  `json:"allow_rogue_policy_id"`
	Continuous_autotag    int64  `json:"continuous_autotag"`
	Wait_inst_status      int64  `json:"wait_inst_status"`
	Wait_sys_status       int64  `json:"wait_sys_status"`
	Custom_code           string `json:"_custom_code,omitempty"`
	Custom_endpoint       string `json:"_custom_endpoint,omitempty"`
	Custom_name           string `json:"_custom_name,omitempty"`
}

type CenterInfo struct {
	Aws_sec_groups []Aws_sec_groups `json:"aws_sec_groups,omitempty"`
	Aws_sizes      []string         `json:"aws_sizes,omitempty"`
	Aws_sub_nets   []string         `json:"aws_sub_nets,omitempty"`
	Os             string           `json:"os,omitempty"`
	Os_version     string           `json:"os_version,omitempty"`
}

type Aws_sec_groups struct {
	Gdesc string `json:"gDesc,omitempty"`
	Gid   string `json:"gId,omitempty"`
	Gname string `json:"gName,omitempty"`
	Vpcid string `json:"vpcId,omitempty"`
}

type AwsImage struct {
	ID   int64  `json:"id,omitempty"`
	Name string `json:"name,omitempty"`
}

// Gateway -
type Gateway struct {
	ID               int64  `json:"id,omitempty"`
	Name             string `json:"name"`
	Address          string `json:"address"`
	Address_private  string `json:"address_private"`
	Load_balancer_id int64  `json:"load_balancer_id"`
	Use_src_ip       int64  `json:"use_src_ip"`
	Notes            string `json:"notes"`
}

type GatewayStored struct {
	ID               int64  `json:"id"`
	Name             string `json:"name"`
	Address          string `json:"address"`
	Address_private  string `json:"address_private"`
	Load_balancer_id int64  `json:"load_balancer_id"`
	Use_src_ip       int64  `json:"use_src_ip"`
	Notes            string `json:"notes"`
	Created          string `json:"created"`
	Updated          string `json:"updated"`
	Online           int64  `json:"online"`
}

type GatewaysStored struct {
	Stored_data GatewayStored `json:"stored_data,omitempty"`
}

// Gateway cluster-
type GatewayCluster struct {
	ID               int64  `json:"id,omitempty"`
	Name             string `json:"name"`
	Address          string `json:"address"`
	Load_balance_via string `json:"load_balance_via"`
	Use_src_ip       int64  `json:"use_src_ip"`
	Notes            string `json:"notes"`
}

type GatewayClusterStored struct {
	ID               int64  `json:"id"`
	Name             string `json:"name"`
	Address          string `json:"address"`
	Load_balance_via string `json:"load_balance_via"`
	Use_src_ip       int64  `json:"use_src_ip"`
	Notes            string `json:"notes"`
	Created          string `json:"created"`
	Updated          string `json:"updated"`
}

type GatewayClustersStored struct {
	Stored_data GatewayClusterStored `json:"stored_data,omitempty"`
}

type Provision struct {
	Provision_on_off             int64             `json:"provision_on_off"`
	Provision_tenant_id          int64             `json:"provision_tenant_id"`
	Provision_threshold          int64             `json:"provision_threshold"`
	Provision_vm_id              int64             `json:"provision_vm_id,omitempty"`
	Provision_vm_name            string            `json:"provision_vm_name"`
	Provision_vm_name_next_value int64             `json:"provision_vm_name_next_value"`
	Provision_vm_display_name    string            `json:"provision_vm_display_name"`
	Provision_url                string            `json:"provision_url"`
	Provision_server_id          int64             `json:"provision_server_id"`
	Provision_max                int64             `json:"provision_max"`
	Provision_limits_enforce     int64             `json:"provision_limits_enforce"`
	Mark_deletable               int64             `json:"mark_deletable"`
	Time_limits                  *[]PoolTimeLimits `json:"time_limits,omitempty"`
	Center                       *PoolAwsCenter    `json:"center,omitempty"`
}

type ProvisioningActions struct {
	Prov_action_action     string `json:"prov_action_action,omitempty"`
	Prov_action_wait_unit  string `json:"prov_action_wait_unit,omitempty"`
	// omitempty is intentionally dropped here: the broker requires
	// prov_action_wait_value on every action, but 0 is a valid wait value
	// (e.g. the terminal set_available action), so omitempty would silently
	// drop it from the request body.
	Prov_action_wait_value int64 `json:"prov_action_wait_value"`
}

type PoolAwsCenter struct {
	ID                      int64                 `json:"id,omitempty"`
	Name                    string                `json:"name,omitempty"`
	Type                    string                `json:"type,omitempty"`
	Aws_size                string                `json:"aws_size,omitempty"`
	Aws_t2_unlimited        int64                 `json:"aws_t2_unlimited,omitempty"`
	Aws_iam_name            string                `json:"aws_iam_name,omitempty"`
	Aws_sub_net             string                `json:"aws_sub_net,omitempty"`
	Aws_sec_group           string                `json:"aws_sec_group,omitempty"`
	Aws_vpc_id              string                `json:"aws_vpc_id,omitempty"`
	Vc_resource_pool_id     int64                 `json:"vc_resource_pool_id,omitempty"`
	Vc_spec_file_id         int64                 `json:"vc_spec_file_id,omitempty"`
	Provision_method        string                `json:"provision_method,omitempty"`
	Launch_template_version string                `json:"launch_template_version,omitempty"`
	Provisioning_actions    []ProvisioningActions `json:"provisioning_actions,omitempty"`
}

// Pool summary
type PoolSummary struct {
	ID                  int64  `json:"id,omitempty"`
	Name                string `json:"name,omitempty"`
	Assigned_vm         int64  `json:"assigned_vm,omitempty"`
	Available_vm        int64  `json:"available_vm,omitempty"`
	Unavailable_vm      int64  `json:"unavailable_vm,omitempty"`
	Total_vm            int64  `json:"total_vm,omitempty"`
	Parent_pool_id      int64  `json:"parent_pool_id,omitempty"`
	Total_agent_running int64  `json:"total_agent_running,omitempty"`
	Total_connected     int64  `json:"total_connected,omitempty"`
	Total_logged_in     int64  `json:"total_logged_in,omitempty"`
	Total_vm_running    int64  `json:"total_vm_running,omitempty"`
	Total_vm_stopped    int64  `json:"total_vm_stopped,omitempty"`
	Total_vm_suspended  int64  `json:"total_vm_suspended,omitempty"`
}

// Pool -
type Pool struct {
	ID                         int64           `json:"id,omitempty"`
	Name                       string          `json:"name"`
	Display_name               string          `json:"display_name,omitempty"`
	Notes                      string          `json:"notes,omitempty"`
	Running_desktops_threshold int64           `json:"running_desktops_threshold,omitempty"`
	Pool_definition            *PoolDefinition `json:"pool_definition,omitempty"`
	Provision                  *Provision      `json:"provision,omitempty"`
	PoolStats                  *PoolStats      `json:"pool_stats,omitempty"`
	Pool_domain                *PoolDomain     `json:"pool_domain,omitempty"`
	Log                        *PoolLog        `json:"log,omitempty"`
	Vms_list                   *[]Vms          `json:"vms_list,omitempty"`
	Is_root                    int64           `json:"is_root,omitempty"`
	Pool_type                  string          `json:"pool_type,omitempty"`
	Read_only                  int64           `json:"read_only,omitempty"`
	Vc_datastore_id            int64           `json:"vc_datastore_id,omitempty"`
}

type Vms struct {
	Display_name   string `json:"display_name,omitempty"`
	Hda_status     string `json:"hda_status,omitempty"`
	Id             int64  `json:"id,omitempty"`
	Name           string `json:"name,omitempty"`
	Out_of_service int64  `json:"out_of_service,omitempty"`
	Status         int64  `json:"status,omitempty"`
	User_id        int64  `json:"user_id,omitempty"`
}

type PoolDefinition struct {
	Restrict_by             string           `json:"restrict_by,omitempty"`
	Restrict_by_desc        string           `json:"restrict_by_desc,omitempty"`
	Parent_pool_id          int64            `json:"parent_pool_id,omitempty"`
	Parent_pool_name        string           `json:"parent_pool_name,omitempty"`
	Vm_tags                 []string         `json:"vm_tags,omitempty"`
	Vm_tags_join            string           `json:"vm_tags_join,omitempty"`
	Pool_attribute_join     string           `json:"pool_attribute_join,omitempty"`
	Adhoc_vms               []int64          `json:"adhoc_vms,omitempty"`
	Adhoc_vc_hosts          []int64          `json:"adhoc_vc_hosts,omitempty"`
	Adhoc_vc_clusters       []int64          `json:"adhoc_vc_clusters,omitempty"`
	Adhoc_vc_resource_pools []int64          `json:"adhoc_vc_resource_pools,omitempty"`
	Never_rogue             int64            `json:"never_rogue"`
	Server_ids              []int64          `json:"server_ids"`
	Use_vmotion             int64            `json:"use_vmotion"`
	Vm_server_distribution  int64            `json:"vm_server_distribution,omitempty"`
	Attributes              []PoolAttributes `json:"attributes,omitempty"`
}

type PoolAttributes struct {
	Vm_table_field     string `json:"vm_table_field,omitempty"`
	Ad_attribute_field string `json:"ad_attribute_field,omitempty"`
	Vm_gpu_field       string `json:"vm_gpu_field,omitempty"`
	Text_to_match      string `json:"text_to_match,omitempty"`
	Condition_type     string `json:"condition_type,omitempty"`
}

type PoolTimeLimits struct {
	Provision_time_day       int64  `json:"provision_time_day,omitempty"`
	Provision_time_start     string `json:"provision_time_start,omitempty"`
	Provision_time_stop      string `json:"provision_time_stop,omitempty"`
	Provision_time_threshold int64  `json:"provision_time_threshold,omitempty"`
	Provision_time_max_size  int64  `json:"provision_time_max_size,omitempty"`
}

type PoolDomain struct {
	Domain_join                     int64                    `json:"domain_join,omitempty"`
	Domain_join_ou                  string                   `json:"domain_join_ou,omitempty"`
	Domain_join_hostname_as_vm_name int64                    `json:"domain_join_hostname_as_vm_name,omitempty"`
	Domain_join_remove_on_delete    int64                    `json:"domain_join_remove_on_delete,omitempty"`
	Remote_authentication           PoolRemoteAuthentication `json:"remote_authentication,omitempty"`
	Pool_join_ad_groups             []PoolJoinAdGroups       `json:"pool_join_ad_groups,omitempty"`
}

type PoolJoinAdGroups struct {
	Group_dn string `json:"group_dn,omitempty"`
}

type PoolRemoteAuthentication struct {
	Domain_join_remote_authentication_id int64  `json:"domain_join_remote_authentication_id,omitempty"`
	Name                                 string `json:name,omitempty`
}

type PoolLog struct {
	Log_information_threshold int64             `json:"log_information_threshold,omitempty"`
	Log_warning_threshold     int64             `json:"log_warning_threshold,omitempty"`
	Log_error_threshold       int64             `json:"log_error_threshold,omitempty"`
	Retain_history            PoolRetainHistory `json:"retain_history,omitempty"`
}

type PoolRetainHistory struct {
	Pool_history_age      int64 `json:"pool_history_age,omitempty"`
	Pool_history_interval int64 `json:"pool_history_interval,omitempty"`
}

type PoolStats struct {
	Counts_updated      string `json:"counts_updated,omitempty"`
	Total_vm            int64  `json:"total_vm,omitempty"`
	Total_agent_running int64  `json:"total_agent_running,omitempty"`
	Total_vm_running    int64  `json:"total_vm_running,omitempty"`
	Total_vm_stopped    int64  `json:"total_vm_stopped,omitempty"`
	Total_vm_suspended  int64  `json:"total_vm_suspended,omitempty"`
	Total_logged_in     int64  `json:"total_logged_in,omitempty"`
	Total_connected     int64  `json:"total_connected,omitempty"`
	Assigned_vm         int64  `json:"assigned_vm,omitempty"`
	Available_vm        int64  `json:"available_vm,omitempty"`
	Unavailable_vm      int64  `json:"unavailable_vm,omitempty"`
}

type PoolsStored struct {
	Stored_data Pool `json:"stored_data,omitempty"`
}

// Policy -
type Policy struct {
	ID    int64  `json:"id,omitempty"`
	Name  string `json:"name"`
	Notes string `json:"notes,omitempty"`
}

type PoliciesStored struct {
	Stored_data Policy `json:"stored_data,omitempty"`
}

// PoolAssignmentSummary -
type PoolAssignmentSummary struct {
	ID        int64  `json:"id,omitempty"`
	Pool_name string `json:"pool_name,omitempty"`
	Pool_id   int64  `json:"pool_id,omitempty"`
}

// PoolAssignment -
type PoolAssignment struct {
	ID                     int64                  `json:"id,omitempty"`
	Pool_id                int64                  `json:"pool_id"`
	Policy_id              int64                  `json:"policy_id"`
	Offer_filter           string                 `json:"offer_filter,omitempty"`
	Offer_filter_json      *PoolAssignmentFilters `json:"offer_filter_json,omitempty"`
	Plan_protocol_id       int64                  `json:"plan_protocol_id"`
	Plan_power_control_id  int64                  `json:"plan_power_control_id"`
	Plan_release_id        int64                  `json:"plan_release_id"`
	Offer_quantity         int64                  `json:"offer_quantity,omitempty"`
	Display_mode           string                 `json:"display_mode,omitempty"`
	Start_if_stopped       int64                  `json:"start_if_stopped"`
	Power_on               int64                  `json:"power_on"`
	On_assign_url          string                 `json:"on_assign_url,omitempty"`
	On_assign_url_cb       int64                  `json:"on_assign_url_cb,omitempty"`
	On_assign_url_timeout int64                  `json:"on_assign_url_timeout,omitempty"`
}

type PoolAssignmentFilters struct {
	Filters []Filters `json:"filters,omitempty"`
	Join    string    `json:"join,omitempty"`
}

type Filters struct {
	Offer_filter_attribute string `json:"offer_filter_attribute,omitempty"`
	Offer_filter_condition string `json:"offer_filter_condition,omitempty"`
	Offer_filter_value     string `json:"offer_filter_value,omitempty"`
}

type PoolAssignmentssStored struct {
	Stored_data PoolAssignment `json:"stored_data,omitempty"`
}
