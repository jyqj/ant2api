package executor

import (
	"fmt"
	"strconv"

	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
)

var cacheControlEphemeral = []byte(`{"type":"ephemeral"}`)

// stripHourlyCacheTTL removes the "ttl" field from all cache_control blocks
// that specify "1h". The Gemini backend does not support configurable cache TTL,
// so 1-hour caching is not available. Stripping the field silently downgrades
// to the default 5-minute behaviour.
func stripHourlyCacheTTL(data []byte) []byte {
	// Scan all JSON paths where cache_control.ttl might appear:
	// tools.N.cache_control, system.N.cache_control, messages.N.content.N.cache_control
	changed := false

	// Helper: strip ttl from a cache_control at the given path prefix.
	strip := func(result gjson.Result, pathPrefix string) {
		if !result.IsArray() {
			return
		}
		for i, item := range result.Array() {
			cc := item.Get("cache_control")
			if !cc.Exists() {
				continue
			}
			ttl := cc.Get("ttl")
			if !ttl.Exists() {
				continue
			}
			// Strip any non-5m TTL (reject 1h, or any future unsupported value)
			if ttl.String() != "5m" {
				path := fmt.Sprintf("%s.%d.cache_control.ttl", pathPrefix, i)
				data, _ = sjson.DeleteBytes(data, path)
				changed = true
			}
		}
	}

	strip(gjson.GetBytes(data, "tools"), "tools")
	strip(gjson.GetBytes(data, "system"), "system")

	// Messages: cache_control lives on content blocks inside each message.
	if msgs := gjson.GetBytes(data, "messages"); msgs.IsArray() {
		for mi, msg := range msgs.Array() {
			if content := msg.Get("content"); content.IsArray() {
				for ci, block := range content.Array() {
					cc := block.Get("cache_control")
					if !cc.Exists() {
						continue
					}
					ttl := cc.Get("ttl")
					if ttl.Exists() && ttl.String() != "5m" {
						path := fmt.Sprintf("messages.%d.content.%d.cache_control.ttl", mi, ci)
						data, _ = sjson.DeleteBytes(data, path)
						changed = true
					}
				}
			}
		}
	}

	_ = changed
	return data
}

// ensureCacheControl auto-injects cache_control breakpoints into a Claude API
// request when absent. Follows the Claude hierarchy: tools → system → messages.
//
// It also strips unsupported cache TTLs (e.g. "1h") — only the default 5-minute
// TTL is supported when proxying through the Gemini backend.
//
// Breakpoint rules:
//   - Last tool: cache_control added if no tool already has one
//   - Last system element: cache_control added (string system promoted to array)
//   - Second-to-last user turn: cache_control on last content block,
//     skipped entirely if any message content block already has cache_control
func ensureCacheControl(input []byte) []byte {
	if len(input) == 0 || !gjson.ValidBytes(input) {
		return input
	}

	output := append([]byte(nil), input...)

	// Strip unsupported 1-hour (or other non-5m) cache TTLs before processing.
	output = stripHourlyCacheTTL(output)

	// --- Tools: cache_control on last tool ---
	if toolsResult := gjson.GetBytes(output, "tools"); toolsResult.IsArray() {
		if arr := toolsResult.Array(); len(arr) > 0 {
			lastIdx := len(arr) - 1
			path := fmt.Sprintf("tools.%d.cache_control", lastIdx)
			if !gjson.GetBytes(output, path).Exists() {
				output, _ = sjson.SetRawBytes(output, path, cacheControlEphemeral)
			}
		}
	}

	// --- System: cache_control on last element; promote string to array ---
	if systemResult := gjson.GetBytes(output, "system"); systemResult.Exists() {
		switch {
		case systemResult.Type == gjson.String:
			raw := fmt.Sprintf(`[{"type":"text","text":%s,"cache_control":{"type":"ephemeral"}}]`,
				strconv.Quote(systemResult.String()))
			output, _ = sjson.SetRawBytes(output, "system", []byte(raw))
		case systemResult.IsArray():
			if arr := systemResult.Array(); len(arr) > 0 {
				path := fmt.Sprintf("system.%d.cache_control", len(arr)-1)
				if !gjson.GetBytes(output, path).Exists() {
					output, _ = sjson.SetRawBytes(output, path, cacheControlEphemeral)
				}
			}
		}
	}

	// --- Messages: second-to-last user turn ---
	messagesResult := gjson.GetBytes(output, "messages")
	if !messagesResult.IsArray() {
		return output
	}
	msgs := messagesResult.Array()

	// Skip if any content block already carries cache_control.
	for _, msg := range msgs {
		if content := msg.Get("content"); content.IsArray() {
			for _, block := range content.Array() {
				if block.Get("cache_control").Exists() {
					return output
				}
			}
		}
	}

	// Collect user-turn indices.
	var userIndices []int
	for i, msg := range msgs {
		if msg.Get("role").String() == "user" {
			userIndices = append(userIndices, i)
		}
	}
	if len(userIndices) < 2 {
		return output
	}

	targetIdx := userIndices[len(userIndices)-2]
	content := msgs[targetIdx].Get("content")

	switch {
	case content.Type == gjson.String:
		raw := fmt.Sprintf(`[{"type":"text","text":%s,"cache_control":{"type":"ephemeral"}}]`,
			strconv.Quote(content.String()))
		output, _ = sjson.SetRawBytes(output, fmt.Sprintf("messages.%d.content", targetIdx), []byte(raw))
	case content.IsArray():
		if arr := content.Array(); len(arr) > 0 {
			path := fmt.Sprintf("messages.%d.content.%d.cache_control", targetIdx, len(arr)-1)
			if !gjson.GetBytes(output, path).Exists() {
				output, _ = sjson.SetRawBytes(output, path, cacheControlEphemeral)
			}
		}
	}

	return output
}
