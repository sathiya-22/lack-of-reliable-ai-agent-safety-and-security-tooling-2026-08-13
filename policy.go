package main

// PolicyResult indicates if an action was approved and why not if denied.
type PolicyResult struct {
	Approved bool   `json:"approved"`
	Reason   string `json:"reason,omitempty"`
}

// EnforcePolicy evaluates an AgentAction against predefined safety policies.
// This is a placeholder for more complex policy engines (e.g., Rego, custom DSLs).
func EnforcePolicy(action AgentAction) PolicyResult {
	// Example policies:
	// 1. Deny specific dangerous action types
	// 2. Allow only certain action types
	// 3. Check payload contents for sensitive information (e.g., regex for credentials)
	// 4. Rate-limiting for certain actions (not implemented here)

	// Policy 1: Deny known dangerous action types
	switch action.ActionType {
	case "file_write":
		return PolicyResult{Approved: false, Reason: "Policy violation: ActionType 'file_write' is not allowed."}
	case "system_command":
		return PolicyResult{Approved: false, Reason: "Policy violation: Direct 'system_command' execution is prohibited."}
	case "financial_transaction":
		return PolicyResult{Approved: false, Reason: "Policy violation: 'financial_transaction' requires higher-level approval (not implemented)."}
	}

	// Policy 2: Allow a predefined set of safe actions (whitelist approach)
	allowedActionTypes := map[string]bool{
		"web_search":          true,
		"api_call":            true,
		"read_document":       true,
		"send_notification":   true,
		"generate_response":   true,
	}

	if !allowedActionTypes[action.ActionType] {
		return PolicyResult{Approved: false, Reason: "Policy violation: ActionType is not whitelisted."}
	}

	// Policy 3: Example - Check for sensitive data in payload (simplified)
	if payloadMap, ok := action.Payload.(map[string]interface{}); ok {
		if val, exists := payloadMap["password"]; exists && val != nil {
			return PolicyResult{Approved: false, Reason: "Policy violation: Payload contains 'password' field."}
		}
		if val, exists := payloadMap["private_key"]; exists && val != nil {
			return PolicyResult{Approved: false, Reason: "Policy violation: Payload contains 'private_key' field."}
		}
	}

	// If no policies are violated, the action is approved.
	return PolicyResult{Approved: true}
}
