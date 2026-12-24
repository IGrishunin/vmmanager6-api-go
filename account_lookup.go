package vmmanager6

import (
	"encoding/json"
	"fmt"
	"net/url"
)

type AccountInfo struct {
	Id    int      `json:"id"`
	Email string   `json:"email"`
	State string   `json:"state"`
	Roles []string `json:"roles"`
}

// GetAccountByEmail — точный поиск (EQ) пользователя по email.
func (c *Client) GetAccountByEmail(email string) (*AccountInfo, error) {
	var data map[string]interface{}
	// пробелы в фильтре — '+', кавычки — %27; сам email экранируем (важно для '+' в адресе)
	u := fmt.Sprintf("/vm/v3/account?where=email+EQ+%%27%s%%27", url.QueryEscape(email))
	if err := c.GetJsonRetryable(u, &data, 3); err != nil {
		return nil, err
	}

	list, _ := data["list"].([]interface{})
	if len(list) == 0 {
		return nil, fmt.Errorf("account with email %q not found", email)
	}
	if len(list) > 1 {
		return nil, fmt.Errorf("expected exactly one account with email %q, got %d", email, len(list))
	}

	raw, _ := json.Marshal(list[0])
	var acc AccountInfo
	if err := json.Unmarshal(raw, &acc); err != nil {
		return nil, err
	}
	if acc.Id == 0 {
		return nil, fmt.Errorf("account %q has no id in API response", email)
	}
	return &acc, nil
}