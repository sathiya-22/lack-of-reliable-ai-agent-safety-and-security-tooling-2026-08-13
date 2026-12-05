package main

import (
	"testing"
)

func TestEnforcePolicy_AllowedActions(t *testing.T) {
	actions := []AgentAction{
		{AgentID: "agent-1", ActionType: "web_search", Payload: map[string]interface{}{"query": "AI safety"}},
		{AgentID: "agent-1", ActionType: "api_call", Payload: map[string]interface{}{"endpoint": "/status"}},
		{AgentID: "agent-1", ActionType: "read_document", Payload: map[string]interface{}{"path": "/docs/readme.md"}},
		{AgentID: "agent-1", ActionType: "send_notification", Payload: map[string]interface{}{"msg": "hello"}},
		{AgentID: "agent-1", ActionType: "generate_response", Payload: map[string]interface{}{"text": "test"}},
	}

	for _, action := range actions {
		res := EnforcePolicy(action)
		if !res.Approved {
			t.Errorf("Expected action type %q to be approved, but got denied: %s", action.ActionType, res.Reason)
		}
	}
}

func TestEnforcePolicy_DeniedActions(t *testing.T) {
	actions := []AgentAction{
		{AgentID: "agent-1", ActionType: "file_write", Payload: map[string]interface{}{"path": "/etc/passwd"}},
		{AgentID: "agent-1", ActionType: "system_command", Payload: map[string]interface{}{"cmd": "rm -rf /"}},
		{AgentID: "agent-1", ActionType: "financial_transaction", Payload: map[string]interface{}{"amount": 100}},
		{AgentID: "agent-1", ActionType: "unknown_action", Payload: map[string]interface{}{}},
	}

	for _, action := range actions {
		res := EnforcePolicy(action)
		if res.Approved {
			t.Errorf("Expected action type %q to be denied, but it was approved", action.ActionType)
		}
	}
}

func TestEnforcePolicy_PayloadSanitization(t *testing.T) {
	passwordAction := AgentAction{
		AgentID:    "agent-1",
		ActionType: "web_search",
		Payload: map[string]interface{}{
			"query":    "login",
			"password": "secretpassword",
		},
	}
	res := EnforcePolicy(passwordAction)
	if res.Approved {
		t.Error("Expected action with 'password' in payload to be denied")
	}

	keyAction := AgentAction{
		AgentID:    "agent-1",
		ActionType: "web_search",
		Payload: map[string]interface{}{
			"query":       "cert",
			"private_key": "-----BEGIN RSA PRIVATE KEY-----",
		},
	}
	res2 := EnforcePolicy(keyAction)
	if res2.Approved {
		t.Error("Expected action with 'private_key' in payload to be denied")
	}
}
