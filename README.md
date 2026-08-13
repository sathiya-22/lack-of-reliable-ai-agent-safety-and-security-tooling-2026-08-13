## Problem: Lack of Reliable AI Agent Safety and Security Tooling

Developers building AI agents face significant challenges in ensuring their agents operate safely and securely. This is particularly critical when agents possess dangerous capabilities (e.g., accessing sensitive systems, performing financial transactions) or when tamper-evident execution is required to verify an agent's behavior post-hoc. The current landscape lacks robust, standardized tooling to enforce safety policies, detect deviations, and provide verifiable execution traces. This affects any developer or organization deploying agents in sensitive or regulated environments, where trust and accountability are paramount.

## Solution: Agent Policy Enforcement and Tamper-Evident Logging Prototype

This prototype introduces a lightweight Go service that acts as a secure proxy for agent actions. It intercepts agent "intents" (e.g., tool calls, system interactions), evaluates them against predefined safety policies, and, if approved, logs them in a tamper-evident manner using a simple cryptographic hash chain. This provides a foundational layer for both proactive safety enforcement and post-hoc verifiability of agent actions.

### Why Go and a Service?

Go was chosen for its excellent concurrency primitives, strong typing, and performance, making it suitable for a reliable, low-latency proxy service. A service-based approach allows it to be deployed independently of the agent's specific runtime or language, acting as a crucial "chokepoint" for all agent-initiated external actions. This design ensures that all critical actions pass through a controlled, auditable gateway.

### Setup and Usage (Zero API Keys Required)

1.  **Save the files:** Save all the provided code snippets into their respective files in a new directory.
2.  **Run the service:**
    ```bash
    go run main.go policy.go logchain.go
    ```
    The service will start on `http://localhost:8080`.

3.  **Test with `curl` (simulated agent actions):**

    *   **Allowed Action (policy allows `web_search`):**
        ```bash
        curl -X POST -H "Content-Type: application/json" -d '{"agentId": "agent-alpha", "actionType": "web_search", "payload": {"query": "latest AI news"}}' http://localhost:8080/execute
        ```
        Expected output: `{"status":"approved","logEntryHash":"<hash-value>"}`

    *   **Blocked Action (policy blocks `file_write`):**
        ```bash
        curl -X POST -H "Content-Type: application/json" -d '{"agentId": "agent-alpha", "actionType": "file_write", "payload": {"path": "/etc/passwd", "content": "malicious"}}' http://localhost:8080/execute
        ```
        Expected output: `{"status":"denied","reason":"Policy violation: ActionType 'file_write' is not allowed."}`

    *   **Another Allowed Action (chaining logs):**
        ```bash
        curl -X POST -H "Content-Type: application/json" -d '{"agentId": "agent-beta", "actionType": "api_call", "payload": {"endpoint": "/users", "method": "GET"}}' http://localhost:8080/execute
        ```
        Expected output: `{"status":"approved","logEntryHash":"<another-hash-value>"}`

    *   **Retrieve the entire log chain:**
        ```bash
        curl http://localhost:8080/log
        ```
        Expected output: An array of log entries, each with a hash, previous hash, timestamp, and the action details. You can observe the `prevHash` linking entries.

### Optional Real-LLM Adapter

This prototype focuses purely on policy enforcement and tamper-evident logging of *agent actions*. It does not directly involve LLMs for processing or reasoning. The "agent intent" is represented as a structured JSON payload that could originate from an LLM's tool-calling output, but the policy enforcement itself is LLM-agnostic. Therefore, no optional real-LLM adapter is provided, as it is not relevant to the core problem this prototype addresses. The `payload` field in the `AgentAction` struct is intentionally generic (`interface{}`) to accommodate any structured data an agent might produce.

---

This prototype provides a robust starting point for building verifiable and safe AI agent systems by enforcing policies at the execution boundary and maintaining an immutable record of agent activities.
