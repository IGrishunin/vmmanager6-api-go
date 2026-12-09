package vmmanager6

import (
	"fmt"
	"encoding/json"
//	"log"
)
type DiskInfo struct {
    Id        int    `json:"id"`
    SizeMib   int    `json:"size_mib"`
    Storage   struct {
        Id   int    `json:"id"`
        Name string `json:"name"`
    } `json:"storage"`
    BootOrder int   `json:"boot_order"`
    Tags      []int `json:"tags"`
    HostId    int   `json:"host_id"` // если API возвращает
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
    SizeMib   int   `json:"size_mib"`
    Storage   int   `json:"storage,omitempty"`
    BootOrder int   `json:"boot_order,omitempty"`
    Tags      []int `json:"tags,omitempty"`
}
// ConfigQemu - VMmanager6 API QEMU options
type ConfigQemu struct {
	Name            string      `json:"name"`
	Description     string      `json:"comment"`
	QemuCores       int         `json:"cpu_number"`
	Memory          int         `json:"ram_mib"`
	QemuDisks       ConfigDisk  `json:"disk"`
	Cluster		ClusterConfig	`json:"cluster"`
	Node		NodeConfig		`json:"node"`
	Account		AccountConfig	`json:"account"`
	Domain		string	    `json:"domain"`
	Os		OsConfig    `json:"os"`
	Anti_spoofing		bool	`json:"anti_spoofing"`
	IPv4		[]Ipv4Config	`json:"ip4"`
}
type UpdateConfigQemu struct {
	Name            string      `json:"name"`
	Description     string      `json:"comment"`
}
type ConfigNewQemu struct {
	Name            string      	`json:"name"`
	Description     string      	`json:"comment"`
	QemuCores       int         	`json:"cpu_number"`
	Memory          int         	`json:"ram_mib"`
	Disks           []DiskConfig    `json:"disks"`
	Cluster			int	    		`json:"cluster"`
	Account			int	    		`json:"account"`
	Node			int				`json:"node"`
	Domain			string	    	`json:"domain"`
	Os				int         	`json:"os"`
	Anti_spoofing	bool	        `json:"anti_spoofing"`
	IPv4			int	    		`json:"ipv4_number"`
	IPv4Pools		[]int	    	`json:"ipv4_pool"`
	Password		string	    	`json:"password"`
	CpuMode			string		    `json:"cpu_mode"`
	Recipes 		[]RecipeConfig 	`json:"recipe_list"`
	CustomInterfaces []interface{}  `json:"custom_interfaces"`
	Vxlans			[]interface{}   `json:"vxlan"`
	Preset		int	`json:"preset"`
}
type ReinstallOS struct {
	Id		int         `json:"os"`
	Password	string      `json:"password"`
	EmailMode	string      `json:"send_email_mode"`
}
type ResourcesQemu struct {
    Cores		int	`json:"cpu_number"`
    Memory		int	`json:"ram_mib"`
    CpuMode		string  `json:"cpu_mode"`
}
type HostInterfaceInfo struct {
    Id            int      `json:"id"`
    Name          string   `json:"name"`
    Bridge        string   `json:"bridge"`
    BridgeId      int      `json:"bridge_id"`
    Dhcp          bool     `json:"dhcp"`
    Ip            []string `json:"ip"`
    IsMainNetwork bool     `json:"is_main_network"`
    Mac           string   `json:"mac"`
    Model         string   `json:"model"`
    NetworkType   string   `json:"network_type"`
    Vxlan         int      `json:"vxlan"`
    Queues        int      `json:"queues"`
}
// GetHostInterfaces получает список интерфейсов ВМ
func (c *Client) GetHostInterfaces(vmr *VmRef) (ifaces []HostInterfaceInfo, err error) {
    var data map[string]interface{}
    url := fmt.Sprintf("/vm/v3/host/%d/iface", vmr.vmId)
    err = c.GetJsonRetryable(url, &data, 3)
    if err != nil {
        return nil, err
    }
    if data["list"] == nil {
        return []HostInterfaceInfo{}, nil
    }
    j, _ := json.Marshal(data["list"])
    err = json.Unmarshal(j, &ifaces)
    return ifaces, err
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
    err = json.Unmarshal(j, &disks)
    return disks, err
}
func NewConfigQemuFromApi(vmr *VmRef, client *Client) (config *ConfigQemu, err error) {
    var vmConfig map[string]interface{}
	vmConfig, err = client.GetVmInfo(vmr)
	j, err := json.Marshal(vmConfig)
	err = json.Unmarshal(j, &config)
	return
}
// AddHostIp добавляет IP-адрес к ВМ
func (c *Client) AddHostIp(vmr *VmRef, ipName string, ipPool int, hostInterface int) (err error) {
    url := fmt.Sprintf("/vm/v3/host/%d/ip", vmr.vmId)
    var data map[string]interface{}

    ipAddr := map[string]interface{}{
        "name": ipName,
    }
    if ipPool > 0 {
        ipAddr["ip_pool"] = ipPool // число, как в схеме
    }

    payload := map[string]interface{}{
        "ip_addr": ipAddr,
    }
    if hostInterface > 0 {
        payload["host_interface"] = hostInterface
    }

    _, err = c.session.PostJSON(url, nil, nil, &payload, &data)
    if err != nil {
        return err
    }
    if data == nil {
        return fmt.Errorf("Can't add IP %s to VM %d", ipName, vmr.vmId)
    }
    return c.WaitForCompletion(data)
}

// DeleteHostIp удаляет IP-адрес по его ID
func (c *Client) DeleteHostIp(ipId int) (err error) {
    url := fmt.Sprintf("/vm/v3/ip/%d", ipId)
    var data map[string]interface{}
    _, err = c.session.DeleteJSON(url, nil, nil, nil, &data)
    if err != nil {
        return err
    }
    if data == nil {
        return fmt.Errorf("Can't delete IP %v", ipId)
    }
    return c.WaitForCompletion(data)
}
func NewConfigQemuIpsFromApi(vmr *VmRef, client *Client) (config []*IpConfig, err error) {
    var ipConfig []interface{}
    ipConfig, err = client.GetVmIpsInfo(vmr)
    j, err := json.Marshal(ipConfig)
    err = json.Unmarshal(j, &config)
    return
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

func (config UpdateConfigQemu) UpdateConfig(vmr *VmRef, client *Client) (err error) {
	err = client.UpdateQemuConfig(vmr, config)
	if err != nil {
                return fmt.Errorf("error updating config of VM id %v: %v (params: %v)", vmr.vmId, err, config)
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
