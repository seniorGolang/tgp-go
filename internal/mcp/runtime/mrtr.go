// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package runtime

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"sort"
	"time"
)

type inputContextKey struct{}

// InputBundle — inputResponses + requestState на retry.
type InputBundle struct {
	Responses map[string]any
	State     string
}

// InputRequired — доменная ошибка → resultType input_required.
type InputRequired struct {
	Requests map[string]any
	State    string
}

// Error реализует error.
func (e *InputRequired) Error() (text string) {

	return "mcp input required"
}

// ErrInputRequired создаёт InputRequired.
func ErrInputRequired(requests map[string]any, state string) (err error) {

	return &InputRequired{Requests: requests, State: state}
}

// AsInputRequired извлекает InputRequired.
func AsInputRequired(err error) (required *InputRequired, ok bool) {

	if err == nil {
		return nil, false
	}
	ok = errors.As(err, &required)
	return
}

// WithInput кладёт InputBundle в context.
func WithInput(ctx context.Context, bundle InputBundle) (out context.Context) {

	return context.WithValue(ctx, inputContextKey{}, bundle)
}

// InputFromContext читает InputBundle.
func InputFromContext(ctx context.Context) (bundle InputBundle, ok bool) {

	bundle, ok = ctx.Value(inputContextKey{}).(InputBundle)
	return
}

// SealState подписывает opaque state HMAC-SHA256.
func SealState(key []byte, payload any, ttl time.Duration) (state string, err error) {

	body := map[string]any{
		"exp":  time.Now().Add(ttl).Unix(),
		"data": payload,
	}
	var raw []byte
	if raw, err = json.Marshal(body); err != nil {
		return
	}
	mac := hmac.New(sha256.New, key)
	_, _ = mac.Write(raw)
	sig := mac.Sum(nil)
	state = base64.RawURLEncoding.EncodeToString(raw) + "." + base64.RawURLEncoding.EncodeToString(sig)
	return
}

// OpenState проверяет и раскрывает state.
func OpenState(key []byte, state string) (payload json.RawMessage, err error) {

	parts := splitState(state)
	if len(parts) != 2 {
		err = errors.New("invalid requestState")
		return
	}
	var raw []byte
	if raw, err = base64.RawURLEncoding.DecodeString(parts[0]); err != nil {
		return
	}
	var sig []byte
	if sig, err = base64.RawURLEncoding.DecodeString(parts[1]); err != nil {
		return
	}
	mac := hmac.New(sha256.New, key)
	_, _ = mac.Write(raw)
	if !hmac.Equal(sig, mac.Sum(nil)) {
		err = errors.New("requestState integrity check failed")
		return
	}
	var body struct {
		Exp  int64           `json:"exp"`
		Data json.RawMessage `json:"data"`
	}
	if err = json.Unmarshal(raw, &body); err != nil {
		return
	}
	if time.Now().Unix() > body.Exp {
		err = errors.New("requestState expired")
		return
	}
	payload = body.Data
	return
}

func splitState(state string) (parts []string) {

	idx := -1
	for i := len(state) - 1; i >= 0; i-- {
		if state[i] == '.' {
			idx = i
			break
		}
	}
	if idx < 0 {
		return nil
	}
	return []string{state[:idx], state[idx+1:]}
}

// CallToolResultFromInputRequired строит wire result.
func CallToolResultFromInputRequired(required *InputRequired) (result CallToolResult) {

	result.ResultType = ResultInputRequired
	result.InputRequests = required.Requests
	result.RequestState = required.State
	return
}

// RequireCapabilitiesForInput проверяет, что клиент объявил capabilities для inputRequests.
func RequireCapabilitiesForInput(meta RequestMeta, required *InputRequired) (err error) {

	if required == nil {
		return nil
	}
	needed := map[string]struct{}{}
	for _, raw := range required.Requests {
		req, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		method, _ := req["method"].(string)
		switch method {
		case "elicitation/create":
			needed["elicitation"] = struct{}{}
		case "sampling/createMessage":
			needed["sampling"] = struct{}{}
		case "roots/list":
			needed["roots"] = struct{}{}
		}
	}
	missing := map[string]any{}
	var names []string
	for capName := range needed {
		names = append(names, capName)
	}
	sort.Strings(names)
	for _, capName := range names {
		switch capName {
		case "elicitation":
			if meta.ClientCapabilities.Elicitation == nil {
				missing["elicitation"] = map[string]any{}
			}
		case "sampling":
			if meta.ClientCapabilities.Sampling == nil {
				missing["sampling"] = map[string]any{}
			}
		case "roots":
			if meta.ClientCapabilities.Roots == nil {
				missing["roots"] = map[string]any{}
			}
		}
	}
	if len(missing) == 0 {
		return nil
	}
	return MissingCapability(missing)
}
