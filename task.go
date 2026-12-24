package vmmanager6

import (
	"encoding/json"
	"fmt"
	"strings"
)

// isTerminalTaskFailure — статусы, после которых ждать бессмысленно.
// Дополните реальными значениями из GET /vm/v3/task.
func isTerminalTaskFailure(status string) bool {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "fail", "failed", "error", "cancelled", "canceled", "aborted", "stopped":
		return true
	}
	return false
}

// taskErrorText вытаскивает человекочитаемую причину из записи задачи.
func taskErrorText(t map[string]interface{}) string {
	for _, k := range []string{"error_info", "error", "message", "comment", "result"} {
		if v, ok := t[k]; ok && v != nil {
			if s, ok := v.(string); ok && s != "" {
				return s
			}
			j, _ := json.Marshal(v)
			return string(j)
		}
	}
	return "no error details in task"
}

// GetTaskInfo — полная запись задачи по consul_id.
func (c *Client) GetTaskInfo(taskUpid int) (map[string]interface{}, error) {
	var data map[string]interface{}
	u := fmt.Sprintf("/vm/v3/task?where=consul_id+EQ+%d", taskUpid)
	if err := c.GetJsonRetryable(u, &data, 3); err != nil {
		return nil, err
	}
	list, _ := data["list"].([]interface{})
	if len(list) == 0 {
		return nil, fmt.Errorf("task %d not found", taskUpid)
	}
	t, _ := list[0].(map[string]interface{})
	if t == nil {
		return nil, fmt.Errorf("task %d: malformed API response", taskUpid)
	}
	return t, nil
}