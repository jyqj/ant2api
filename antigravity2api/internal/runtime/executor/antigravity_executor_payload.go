package executor

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	agauth "github.com/router-for-me/antigravity2api/internal/auth/antigravity"
	"github.com/router-for-me/antigravity2api/internal/config"
	"github.com/router-for-me/antigravity2api/internal/util"
	cliproxyauth "github.com/router-for-me/antigravity2api/sdk/cliproxy/auth"
	cliproxyexecutor "github.com/router-for-me/antigravity2api/sdk/cliproxy/executor"
	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
)

func prepareAntigravityPayload(
	ctx context.Context,
	auth *cliproxyauth.Auth,
	req cliproxyexecutor.Request,
	opts cliproxyexecutor.Options,
	modelName string,
	token string,
	cfg *config.Config,
	payload []byte,
) ([]byte, string, string) {
	projectID := resolveProjectID(auth)
	payload, reqType := geminiToAntigravity(auth, req, opts, modelName, payload, projectID)
	payload, _ = sjson.SetBytes(payload, "model", modelName)
	payload = stripDeniedUrlsFromPayload(ctx, auth, token, cfg, projectID, payload)
	payload = normalizeAntigravitySchemaPayload(modelName, payload)
	return payload, reqType, projectID
}

func normalizeAntigravitySchemaPayload(modelName string, payload []byte) []byte {
	useAntigravitySchema := strings.Contains(modelName, "claude") || strings.Contains(modelName, "gemini-3-pro") || strings.Contains(modelName, "gemini-3.1-pro")
	payloadStr := string(payload)
	paths := make([]string, 0)
	util.Walk(gjson.Parse(payloadStr), "", "parametersJsonSchema", &paths)
	for _, p := range paths {
		payloadStr, _ = util.RenameKey(payloadStr, p, p[:len(p)-len("parametersJsonSchema")]+"parameters")
	}

	if useAntigravitySchema {
		payloadStr = util.CleanJSONSchemaForAntigravity(payloadStr)
	} else {
		payloadStr = util.CleanJSONSchemaForGemini(payloadStr)
	}

	if strings.Contains(modelName, "claude") {
		payloadStr, _ = sjson.Set(payloadStr, "request.toolConfig.functionCallingConfig.mode", "VALIDATED")
	}

	return []byte(payloadStr)
}

func buildAntigravityRequestLogAuth(auth *cliproxyauth.Auth) (authID, authLabel, authType, authValue string) {
	if auth == nil {
		return "", "", "", ""
	}
	authID = auth.ID
	authLabel = auth.Label
	authType, authValue = auth.AccountInfo()
	return authID, authLabel, authType, authValue
}

func geminiToAntigravity(auth *cliproxyauth.Auth, req cliproxyexecutor.Request, opts cliproxyexecutor.Options, modelName string, payload []byte, projectID string) ([]byte, string) {
	template, _ := sjson.Set(string(payload), "model", modelName)
	template, _ = sjson.Set(template, "userAgent", "antigravity")
	template, _ = sjson.Delete(template, "request.model")
	template, _ = sjson.Delete(template, "request.safetySettings")
	template, _ = sjson.Delete(template, "request.safety_settings")

	reqType := resolveAntigravityRequestType(req, opts, modelName, payload)
	isImageModel := reqType == "image_gen"
	template, _ = sjson.Set(template, "requestType", reqType)

	if projectID != "" {
		template, _ = sjson.Set(template, "project", projectID)
	}

	if isImageModel {
		template, _ = sjson.Set(template, "requestId", generateImageGenRequestID())
	} else {
		if trajectoryID, stepIndex, ok := extractTrajectoryReference([]byte(template)); ok {
			template, _ = sjson.Set(template, "requestId", generateTrajectoryRequestID(reqType, trajectoryID, stepIndex))
		} else if reqType == "agent" {
			tid, si := resolveTrajectoryContext(auth, req, opts, payload)
			template, _ = sjson.Set(template, "requestId", generateTrajectoryRequestID(reqType, tid, si))
		} else {
			template, _ = sjson.Set(template, "requestId", generateRequestID(reqType))
		}
		template, _ = sjson.Set(template, "request.sessionId", generateStableSessionID(auth, payload))
	}
	template, _ = sjson.Delete(template, "request.trajectoryReference")
	template, _ = sjson.Delete(template, "request.trajectory_reference")
	template, _ = sjson.Delete(template, "trajectoryReference")
	template, _ = sjson.Delete(template, "trajectory_reference")

	if toolConfig := gjson.Get(template, "toolConfig"); toolConfig.Exists() && !gjson.Get(template, "request.toolConfig").Exists() {
		template, _ = sjson.SetRaw(template, "request.toolConfig", toolConfig.Raw)
		template, _ = sjson.Delete(template, "toolConfig")
	}

	return []byte(template), reqType
}

func generateRequestID(requestType string) string {
	prefix := strings.TrimSpace(requestType)
	if prefix == "" {
		prefix = "agent"
	}
	return prefix + "/" + uuid.NewString()
}

func generateTrajectoryRequestID(requestType, trajectoryID string, stepIndex int) string {
	prefix := strings.TrimSpace(requestType)
	if prefix == "" {
		prefix = "agent"
	}
	return fmt.Sprintf("%s/%d/%s/%d", prefix, time.Now().UnixMilli(), trajectoryID, stepIndex)
}

func generateImageGenRequestID() string {
	return fmt.Sprintf("image_gen/%d/%s/12", time.Now().UnixMilli(), uuid.NewString())
}

func extractTrajectoryReference(payload []byte) (trajectoryID string, stepIndex int, ok bool) {
	if len(payload) == 0 {
		return "", 0, false
	}
	for _, base := range []string{"request.trajectoryReference", "trajectoryReference", "request.trajectory_reference", "trajectory_reference"} {
		trajectoryID = strings.TrimSpace(firstNonEmpty(
			gjson.GetBytes(payload, base+".trajectoryId").String(),
			gjson.GetBytes(payload, base+".trajectory_id").String(),
		))
		if trajectoryID == "" {
			continue
		}
		switch {
		case gjson.GetBytes(payload, base+".stepIndex").Exists():
			stepIndex = int(gjson.GetBytes(payload, base+".stepIndex").Int())
		case gjson.GetBytes(payload, base+".step_index").Exists():
			stepIndex = int(gjson.GetBytes(payload, base+".step_index").Int())
		}
		return trajectoryID, stepIndex, true
	}
	return "", 0, false
}

func resolveTrajectoryContext(auth *cliproxyauth.Auth, req cliproxyexecutor.Request, opts cliproxyexecutor.Options, payload []byte) (trajectoryID string, stepIndex int) {
	if state := cascadeStateFor(auth, req, opts); state != nil {
		return state.nextAgentRequest(payload)
	}
	return uuid.NewString(), antigravityInitialTrajectoryStepIndex
}

func extractTrajectoryFromRequestID(requestID string) (trajectoryID string, stepIndex int) {
	if requestID == "" {
		return uuid.NewString(), 0
	}
	parts := strings.Split(requestID, "/")
	if len(parts) == 4 {
		trajectoryID = parts[2]
		if idx, err := strconv.Atoi(parts[3]); err == nil {
			stepIndex = idx
		}
		return trajectoryID, stepIndex
	}
	return requestID, 0
}

func generateSessionID() string {
	randSourceMutex.Lock()
	n := randSource.Int63n(9_000_000_000_000_000_000)
	randSourceMutex.Unlock()
	return strconv.FormatInt(n, 10)
}

func generateStableSessionID(auth *cliproxyauth.Auth, _ []byte) string {
	if auth != nil && auth.Metadata != nil {
		if sid, ok := auth.Metadata["antigravity_session_id"].(string); ok && strings.TrimSpace(sid) != "" {
			return strings.TrimSpace(sid)
		}
	}
	return ensureAntigravitySessionID(auth)
}

func generateProjectID() string {
	randSourceMutex.Lock()
	suffix := randSource.Int63n(999999-100000) + 100000
	randSourceMutex.Unlock()
	return fmt.Sprintf("cloudaicompanion-prod-%d", suffix)
}

func resolveUserAgent(auth *cliproxyauth.Auth) string {
	if auth != nil {
		if auth.Attributes != nil {
			if ua := strings.TrimSpace(auth.Attributes["user_agent"]); ua != "" {
				return ua
			}
		}
	}
	return agauth.CurrentAPIUserAgent()
}
