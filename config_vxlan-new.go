package vmmanager6

import (
	"encoding/json"
	"fmt"
	"sort"
)

// VxLANipnet — подсеть VXLAN. При записи отправляются только name/gateway.
type VxLANipnet struct {
	Id      int    `json:"id,omitempty"`
	Name    string `json:"name"`
	Gateway string `json:"gateway"`
}

type VxLANCluster struct {
	Id   int    `json:"id"`
	Name string `json:"name"`
}

type VxLANView struct {
	Id      int `json:"id"`
	Name    string `json:"name"`
	Comment string `json:"comment"`
	Account struct {
		Id int `json:"id"`
	} `json:"account"`
	Clusters  []VxLANCluster `json:"clusters"`
	Ipnets    []VxLANipnet   `json:"ipnets"`
	Ippool    int            `json:"ippool"`
	State     string         `json:"state"`
	HostCount int            `json:"host_count"`
}

type VxLANCreatePayload struct {
	Name     string       `json:"name"`
	Comment  string       `json:"comment"`
	Account  int          `json:"account"`
	Clusters []int        `json:"clusters"`
	Ipnets   []VxLANipnet `json:"ipnets"` // ← массив, платформой поддерживается
}

func (c *Client) VxLANGet(id int) (*VxLANView, error) {
	var data map[string]interface{}
	if err := c.GetJsonRetryable(fmt.Sprintf("/vm/v3/vxlan/%d", id), &data, 3); err != nil {
		return nil, err
	}
	j, err := json.Marshal(data)
	if err != nil {
		return nil, err
	}
	var v VxLANView
	if err := json.Unmarshal(j, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// VxLANFindByName возвращает 0, если не найден.
func (c *Client) VxLANFindByName(account int, name string) (int, error) {
	var data map[string]interface{}
	if err := c.GetJsonRetryable("/vm/v3/vxlan", &data, 3); err != nil {
		return 0, err
	}
	list, _ := data["list"].([]interface{})
	for _, it := range list {
		m, ok := it.(map[string]interface{})
		if !ok {
			continue
		}
		if n, _ := m["name"].(string); n != name {
			continue
		}
		if account > 0 {
			acc, _ := m["account"].(map[string]interface{})
			aid, _ := acc["id"].(float64)
			if int(aid) != account {
				continue
			}
		}
		idf, _ := m["id"].(float64)
		return int(idf), nil
	}
	return 0, nil
}

func (c *Client) VxLANCreate(p VxLANCreatePayload) (int, error) {
	var data map[string]interface{}
	_, err := c.session.PostJSON("/vm/v3/vxlan", nil, nil, &p, &data)
	if err != nil {
		return 0, fmt.Errorf("error creating vxlan: %v (params: %v)", err, p)
	}
	if data != nil {
		if err := c.WaitForCompletion(data); err != nil {
			return 0, err
		}
	}
	if idf, ok := data["id"].(float64); ok && idf > 0 {
		return int(idf), nil
	}
	return c.VxLANFindByName(p.Account, p.Name)
}

func (c *Client) VxLANUpdateMeta(id int, params map[string]interface{}) error {
	if len(params) == 0 {
		return nil
	}
	var data map[string]interface{}
	_, err := c.session.PostJSON(fmt.Sprintf("/vm/v3/vxlan/%d", id), nil, nil, &params, &data)
	if err != nil {
		if isNoChangeError(err) {
			return nil
		}
		return fmt.Errorf("error updating vxlan %d: %v (params: %v)", id, err, params)
	}
	if data == nil {
		return nil
	}
	return c.WaitForCompletion(data)
}

func (c *Client) VxLANAddIpnet(vxlanId int, name, gateway string) error {
	params := map[string]interface{}{"name": name, "gateway": gateway}
	var data map[string]interface{}
	_, err := c.session.PostJSON(fmt.Sprintf("/vm/v3/vxlan/%d/ipnet", vxlanId), nil, nil, &params, &data)
	if err != nil {
		return fmt.Errorf("error adding ipnet %s to vxlan %d: %v", name, vxlanId, err)
	}
	if data == nil {
		return nil
	}
	return c.WaitForCompletion(data)
}

func (c *Client) VxLANEditIpnet(vxlanId, ipnetId int, name, gateway string) error {
	params := map[string]interface{}{"name": name, "gateway": gateway}
	var data map[string]interface{}
	_, err := c.session.PostJSON(fmt.Sprintf("/vm/v3/vxlan/%d/ipnet/%d", vxlanId, ipnetId), nil, nil, &params, &data)
	if err != nil {
		return fmt.Errorf("error editing ipnet %d of vxlan %d: %v", ipnetId, vxlanId, err)
	}
	if data == nil {
		return nil
	}
	return c.WaitForCompletion(data)
}

func (c *Client) VxLANDeleteIpnet(vxlanId, ipnetId int) error {
	var data map[string]interface{}
	_, err := c.session.DeleteJSON(fmt.Sprintf("/vm/v3/vxlan/%d/ipnet/%d", vxlanId, ipnetId), nil, nil, nil, &data)
	if err != nil {
		return fmt.Errorf("error deleting ipnet %d of vxlan %d: %v", ipnetId, vxlanId, err)
	}
	if data == nil {
		return nil
	}
	return c.WaitForCompletion(data)
}

func (c *Client) VxLANDestroy(id int) error {
	var data map[string]interface{}
	_, err := c.session.DeleteJSON(fmt.Sprintf("/vm/v3/vxlan/%d", id), nil, nil, nil, &data)
	if err != nil {
		return err
	}
	if data == nil {
		return nil
	}
	return c.WaitForCompletion(data)
}

// VxLANSyncIpnets приводит набор подсетей к желаемому.
// Сопоставление по name (CIDR) — естественный ключ подсети, не зависит от порядка блоков.
func (c *Client) VxLANSyncIpnets(id int, desired []VxLANipnet) error {
	cur, err := c.VxLANGet(id)
	if err != nil {
		return err
	}
	want := map[string]string{}
	for _, d := range desired {
		want[d.Name] = d.Gateway
	}
	have := map[string]VxLANipnet{}
	var haveNames []string
	for _, h := range cur.Ipnets {
		have[h.Name] = h
		haveNames = append(haveNames, h.Name)
	}
	sort.Strings(haveNames)

	// 1. снять удалённые (до добавления — чтобы не было пересечения диапазонов)
	for _, name := range haveNames {
		if _, ok := want[name]; !ok {
			if err := c.VxLANDeleteIpnet(id, have[name].Id); err != nil {
				return err
			}
		}
	}
	// 2. изменить gateway у существующих
	for _, name := range haveNames {
		if gw, ok := want[name]; ok && have[name].Gateway != gw {
			if err := c.VxLANEditIpnet(id, have[name].Id, name, gw); err != nil {
				return err
			}
		}
	}
	// 3. добавить новые (в порядке конфига)
	for _, d := range desired {
		if _, ok := have[d.Name]; !ok {
			if err := c.VxLANAddIpnet(id, d.Name, d.Gateway); err != nil {
				return err
			}
		}
	}
	return nil
}