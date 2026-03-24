package executor

import (
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	cliproxyauth "github.com/router-for-me/antigravity2api/sdk/cliproxy/auth"
	cliproxyexecutor "github.com/router-for-me/antigravity2api/sdk/cliproxy/executor"
	"github.com/tidwall/gjson"
)

const antigravityInitialTrajectoryStepIndex = 4

var (
	antigravityCascadeStatesBySession    sync.Map
	antigravityCascadeStatesByTrajectory sync.Map
)

type antigravityCascadeState struct {
	mu                      sync.Mutex
	SessionKey              string
	TrajectoryID            string
	CascadeID               string
	CurrentStepIndex        int
	PreviousStepUpdateIndex int
	RequestCount            int
	LastRequestAt           time.Time
}

func antigravityCascadeSessionKey(auth *cliproxyauth.Auth, sessionKey string) string {
	baseKey := antigravityCacheKey(auth)
	if baseKey == "" {
		return strings.TrimSpace(sessionKey)
	}
	return baseKey + "::session::" + strings.TrimSpace(sessionKey)
}

func antigravityCascadeTrajectoryKey(auth *cliproxyauth.Auth, trajectoryID string) string {
	baseKey := antigravityCacheKey(auth)
	if baseKey == "" {
		return strings.TrimSpace(trajectoryID)
	}
	return baseKey + "::trajectory::" + strings.TrimSpace(trajectoryID)
}

type antigravityTrajectoryReference struct {
	TrajectoryID            string
	CurrentStepIndex        int
	PreviousStepUpdateIndex int
}

func antigravityFunctionCallCount(payload []byte) int {
	if len(payload) == 0 {
		return 0
	}
	count := 0
	gjson.GetBytes(payload, "request.contents").ForEach(func(_, content gjson.Result) bool {
		content.Get("parts").ForEach(func(_, part gjson.Result) bool {
			if part.Get("functionCall").Exists() {
				count++
			}
			return true
		})
		return true
	})
	return count
}

func resolveExecutionSessionKey(req cliproxyexecutor.Request, opts cliproxyexecutor.Options) string {
	for _, meta := range []map[string]any{opts.Metadata, req.Metadata} {
		if meta == nil {
			continue
		}
		for _, key := range []string{
			cliproxyexecutor.ExecutionSessionMetadataKey,
			"executionSessionId",
			"execution_session_id",
			"sessionId",
			"session_id",
		} {
			if value := anyToTrimmedString(meta[key]); value != "" {
				return value
			}
		}
	}
	if len(opts.OriginalRequest) > 0 {
		messages := gjson.GetBytes(opts.OriginalRequest, "messages")
		if messages.IsArray() {
			for _, msg := range messages.Array() {
				if msg.Get("type").String() != "system" || msg.Get("subtype").String() != "init" {
					continue
				}
				if sid := firstNonEmpty(msg.Get("session_id").String(), msg.Get("sessionId").String()); sid != "" {
					return sid
				}
			}
		}
	}
	return ""
}

func cascadeStateFor(auth *cliproxyauth.Auth, req cliproxyexecutor.Request, opts cliproxyexecutor.Options) *antigravityCascadeState {
	sessionKey := resolveExecutionSessionKey(req, opts)
	if sessionKey == "" {
		return nil
	}
	key := antigravityCascadeSessionKey(auth, sessionKey)
	if state, ok := antigravityCascadeStatesBySession.Load(key); ok {
		if typed, okTyped := state.(*antigravityCascadeState); okTyped && typed != nil {
			antigravityCascadeStatesByTrajectory.Store(antigravityCascadeTrajectoryKey(auth, typed.TrajectoryID), typed)
			return typed
		}
	}
	fresh := &antigravityCascadeState{
		SessionKey:   sessionKey,
		TrajectoryID: uuid.NewString(),
		CascadeID:    uuid.NewString(),
	}
	actual, _ := antigravityCascadeStatesBySession.LoadOrStore(key, fresh)
	typed, _ := actual.(*antigravityCascadeState)
	if typed == nil {
		typed = fresh
	}
	antigravityCascadeStatesByTrajectory.Store(antigravityCascadeTrajectoryKey(auth, typed.TrajectoryID), typed)
	return typed
}

func cascadeStateForTrajectory(auth *cliproxyauth.Auth, trajectoryID string) *antigravityCascadeState {
	if strings.TrimSpace(trajectoryID) == "" {
		return nil
	}
	if state, ok := antigravityCascadeStatesByTrajectory.Load(antigravityCascadeTrajectoryKey(auth, trajectoryID)); ok {
		if typed, okTyped := state.(*antigravityCascadeState); okTyped && typed != nil {
			return typed
		}
	}
	return nil
}

func antigravityNextTrajectoryStepIndex(currentStepIndex, requestCount, currentFunctionCalls int) int {
	switch {
	case requestCount == 0:
		return antigravityInitialTrajectoryStepIndex
	case currentStepIndex < antigravityInitialTrajectoryStepIndex:
		return antigravityInitialTrajectoryStepIndex
	}

	if currentFunctionCalls > 0 {
		return currentStepIndex + 2 + currentFunctionCalls
	}

	next := currentStepIndex + 3
	if requestCount == 1 {
		next++
	}
	return next
}

// nextTrajectoryReference models the current requestId.step source at a semantic level:
// the emitted requestId uses the current trajectory step index, while the previous
// step update index is kept as local state for future trajectoryReference/telemetry work.
func (s *antigravityCascadeState) nextTrajectoryReference(payload []byte) antigravityTrajectoryReference {
	currentFunctionCalls := antigravityFunctionCallCount(payload)
	s.mu.Lock()
	defer s.mu.Unlock()

	currentStepIndex := antigravityNextTrajectoryStepIndex(
		s.CurrentStepIndex,
		s.RequestCount,
		currentFunctionCalls,
	)
	previousStepUpdateIndex := 0
	if s.CurrentStepIndex >= antigravityInitialTrajectoryStepIndex {
		previousStepUpdateIndex = s.CurrentStepIndex
	}

	s.CurrentStepIndex = currentStepIndex
	s.PreviousStepUpdateIndex = previousStepUpdateIndex
	s.RequestCount++
	s.LastRequestAt = time.Now().UTC()
	return antigravityTrajectoryReference{
		TrajectoryID:            s.TrajectoryID,
		CurrentStepIndex:        currentStepIndex,
		PreviousStepUpdateIndex: previousStepUpdateIndex,
	}
}

func (s *antigravityCascadeState) nextAgentRequest(payload []byte) (string, int) {
	ref := s.nextTrajectoryReference(payload)
	return ref.TrajectoryID, ref.CurrentStepIndex
}

func clearAntigravityCascadeStateMachine() {
	antigravityCascadeStatesBySession.Range(func(key, _ any) bool {
		antigravityCascadeStatesBySession.Delete(key)
		return true
	})
	antigravityCascadeStatesByTrajectory.Range(func(key, _ any) bool {
		antigravityCascadeStatesByTrajectory.Delete(key)
		return true
	})
}
