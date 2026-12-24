package vmmanager6

import (
	"fmt"
	"encoding/json"
	"time"
	"sort"
	"strings"
)
type DiskInfo struct {
	Id         int    `json:"id"`
	Name       string `json:"name"`
	SizeMib    int    `json:"size_mib"`
	Storage    struct {
		Id   int    `json:"id"`
		Name string `json:"name"`
	} `json:"storage"`
	Tags       []int  `json:"tags"`
	ExpandPart string `json:"expand_part"`
	Bus        string `json:"bus"`
	BootOrder int `json:"-"`
	IsMain    bool `json:"-"`
	HostId    int `json:"-"`
	Host struct {
		Id        int    `json:"id"`
		Name      string `json:"name"`
		BootOrder int    `json:"boot_order"`
		IsMain    bool   `json:"is_main"`
		Bus       string `json:"bus"`
	} `json:"host"`
	LiveResize bool `json:"live_resize"`
}
type ConfigDisk struct {
	Size		int	    `json:"disk_mib"`
	Id		int	    `json:"id"`
}
type ClusterConfig struct {
	Id		int	    `json:"id"`
	DatacenterType  string	    `json:"datacenter_type"`
	Name		string	    `json:"name"`
	Type		string	    `json:"virtualization_type"`
}
type NodeConfig struct {
	Id		int	    `json:"id"`
	Name		string	    `json:"name"`
}
type AccountConfig struct {
	Email		string	    `json:"email"`
	Id		int	    `json:"id"`
}
type OsConfig struct {
	Id		int	    `json:"id"`
}
type IpConfig struct {
	Domain		string		`json:"domain"`
	Family		int 		`json:"family"`
	Gateway 	string		`json:"gateway"`
	Id  		int 		`json:"id"`
	Addr 		string		`json:"ip_addr"`
	Mask	 	string		`json:"mask"`
	NetId		int 		`json:"network"`
}
type Ipv4Config struct {
	Interface	string	    `json:"interface"`
	Ip		string	    `json:"ip"`
}
type RecipeParamsConfig struct {
	Name		string		`json:"name"`
	Value		string		`json:"value"`
}
type RecipeConfig struct {
	Recipe 		int 		`json:"recipe"`
	Params 		[]RecipeParamsConfig	`json:"recipe_params"`
}
// DiskConfig описывает диск для создания ВМ
type DiskConfig struct {
	SizeMib    int    `json:"size_mib"`
	Storage    int    `json:"storage,omitempty"`
	BootOrder  int    `json:"boot_order,omitempty"`
	Tags       []int  `json:"tags,omitempty"`
	Name       string `json:"name,omitempty"`
	ExpandPart string `json:"expand_part,omitempty"`
	Bus        string `json:"bus,omitempty"`
}
// ConfigQemu - VMmanager6 API QEMU options
type ConfigQemu struct {
	Name                string        `json:"name"`
	Description         string        `json:"comment"`
	QemuCores           int           `json:"cpu_number"`
	Memory              int           `json:"ram_mib"`
	EfiBoot             bool          `json:"efi_boot"`
	GpuPassthroughCount int           `json:"gpu_passthrough_count"`
	QemuDisks           ConfigDisk    `json:"disk"`
	Cluster             ClusterConfig `json:"cluster"`
	Node                NodeConfig    `json:"node"`
	Account             AccountConfig `json:"account"`
	Domain              string        `json:"domain"`
	Os                  OsConfig      `json:"os"`
	AntiSpoofing        bool          `json:"anti_spoofing"`
	CpuMode             string        `json:"cpu_mode"`
	IPv4                []Ipv4Config  `json:"ip4"`
	HotPlug             bool          `json:"hot_plug"`
	LiveResize          bool          `json:"live_resize"`
	IsProtected         bool          `json:"is_protected"`
    ExtendedProtection  bool          `json:"extended_protection"`
}
type ConfigNewQemu struct {
	Name                string         `json:"name"`
	Description         string         `json:"comment"`
	QemuCores           int            `json:"cpu_number,omitempty"`
	Memory              int            `json:"ram_mib,omitempty"`
	EfiBoot             bool           `json:"efi_boot,omitempty"`
	GpuPassthroughCount int            `json:"gpu_passthrough_count,omitempty"`
	Disks               []DiskConfig   `json:"disks,omitempty"`
	Cluster             int            `json:"cluster"`
	Account             int            `json:"account"`
	Node                int            `json:"node,omitempty"`
	Domain              string         `json:"domain"`
	Os                  int            `json:"os"`
	Anti_spoofing       bool           `json:"anti_spoofing"`
	IPv4                int            `json:"ipv4_number"`
	IPv4Pools           []int          `json:"ipv4_pool"`
	Password            string         `json:"password"`
	Recipes             []RecipeConfig `json:"recipe_list"`
	CustomInterfaces    []interface{}  `json:"custom_interfaces"`
	Vxlans              []interface{}  `json:"vxlan"`
	Preset              int            `json:"preset"`
	CpuMode             string         `json:"cpu_mode,omitempty"`
	FirewallRules       []FirewallRule `json:"firewall_rules,omitempty"`
	HotPlug             bool           `json:"hot_plug"`
	LiveResize          bool           `json:"live_resize"`
}
type VmProtection struct {
    IsProtected        bool `json:"is_protected"`
    ExtendedProtection bool `json:"extended_protection"`
}
type ReinstallOS struct {
	Id		int         `json:"os"`
	Password	string      `json:"password"`
	EmailMode	string      `json:"send_email_mode"`
}
type ResourcesQemu struct {
    Cores		 int	`json:"cpu_number"`
    Memory		 int	`json:"ram_mib"`
    CpuMode		 string `json:"cpu_mode"`
	EfiBoot	 bool	`json:"efi_boot"`
	AntiSpoofing bool   `json:"anti_spoofing"`
}
type HostIface struct {
	Id            int      `json:"id"`
	Name          string   `json:"name"`
	Bridge        string   `json:"bridge"`
	BridgeId      int      `json:"bridge_id"`
	IsMainNetwork bool     `json:"is_main_network"`
	NetworkType   string   `json:"network_type"`
	Mac           string   `json:"mac"`
	Model         string   `json:"model"`
	Ip            []string `json:"ip"`
	Vxlan         int      `json:"vxlan"`
	IpNet         int      `json:"ipnet"`
}

type NodeIface struct {
	Id   int    `json:"id"`
	Name string `json:"name"`
	Type string `json:"type"`
	IsMainNetwork bool   `json:"is_main_network"`
}
type FirewallRule struct {
	Action    string   `json:"action"`
	Direction string   `json:"direction"`
	Protocols []string `json:"protocols"`
	PortStart int      `json:"portstart"`
	PortEnd   int      `json:"portend"`
}
func (c *Client) SetMainDisk(vmr *VmRef, diskId int) error {
	url := fmt.Sprintf("/vm/v3/host/%d/disk/%d", vmr.vmId, diskId)
	params := map[string]interface{}{"is_main": true}
	var data map[string]interface{}
	_, err := c.session.PostJSON(url, nil, nil, &params, &data)
	if err != nil {
		return fmt.Errorf("error setting disk %d as main for VM %d: %v", diskId, vmr.vmId, err)
	}
	if data == nil {
		return fmt.Errorf("can't set disk %d as main for VM %d", diskId, vmr.vmId)
	}
	return c.WaitForCompletion(data)
}
func (c *Client) SetVmDiskOrder(vmr *VmRef, order []map[string]interface{}) error {
	url := fmt.Sprintf("/vm/v3/host/%d/disk_order", vmr.vmId)
	params := map[string]interface{}{"disks": order}
	var data map[string]interface{}
	_, err := c.session.PostJSON(url, nil, nil, &params, &data)
	if err != nil {
		return fmt.Errorf("error setting disk order for VM %d: %v (params: %v)", vmr.vmId, err, params)
	}
	if data == nil {
		return fmt.Errorf("can't set disk order for VM %d", vmr.vmId)
	}
	return c.WaitForCompletion(data)
}
func (c *Client) EditVmDisk(diskId int, params map[string]interface{}) error {
	url := fmt.Sprintf("/vm/v3/disk/%d", diskId)
	var data map[string]interface{}
	_, err := c.session.PostJSON(url, nil, nil, &params, &data)
	if err != nil {
		return fmt.Errorf("error editing disk %d: %v (params: %v)", diskId, err, params)
	}
	if data == nil {
		return fmt.Errorf("can't edit disk %d", diskId)
	}
	return c.WaitForCompletion(data)
}
func (c *Client) LinkVmDisk(vmr *VmRef, diskId int, bus string, isMain bool) error {
	url := fmt.Sprintf("/vm/v3/host/%d/disk/%d", vmr.vmId, diskId)
	params := map[string]interface{}{"bus": bus}
	if isMain {
		params["is_main"] = true // отправляем только когда явно нужен основной
	}
	var data map[string]interface{}
	_, err := c.session.PostJSON(url, nil, nil, &params, &data)
	if err != nil {
		return fmt.Errorf("error linking disk %d to VM %d: %v", diskId, vmr.vmId, err)
	}
	if data == nil {
		return nil
	}
	return c.WaitForCompletion(data)
}

func (c *Client) UnlinkVmDisk(vmr *VmRef, diskId int) error {
	url := fmt.Sprintf("/vm/v3/host/%d/disk/%d", vmr.vmId, diskId)
	var data map[string]interface{}
	_, err := c.session.DeleteJSON(url, nil, nil, nil, &data)
	if err != nil {
		return err
	}
	if data == nil {
		return nil
	}
	return c.WaitForCompletion(data)
}
func (c *Client) CreateVmDisk(vmr *VmRef, nodeId, account int, params map[string]interface{}) (int, error) {
	// bus относится к link, а не к созданию диска
	bus := "virtio"
	if b, ok := params["bus"].(string); ok && b != "" {
		bus = b
	}
	delete(params, "bus")

	if _, ok := params["name"]; !ok {
		params["name"] = fmt.Sprintf("tf-vm%d-disk%d", vmr.vmId, time.Now().UnixNano())
	}
	params["node"] = nodeId
	if account > 0 {
		params["account"] = account
	}
	var data map[string]interface{}
	_, err := c.session.PostJSON("/vm/v3/disk", nil, nil, &params, &data)
	if err != nil {
		return 0, fmt.Errorf("error creating disk: %v (params: %v)", err, params)
	}
	if data == nil {
		return 0, fmt.Errorf("can't create disk (params: %v)", params)
	}
	if err := c.WaitForCompletion(data); err != nil {
		return 0, err
	}
	id, _ := data["id"].(float64)
	diskId := int(id)

	if err := c.LinkVmDisk(vmr, diskId, bus, false); err != nil {
		return diskId, err
	}
	return diskId, nil
}
func (c *Client) DeleteVmDisk(vmr *VmRef, diskId int) error {
	var data map[string]interface{}
	_, err := c.session.DeleteJSON(fmt.Sprintf("/vm/v3/host/%d/disk/%d", vmr.vmId, diskId), nil, nil, nil, &data)
	if err != nil {
		return err
	}
	if data != nil {
		if err := c.WaitForCompletion(data); err != nil {
			return err
		}
	}
	// 2. удалить диск
	var d2 map[string]interface{}
	_, err = c.session.DeleteJSON(fmt.Sprintf("/vm/v3/disk/%d", diskId), nil, nil, nil, &d2)
	if err != nil {
		return err
	}
	if d2 != nil {
		return c.WaitForCompletion(d2)
	}
	return nil
}
func (c *Client) GetNodeBridge(vmr *VmRef, name string) (NodeIface, error) {
	var data map[string]interface{}
	err := c.GetJsonRetryable(fmt.Sprintf("/vm/v3/host/%d/node/network/iface", vmr.vmId), &data, 3)
	if err != nil {
		return NodeIface{}, err
	}
	var ifaces []NodeIface
	if data["list"] != nil {
		j, _ := json.Marshal(data["list"])
		json.Unmarshal(j, &ifaces)
	}
	for _, i := range ifaces {
		if i.Type == "bridge" && i.Name == name {
			return i, nil
		}
	}
	return NodeIface{}, fmt.Errorf("bridge %q not found", name)
}
func (c *Client) CreateVmIface(vmr *VmRef, params map[string]interface{}) (int, error) {
	var data map[string]interface{}
	_, err := c.session.PostJSON(fmt.Sprintf("/vm/v3/host/%d/iface", vmr.vmId), nil, nil, &params, &data)
	if err != nil {
		return 0, fmt.Errorf("error creating iface on VM %d: %v (params: %v)", vmr.vmId, err, params)
	}
	if data == nil {
		return 0, fmt.Errorf("can't create iface on VM %d", vmr.vmId)
	}
	if err := c.WaitForCompletion(data); err != nil {
		return 0, err
	}
	id, _ := data["id"].(float64)
	return int(id), nil
}
func (c *Client) DeleteVmIface(vmr *VmRef, ifaceId int) error {
	var data map[string]interface{}
	_, err := c.session.DeleteJSON(fmt.Sprintf("/vm/v3/host/%d/iface/%d", vmr.vmId, ifaceId), nil, nil, nil, &data)
	if err != nil {
		return err
	}
	if data == nil {
		return nil
	}
	return c.WaitForCompletion(data)
}
func (c *Client) AddVmIp(vmr *VmRef, params map[string]interface{}) error {
	url := fmt.Sprintf("/vm/v3/host/%d/ip", vmr.vmId)
	var data map[string]interface{}
	_, err := c.session.PostJSON(url, nil, nil, &params, &data)
	if err != nil {
		return fmt.Errorf("error adding IP to VM %d: %v (params: %v)", vmr.vmId, err, params)
	}
	if data == nil {
		return fmt.Errorf("can't add IP to VM %d", vmr.vmId)
	}
	return c.WaitForCompletion(data)
}

func (c *Client) DeleteIp(ipId int) error {
	var data map[string]interface{}
	_, err := c.session.DeleteJSON(fmt.Sprintf("/vm/v3/ip/%d", ipId), nil, nil, nil, &data)
	if err != nil {
		return err
	}
	if data == nil {
		return nil
	}
	return c.WaitForCompletion(data)
}
func (c *Client) UpdateVmIfaceIpSettings(vmr *VmRef, ifaceId int, params map[string]interface{}) error {
	url := fmt.Sprintf("/vm/v3/host/%d/iface/%d/ip_settings", vmr.vmId, ifaceId)
	var data map[string]interface{}
	_, err := c.session.PostJSON(url, nil, nil, &params, &data)
	if err != nil {
		return fmt.Errorf("error updating IP settings of iface %d (VM %d): %v (params: %v)",
			ifaceId, vmr.vmId, err, params)
	}
	if data == nil {
		return fmt.Errorf("can't update IP settings of iface %d (VM %d)", ifaceId, vmr.vmId)
	}
	return c.WaitForCompletion(data)
}
func (c *Client) GetVxlanIpnets(vxlanId int) (map[int]string, error) {
	var data map[string]interface{}
	err := c.GetJsonRetryable(fmt.Sprintf("/vm/v3/vxlan/%d", vxlanId), &data, 3)
	if err != nil {
		return nil, err
	}
	raw, _ := json.Marshal(data["ipnets"])
	var items []struct {
		Id   int    `json:"id"`
		Name string `json:"name"`
	}
	if err := json.Unmarshal(raw, &items); err != nil {
		return nil, err
	}
	out := map[int]string{}
	for _, it := range items {
		out[it.Id] = it.Name // "192.168.0.0/24"
	}
	return out, nil
}
func (c *Client) GetVmIfaces(vmr *VmRef) (ifaces []HostIface, err error) {
	var data map[string]interface{}
	err = c.GetJsonRetryable(fmt.Sprintf("/vm/v3/host/%d/iface", vmr.vmId), &data, 3)
	if err != nil {
		return nil, err
	}
	if data["list"] == nil {
		return []HostIface{}, nil
	}
	j, _ := json.Marshal(data["list"])
	err = json.Unmarshal(j, &ifaces)
	return
}

// резолв имени бриджа в bridge_id на узле этой ВМ
func (c *Client) BridgeIdByName(vmr *VmRef, name string) (int, error) {
	var data map[string]interface{}
	err := c.GetJsonRetryable(fmt.Sprintf("/vm/v3/host/%d/node/network/iface", vmr.vmId), &data, 3)
	if err != nil {
		return 0, err
	}
	var ifaces []NodeIface
	if data["list"] != nil {
		j, _ := json.Marshal(data["list"])
		if err := json.Unmarshal(j, &ifaces); err != nil {
			return 0, err
		}
	}
	for _, i := range ifaces {
		if i.Type == "bridge" && i.Name == name {
			return i.Id, nil
		}
	}
	return 0, fmt.Errorf("bridge %q not found on node of VM %d", name, vmr.vmId)
}

func (c *Client) UpdateVmIfaceBridge(vmr *VmRef, ifaceId, bridgeId int) error {
	url := fmt.Sprintf("/vm/v3/host/%d/iface/%d", vmr.vmId, ifaceId)
	params := map[string]int{"bridge_id": bridgeId}
	var data map[string]interface{}
	_, err := c.session.PostJSON(url, nil, nil, &params, &data)
	if err != nil {
		return err
	}
	if data == nil {
		return fmt.Errorf("can't update iface %d of VM %d", ifaceId, vmr.vmId)
	}
	return c.WaitForCompletion(data) // ответ содержит task
}
// CreateVm - Tell VMmanager 6 API to make the VM
func (config ConfigNewQemu) CreateVm(client *Client) (vmid int, err error) {
	vmid, err = client.CreateQemuVm(config)
	if err != nil {
                return 0, fmt.Errorf("error creating VM: %v (params: %v)", err, config)
        }

	return
}
func (c *Client) GetVmDisks(vmr *VmRef) (disks []DiskInfo, err error) {
	var data map[string]interface{}
	url := fmt.Sprintf("/vm/v3/disk?where=host.id+EQ+%d", vmr.vmId)
	err = c.GetJsonRetryable(url, &data, 3)
	if err != nil {
		return nil, err
	}
	if data["list"] == nil {
		return []DiskInfo{}, nil
	}
	j, _ := json.Marshal(data["list"])
	if err = json.Unmarshal(j, &disks); err != nil {
		return nil, err
	}
	for i := range disks {
		disks[i].BootOrder = disks[i].Host.BootOrder
		disks[i].IsMain = disks[i].Host.IsMain
		disks[i].HostId = disks[i].Host.Id
		if disks[i].Host.Bus != "" {
			disks[i].Bus = disks[i].Host.Bus
		}
	}
	return disks, nil
}
func NewConfigQemuFromApi(vmr *VmRef, client *Client) (config *ConfigQemu, err error) {
    var vmConfig map[string]interface{}
	vmConfig, err = client.GetVmInfo(vmr)
	j, err := json.Marshal(vmConfig)
	err = json.Unmarshal(j, &config)
	return
}

func NewConfigQemuIpsFromApi(vmr *VmRef, client *Client) ([]*IpConfig, error) {
	raw, err := client.GetVmIpsInfo(vmr)
	if err != nil { return nil, err }
	j, err := json.Marshal(raw)
	if err != nil { return nil, err }
	var config []*IpConfig
	if err := json.Unmarshal(j, &config); err != nil { return nil, err }
	return config, nil
}

func (config ResourcesQemu) UpdateResources(vmr *VmRef, client *Client) (err error) {
	err = client.UpdateQemuResources(vmr, config)
	if err != nil {
                return fmt.Errorf("error updating resources of VM id %v: %v (params: %v)", vmr.vmId, err, config)
	}
	return
}

func (config ConfigDisk) UpdateDisk(client *Client) (err error) {
	err = client.UpdateQemuDisk(config)
	if err != nil {
                return fmt.Errorf("error updating disk of VM: %v (params: %v)", err, config)
	}
	return
}

func (config ReinstallOS) ReinstallOS(vmr *VmRef, client *Client) (err error) {
	err = client.ReinstallQemu(vmr, config)
	if err != nil {
                return fmt.Errorf("error reinstalling of VM id %v: %v (params: %v)", vmr.vmId, err, config)
	}
	return
}

func (c *Client) RenameVm(vmr *VmRef, name string) error {
	url := fmt.Sprintf("/vm/v3/host/%d/rename", vmr.vmId)
	params := map[string]interface{}{"name": name}
	var data map[string]interface{}
	_, err := c.session.PostJSON(url, nil, nil, &params, &data)
	if err != nil {
		return fmt.Errorf("error renaming VM %d to %q: %v", vmr.vmId, name, err)
	}
	if data == nil {
		return nil
	}
	return c.WaitForCompletion(data)
}
func (c *Client) GetVmFirewallRules(vmr *VmRef) ([]FirewallRule, error) {
	info, err := c.GetVmInfo(vmr)
	if err != nil {
		return nil, err
	}
	raw, ok := info["firewall_rules"]
	if !ok || raw == nil {
		return nil, nil
	}
	j, err := json.Marshal(raw)
	if err != nil {
		return nil, err
	}
	var rules []FirewallRule
	if err := json.Unmarshal(j, &rules); err != nil {
		return nil, fmt.Errorf("can't parse firewall_rules of VM %d: %v", vmr.vmId, err)
	}
	return rules, nil
}
func (c *Client) SetVmFirewallRules(vmr *VmRef, rules []FirewallRule) error {
	if rules == nil {
		rules = []FirewallRule{}
	}
	err := c.postFirewallRules(vmr, rules)
	if err != nil && !isNoChangeError(err) {
		return fmt.Errorf("error setting firewall rules on VM %d: %v (params: %v)", vmr.vmId, err, rules)
	}

	cur, gerr := c.GetVmFirewallRules(vmr)
	if gerr != nil {
		return gerr
	}
	if sameFirewallRuleSet(cur, rules) {
		return nil
	}

	if err := c.postFirewallRules(vmr, []FirewallRule{}); err != nil && !isNoChangeError(err) {
		return fmt.Errorf("error clearing firewall rules on VM %d: %v", vmr.vmId, err)
	}
	if err := c.postFirewallRules(vmr, rules); err != nil && !isNoChangeError(err) {
		return fmt.Errorf("VM %d left WITHOUT firewall rules, re-apply failed: %v (params: %v)", vmr.vmId, err, rules)
	}

	cur, gerr = c.GetVmFirewallRules(vmr)
	if gerr != nil {
		return gerr
	}
	if !sameFirewallRuleSet(cur, rules) {
		return fmt.Errorf("VM %d: firewall rules still differ after re-apply; want %+v, have %+v", vmr.vmId, rules, cur)
	}
	return nil
}
func isNoChangeError(err error) bool {
	if err == nil {
		return false
	}
	s := err.Error()
	return strings.Contains(s, "\"code\":5319") ||
		strings.Contains(s, "VM-5319") ||
		strings.Contains(s, "Nothing to change")
}
func firewallRuleKey(r FirewallRule) string {
	p := append([]string(nil), r.Protocols...)
	sort.Strings(p)
	return fmt.Sprintf("%s|%s|%s|%d-%d",
		r.Action, r.Direction, strings.Join(p, ","), r.PortStart, r.PortEnd)
}
func sameFirewallRuleSet(a, b []FirewallRule) bool {
	if len(a) != len(b) {
		return false
	}
	m := map[string]int{}
	for _, r := range a {
		m[firewallRuleKey(r)]++
	}
	for _, r := range b {
		k := firewallRuleKey(r)
		if m[k] == 0 {
			return false
		}
		m[k]--
	}
	return true
}
func (c *Client) postFirewallRules(vmr *VmRef, rules []FirewallRule) error {
	url := fmt.Sprintf("/vm/v3/host/%d/resource", vmr.vmId)
	if rules == nil {
		rules = []FirewallRule{} // [] снимает все правила, null — нет
	}
	params := map[string]interface{}{"firewall_rules": rules}
	var data map[string]interface{}
	_, err := c.session.PostJSON(url, nil, nil, &params, &data)
	if err != nil {
		return err
	}
	if data == nil {
		return nil
	}
	return c.WaitForCompletion(data)
}
func (c *Client) SetVmHotPlug(vmr *VmRef, hotPlug bool) error {
	url := fmt.Sprintf("/vm/v3/host/%d/resource", vmr.vmId)
	params := map[string]interface{}{"hot_plug": hotPlug}
	var data map[string]interface{}
	_, err := c.session.PostJSON(url, nil, nil, &params, &data)
	if err != nil {
		if isNoChangeError(err) {
			return nil
		}
		return fmt.Errorf("error setting hot_plug on VM %d: %v", vmr.vmId, err)
	}
	if data == nil {
		return nil
	}
	return c.WaitForCompletion(data)
}
func (c *Client) SetVmLiveResize(vmr *VmRef, live bool) error {
	disks, err := c.GetVmDisks(vmr)
	if err != nil {
		return err
	}
	mainId := 0
	for _, d := range disks {
		if d.IsMain {
			mainId = d.Id
			break
		}
	}
	if mainId == 0 {
		return fmt.Errorf("can't find main disk of VM %d to set live_resize", vmr.vmId)
	}

	// POST на основной диск
	params := map[string]interface{}{"live_resize": live}
	var data map[string]interface{}
	_, err = c.session.PostJSON(fmt.Sprintf("/vm/v3/disk/%d", mainId), nil, nil, &params, &data)
	if err != nil && !isNoChangeError(err) {
		return fmt.Errorf("error setting live_resize on disk %d of VM %d: %v", mainId, vmr.vmId, err)
	}
	if data != nil {
		if err := c.WaitForCompletion(data); err != nil {
			return err
		}
	}

	// Проверка факта через GET /host/{id} (платформа хранит live_resize на уровне ВМ)
	var vmInfo map[string]interface{}
	if err := c.GetJsonRetryable(fmt.Sprintf("/vm/v3/host/%d", vmr.vmId), &vmInfo, 3); err != nil {
		return err
	}
	gotLiveResize, _ := vmInfo["live_resize"].(bool)
	if gotLiveResize != live {
		return fmt.Errorf("VM %d: live_resize not applied: want %v, have %v", vmr.vmId, live, gotLiveResize)
	}
	return nil
}
func (config VmProtection) UpdateProtection(vmr *VmRef, client *Client) (err error) {
    err = client.UpdateVmProtection(vmr, config)
    if err != nil {
        return fmt.Errorf("error updating protection of VM id %v: %v (params: %v)", vmr.vmId, err, config)
    }
    return
}
func (c *Client) UpdateVmProtection(vmr *VmRef, config VmProtection) (err error) {
    url := fmt.Sprintf("/vm/v3/host/%d", vmr.vmId)
    var data map[string]interface{}

    _, err = c.session.PostJSON(url, nil, nil, &config, &data)
    if err != nil {
        return
    }
    if data == nil {
        return fmt.Errorf("Can't update VM %v protection", vmr.vmId)
    }
    err = c.WaitForCompletion(data)
    return
}
func (c *Client) SetVmProtection(vmr *VmRef, isProtected, extendedProtection bool) error {
	url := fmt.Sprintf("/vm/v3/host/%d/protect_setup", vmr.vmId)
	params := map[string]interface{}{
		"is_protected":        isProtected,
		"extended_protection": extendedProtection,
	}
	var data map[string]interface{}
	_, err := c.session.PostJSON(url, nil, nil, &params, &data)
	if err != nil {
		return fmt.Errorf("error setting protection on VM %d: %v", vmr.vmId, err)
	}
	if data == nil {
		return nil
	}
	return c.WaitForCompletion(data)
}
func (c *Client) VmHealth(vmr *VmRef) (state string, hasFailedTasks bool, err error) {
	info, err := c.GetVmInfo(vmr)
	if err != nil {
		return "", false, err
	}
	state, _ = info["state"].(string)
	hasFailedTasks, _ = info["has_failed_tasks"].(bool)
	return state, hasFailedTasks, nil
}