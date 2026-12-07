package api

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/M0-AR/haven/internal/audit"
	"github.com/M0-AR/haven/internal/config"
	"github.com/M0-AR/haven/internal/detect"
	"github.com/M0-AR/haven/internal/store"
)

type Gateway struct {
	cfg    *config.Config
	engine *detect.Engine
	audit  *audit.Logger
	client *http.Client
}

func NewGateway(cfg *config.Config, engine *detect.Engine, a *audit.Logger) *Gateway {
	return &Gateway{cfg: cfg, engine: engine, audit: a, client: &http.Client{Timeout: 120 * time.Second}}
}

type substitution struct {
	Token string
	Plain string
	Type  string
}

func (g *Gateway) Chat(w http.ResponseWriter, r *http.Request, key store.APIKey) {
	raw, err := io.ReadAll(io.LimitReader(r.Body, 16<<20))
	if err != nil {
		writeErr(w, http.StatusBadRequest, "cannot read request")
		return
	}
	var body map[string]any
	if err := json.Unmarshal(raw, &body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	subs, count, err := g.redact(body)
	if err != nil {
		writeErr(w, http.StatusBadGateway, "redaction failed: "+err.Error())
		return
	}
	stream, _ := body["stream"].(bool)
	if stream {
		body["stream"] = false
	}
	redacted, err := json.Marshal(body)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "cannot encode request")
		return
	}
	provider := "openai"
	if g.cfg.OpenAIKey == "" && g.cfg.AnthropicKey != "" {
		provider = "anthropic"
	}
	status, upstream, err := g.call(r.Context(), provider, redacted)
	if err != nil {
		writeErr(w, http.StatusBadGateway, "upstream error: "+err.Error())
		return
	}
	upstream = detokenizeJSON(upstream, subs)
	model, _ := body["model"].(string)
	_, _ = g.audit.Append(key.TenantID, audit.Entry{
		Actor: key.Name, Action: "ai_redact", Decision: "allow", IP: remoteIP(r),
		Metadata: map[string]any{"model": model, "redactions": count, "stream": stream, "provider": provider, "status": status},
	})
	w.Header().Set("X-Haven-Redactions", fmt.Sprintf("%d", count))
	if status != http.StatusOK {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write(upstream)
		return
	}
	if stream {
		writeSyntheticSSE(w, upstream)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(upstream)
}

func (g *Gateway) redact(body map[string]any) (subs map[string]string, count int, err error) {
	defer func() {
		if rec := recover(); rec != nil {
			subs = nil
			err = fmt.Errorf("detector panic")
		}
	}()
	subs = map[string]string{}
	byValue := map[string]string{}
	msgs, ok := body["messages"].([]any)
	if !ok {
		return subs, 0, fmt.Errorf("messages array is required")
	}
	for _, m := range msgs {
		msg, ok := m.(map[string]any)
		if !ok {
			continue
		}
		content, ok := msg["content"]
		if !ok {
			continue
		}
		switch c := content.(type) {
		case string:
			redacted, n := g.redactText(c, subs, byValue)
			msg["content"] = redacted
			count += n
		case []any:
			for _, part := range c {
				pm, ok := part.(map[string]any)
				if !ok {
					continue
				}
				text, ok := pm["text"].(string)
				if !ok {
					continue
				}
				redacted, n := g.redactText(text, subs, byValue)
				pm["text"] = redacted
				count += n
			}
		}
	}
	return subs, count, nil
}

func (g *Gateway) redactText(text string, subs map[string]string, byValue map[string]string) (string, int) {
	matches := g.engine.Detect(text, g.cfg.Country)
	if len(matches) == 0 {
		return text, 0
	}
	var b strings.Builder
	last := 0
	count := 0
	for _, m := range matches {
		token, ok := byValue[m.Value]
		if !ok {
			token = "tok_" + tokenType(m.Type) + "_" + randomHex(6)
			byValue[m.Value] = token
			subs[token] = m.Value
		}
		b.WriteString(text[last:m.Start])
		b.WriteString(token)
		last = m.End
		count++
	}
	b.WriteString(text[last:])
	return b.String(), count
}

func (g *Gateway) call(ctx context.Context, provider string, body []byte) (int, []byte, error) {
	if provider == "anthropic" {
		return g.callAnthropic(ctx, body)
	}
	endpoint := openAIEndpoint(g.cfg.UpstreamURL)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return 0, nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+g.cfg.OpenAIKey)
	return g.do(req)
}

func (g *Gateway) callAnthropic(ctx context.Context, openAIReq []byte) (int, []byte, error) {
	var in map[string]any
	if err := json.Unmarshal(openAIReq, &in); err != nil {
		return 0, nil, err
	}
	var systemParts []string
	var msgs []any
	if list, ok := in["messages"].([]any); ok {
		for _, m := range list {
			msg, ok := m.(map[string]any)
			if !ok {
				continue
			}
			role, _ := msg["role"].(string)
			content, _ := msg["content"].(string)
			if role == "system" {
				systemParts = append(systemParts, content)
				continue
			}
			msgs = append(msgs, map[string]any{"role": role, "content": content})
		}
	}
	maxTokens := 1024
	if v, ok := in["max_tokens"].(float64); ok && v > 0 {
		maxTokens = int(v)
	}
	reqBody := map[string]any{"model": in["model"], "max_tokens": maxTokens, "messages": msgs}
	if len(systemParts) > 0 {
		reqBody["system"] = strings.Join(systemParts, "\n\n")
	}
	if v, ok := in["temperature"]; ok {
		reqBody["temperature"] = v
	}
	if v, ok := in["stop"]; ok {
		reqBody["stop_sequences"] = v
	}
	payload, err := json.Marshal(reqBody)
	if err != nil {
		return 0, nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, anthropicEndpoint(g.cfg.UpstreamURL), bytes.NewReader(payload))
	if err != nil {
		return 0, nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", g.cfg.AnthropicKey)
	req.Header.Set("anthropic-version", "2023-06-01")
	status, raw, err := g.do(req)
	if err != nil || status != http.StatusOK {
		return status, raw, err
	}
	var resp struct {
		ID      string `json:"id"`
		Model   string `json:"model"`
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
		StopReason string `json:"stop_reason"`
		Usage      struct {
			InputTokens  int `json:"input_tokens"`
			OutputTokens int `json:"output_tokens"`
		} `json:"usage"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil {
		return status, raw, nil
	}
	var text strings.Builder
	for _, c := range resp.Content {
		if c.Type == "text" {
			text.WriteString(c.Text)
		}
	}
	finish := "stop"
	if resp.StopReason == "max_tokens" {
		finish = "length"
	}
	out := map[string]any{
		"id": resp.ID, "object": "chat.completion", "created": time.Now().Unix(),
		"model": resp.Model,
		"choices": []any{map[string]any{
			"index": 0, "message": map[string]any{"role": "assistant", "content": text.String()},
			"finish_reason": finish,
		}},
		"usage": map[string]any{
			"prompt_tokens": resp.Usage.InputTokens, "completion_tokens": resp.Usage.OutputTokens,
			"total_tokens": resp.Usage.InputTokens + resp.Usage.OutputTokens,
		},
	}
	converted, err := json.Marshal(out)
	if err != nil {
		return status, raw, nil
	}
	return http.StatusOK, converted, nil
}

func (g *Gateway) do(req *http.Request) (int, []byte, error) {
	resp, err := g.client.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
	if err != nil {
		return resp.StatusCode, nil, err
	}
	return resp.StatusCode, raw, nil
}

func detokenizeJSON(raw []byte, subs map[string]string) []byte {
	if len(subs) == 0 {
		return raw
	}
	var v any
	if err := json.Unmarshal(raw, &v); err != nil {
		return raw
	}
	v = walk(v, subs)
	out, err := json.Marshal(v)
	if err != nil {
		return raw
	}
	return out
}

func walk(v any, subs map[string]string) any {
	switch x := v.(type) {
	case string:
		for token, plain := range subs {
			x = strings.ReplaceAll(x, token, plain)
		}
		return x
	case []any:
		for i := range x {
			x[i] = walk(x[i], subs)
		}
		return x
	case map[string]any:
		for k := range x {
			x[k] = walk(x[k], subs)
		}
		return x
	}
	return v
}

func writeSyntheticSSE(w http.ResponseWriter, raw []byte) {
	var resp struct {
		ID      string `json:"id"`
		Model   string `json:"model"`
		Choices []struct {
			Message struct {
				Role    string `json:"role"`
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil || len(resp.Choices) == 0 {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(raw)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.WriteHeader(http.StatusOK)
	flusher, _ := w.(http.Flusher)
	created := time.Now().Unix()
	role := resp.Choices[0].Message.Role
	if role == "" {
		role = "assistant"
	}
	first := map[string]any{
		"id": resp.ID, "object": "chat.completion.chunk", "created": created, "model": resp.Model,
		"choices": []any{map[string]any{
			"index": 0, "delta": map[string]any{"role": role, "content": resp.Choices[0].Message.Content},
			"finish_reason": nil,
		}},
	}
	last := map[string]any{
		"id": resp.ID, "object": "chat.completion.chunk", "created": created, "model": resp.Model,
		"choices": []any{map[string]any{
			"index": 0, "delta": map[string]any{}, "finish_reason": "stop",
		}},
	}
	for _, chunk := range []any{first, last} {
		b, _ := json.Marshal(chunk)
		_, _ = fmt.Fprintf(w, "data: %s\n\n", b)
		if flusher != nil {
			flusher.Flush()
		}
	}
	_, _ = fmt.Fprint(w, "data: [DONE]\n\n")
	if flusher != nil {
		flusher.Flush()
	}
}

func openAIEndpoint(base string) string {
	base = strings.TrimRight(base, "/")
	if strings.HasSuffix(base, "/chat/completions") {
		return base
	}
	if strings.HasSuffix(base, "/v1") {
		return base + "/chat/completions"
	}
	return base + "/v1/chat/completions"
}

func anthropicEndpoint(base string) string {
	base = strings.TrimRight(base, "/")
	if strings.Contains(base, "anthropic.com") {
		return "https://api.anthropic.com/v1/messages"
	}
	if strings.HasSuffix(base, "/v1") {
		return base + "/messages"
	}
	return base + "/v1/messages"
}

func tokenType(t string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(t) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		} else if b.Len() > 0 && !strings.HasSuffix(b.String(), "_") {
			b.WriteByte('_')
		}
	}
	out := strings.Trim(b.String(), "_")
	if out == "" {
		return "value"
	}
	return out
}

func randomHex(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "000000"
	}
	return hex.EncodeToString(b)
}
