package opa

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/agentguard/runtime-enforcement/backend/internal/models"
	"github.com/agentguard/runtime-enforcement/backend/internal/observability"
	"go.opentelemetry.io/otel/attribute"
)

type Client struct {
	baseURL    string
	httpClient *http.Client
}

func NewClient(baseURL string) *Client {
	return &Client{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 5 * time.Second,
		},
	}
}

type evaluateRequest struct {
	Input models.OPAInput `json:"input"`
}

type evaluateResponse struct {
	Result models.OPAResult `json:"result"`
}

func (c *Client) Evaluate(ctx context.Context, input models.OPAInput) (models.OPAResult, error) {
	body, err := json.Marshal(evaluateRequest{Input: input})
	if err != nil {
		return models.OPAResult{}, err
	}
	result, err := c.postAuthorization(ctx, "authorization", body)
	if err != nil {
		return result, err
	}
	recordPolicy("authorization", result)
	return result, nil
}

func (c *Client) EvaluateAgent(ctx context.Context, input models.AgentPolicyInput) (models.OPAResult, error) {
	body, err := json.Marshal(map[string]any{"input": input})
	if err != nil {
		return models.OPAResult{}, err
	}
	result, err := c.postAuthorization(ctx, "agent", body)
	if err != nil {
		return result, err
	}
	recordPolicy("agent", result)
	return result, nil
}

func (c *Client) EvaluateGateway(ctx context.Context, input models.GatewayPolicyInput) (models.GatewayPolicyResult, error) {
	body, err := json.Marshal(map[string]any{"input": input})
	if err != nil {
		return models.GatewayPolicyResult{}, err
	}

	ctx, span := observability.StartSpan(ctx, "opa.evaluate",
		attribute.String("opa.package", "gateway"),
	)
	defer span.End()

	raw, err := c.post(ctx, "/v1/data/gateway", body)
	if err != nil {
		return models.GatewayPolicyResult{}, err
	}

	var parsed struct {
		Result models.GatewayPolicyResult `json:"result"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return models.GatewayPolicyResult{}, err
	}

	result := parsed.Result
	if result.DenyReason == "" {
		result.DenyReason = firstString(raw, "deny_reason")
	}
	if result.Policy == "" {
		result.Policy = firstString(raw, "policy")
	}
	if !result.Allow {
		result.Allow = firstBool(raw, "allow")
	}

	decision := "deny"
	if result.Allow {
		decision = "allow"
	}
	observability.RecordPolicyDecision("gateway", result.Policy, decision)

	return result, nil
}

func (c *Client) EvaluateRefund(ctx context.Context, input models.RefundPolicyInput) (models.RefundPolicyResult, error) {
	body, err := json.Marshal(map[string]any{"input": input})
	if err != nil {
		return models.RefundPolicyResult{}, err
	}

	ctx, span := observability.StartSpan(ctx, "opa.evaluate",
		attribute.String("opa.package", "refund"),
	)
	defer span.End()

	raw, err := c.post(ctx, "/v1/data/refund", body)
	if err != nil {
		return models.RefundPolicyResult{}, err
	}

	var parsed refundEvaluateResponse
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return models.RefundPolicyResult{}, err
	}

	result := models.RefundPolicyResult{
		Allow:         parsed.Result.Allow,
		NeedsApproval: parsed.Result.NeedsApproval,
		DenyReason:    parsed.Result.DenyReason,
	}
	if result.DenyReason == "" {
		result.DenyReason = firstString(raw, "deny_reason")
	}

	policy := "refund"
	decision := "deny"
	if result.Allow {
		decision = "allow"
		if result.NeedsApproval {
			decision = "needs_approval"
		}
	} else {
		observability.RecordDenied("policy", result.DenyReason, "/refund")
	}
	observability.RecordPolicyDecision("refund", policy, decision)

	return result, nil
}

func (c *Client) postAuthorization(ctx context.Context, engine string, body []byte) (models.OPAResult, error) {
	ctx, span := observability.StartSpan(ctx, "opa.evaluate",
		attribute.String("opa.package", "authorization"),
		attribute.String("opa.engine", engine),
	)
	defer span.End()

	raw, err := c.post(ctx, "/v1/data/authorization", body)
	if err != nil {
		return models.OPAResult{}, err
	}

	var parsed evaluateResponse
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return models.OPAResult{}, err
	}

	result := parsed.Result
	if result.DenyReason == "" {
		result.DenyReason = firstString(raw, "deny_reason")
	}
	if result.Policy == "" {
		result.Policy = firstString(raw, "policy")
	}
	if !result.NeedsApproval {
		result.NeedsApproval = firstBool(raw, "needs_approval")
	}
	return result, nil
}

func recordPolicy(engine string, result models.OPAResult) {
	decision := "deny"
	if result.Allow {
		decision = "allow"
	} else if result.NeedsApproval {
		decision = "needs_approval"
	} else {
		observability.RecordDenied("policy", result.DenyReason, "/"+engine)
	}
	observability.RecordPolicyDecision(engine, result.Policy, decision)
}

func (c *Client) post(ctx context.Context, path string, body []byte) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+path, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("opa request: %w", err)
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("opa status %d: %s", resp.StatusCode, string(raw))
	}
	return raw, nil
}

type refundEvaluateResponse struct {
	Result refundResult `json:"result"`
}

type refundResult struct {
	Allow         bool   `json:"allow"`
	NeedsApproval bool   `json:"needs_approval"`
	DenyReason    string `json:"deny_reason"`
}

func firstString(raw []byte, field string) string {
	var generic map[string]any
	if err := json.Unmarshal(raw, &generic); err != nil {
		return ""
	}
	result, _ := generic["result"].(map[string]any)
	if result == nil {
		return ""
	}
	return anyToString(result[field])
}

func anyToString(value any) string {
	switch v := value.(type) {
	case string:
		return v
	case []any:
		if len(v) > 0 {
			return anyToString(v[0])
		}
	}
	return ""
}

func firstBool(raw []byte, field string) bool {
	var generic map[string]any
	if err := json.Unmarshal(raw, &generic); err != nil {
		return false
	}
	result, _ := generic["result"].(map[string]any)
	if result == nil {
		return false
	}
	switch v := result[field].(type) {
	case bool:
		return v
	}
	return false
}
