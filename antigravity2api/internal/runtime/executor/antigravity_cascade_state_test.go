package executor

import (
	"testing"

	cliproxyauth "github.com/router-for-me/antigravity2api/sdk/cliproxy/auth"
	cliproxyexecutor "github.com/router-for-me/antigravity2api/sdk/cliproxy/executor"
)

func TestCascadeStateMachine_SessionScopedLifecycle(t *testing.T) {
	clearAntigravityTransientState()
	defer clearAntigravityTransientState()

	auth := &cliproxyauth.Auth{
		ID:       "auth-cascade-state-test",
		Provider: "antigravity",
		Metadata: map[string]any{},
	}

	optsA := cliproxyexecutor.Options{Metadata: map[string]any{
		cliproxyexecutor.ExecutionSessionMetadataKey: "sess-a",
	}}
	optsB := cliproxyexecutor.Options{Metadata: map[string]any{
		cliproxyexecutor.ExecutionSessionMetadataKey: "sess-b",
	}}

	stateA1 := cascadeStateFor(auth, cliproxyexecutor.Request{}, optsA)
	if stateA1 == nil {
		t.Fatal("expected state for sess-a")
	}
	if stateA1.SessionKey != "sess-a" {
		t.Fatalf("SessionKey = %q", stateA1.SessionKey)
	}
	if stateA1.TrajectoryID == "" || stateA1.CascadeID == "" {
		t.Fatalf("expected non-empty IDs: %#v", stateA1)
	}

	stateA2 := cascadeStateFor(auth, cliproxyexecutor.Request{}, optsA)
	if stateA2 == nil {
		t.Fatal("expected second state for sess-a")
	}
	if stateA1.TrajectoryID != stateA2.TrajectoryID {
		t.Fatalf("same session should reuse trajectoryID: %q vs %q", stateA1.TrajectoryID, stateA2.TrajectoryID)
	}
	if stateA1.CascadeID != stateA2.CascadeID {
		t.Fatalf("same session should reuse cascadeID: %q vs %q", stateA1.CascadeID, stateA2.CascadeID)
	}

	if got := cascadeStateForTrajectory(auth, stateA1.TrajectoryID); got == nil || got.CascadeID != stateA1.CascadeID {
		t.Fatalf("expected trajectory reverse lookup to return sess-a state, got %#v", got)
	}

	payloadNoToolsA := []byte(`{"request":{"contents":[{"role":"user","parts":[{"text":"hello"}]}]}}`)
	payloadNoToolsB := []byte(`{"request":{"contents":[{"role":"user","parts":[{"text":"hello"}]},{"role":"model","parts":[{"text":"ok"}]},{"role":"user","parts":[{"text":"continue"}]}]}}`)
	payloadTwoToolSteps := []byte(`{"request":{"contents":[{"role":"user","parts":[{"text":"hello"}]},{"role":"model","parts":[{"text":"ok"}]},{"role":"user","parts":[{"text":"continue"}]},{"role":"model","parts":[{"functionCall":{"name":"view_file"}}]},{"role":"user","parts":[{"functionResponse":{"name":"view_file","response":{}}}]},{"role":"model","parts":[{"functionCall":{"name":"list_directory"}}]},{"role":"user","parts":[{"functionResponse":{"name":"list_directory","response":{}}}]}]}}`)
	payloadFourToolSteps := []byte(`{"request":{"contents":[{"role":"user","parts":[{"text":"hello"}]},{"role":"model","parts":[{"text":"ok"}]},{"role":"user","parts":[{"text":"continue"}]},{"role":"model","parts":[{"functionCall":{"name":"view_file"}}]},{"role":"user","parts":[{"functionResponse":{"name":"view_file","response":{}}}]},{"role":"model","parts":[{"functionCall":{"name":"list_directory"}}]},{"role":"user","parts":[{"functionResponse":{"name":"list_directory","response":{}}}]},{"role":"model","parts":[{"functionCall":{"name":"view_file"}}]},{"role":"user","parts":[{"functionResponse":{"name":"view_file","response":{}}}]},{"role":"model","parts":[{"functionCall":{"name":"view_file"}}]},{"role":"user","parts":[{"functionResponse":{"name":"view_file","response":{}}}]}]}}`)

	traj1, step1 := stateA1.nextAgentRequest(payloadNoToolsA)
	traj2, step2 := stateA1.nextAgentRequest(payloadNoToolsB)
	if traj1 != stateA1.TrajectoryID || traj2 != stateA1.TrajectoryID {
		t.Fatalf("state returned unexpected trajectory IDs: %q %q", traj1, traj2)
	}
	if step1 != antigravityInitialTrajectoryStepIndex || step2 != antigravityInitialTrajectoryStepIndex+4 {
		t.Fatalf("unexpected trajectory steps: %d, %d", step1, step2)
	}
	if _, step3 := stateA1.nextAgentRequest(payloadNoToolsB); step3 != 11 {
		t.Fatalf("expected third no-tool trajectory step = 11, got %d", step3)
	}
	if _, step4 := stateA1.nextAgentRequest(payloadTwoToolSteps); step4 != 15 {
		t.Fatalf("expected tool-driven trajectory step = 15, got %d", step4)
	}
	if _, step5 := stateA1.nextAgentRequest(payloadFourToolSteps); step5 != 21 {
		t.Fatalf("expected heavy tool-driven trajectory step = 21, got %d", step5)
	}
	if stateA1.CurrentStepIndex != 21 {
		t.Fatalf("CurrentStepIndex = %d, want 21", stateA1.CurrentStepIndex)
	}
	if stateA1.PreviousStepUpdateIndex != 15 {
		t.Fatalf("PreviousStepUpdateIndex = %d, want 15", stateA1.PreviousStepUpdateIndex)
	}

	stateB := cascadeStateFor(auth, cliproxyexecutor.Request{}, optsB)
	if stateB == nil {
		t.Fatal("expected state for sess-b")
	}
	if stateB.TrajectoryID == stateA1.TrajectoryID {
		t.Fatalf("different session should get different trajectoryID: %q", stateB.TrajectoryID)
	}
	if stateB.CascadeID == stateA1.CascadeID {
		t.Fatalf("different session should get different cascadeID: %q", stateB.CascadeID)
	}
	if _, stepB := stateB.nextAgentRequest(payloadNoToolsA); stepB != antigravityInitialTrajectoryStepIndex {
		t.Fatalf("new session should restart trajectory step at %d, got %d", antigravityInitialTrajectoryStepIndex, stepB)
	}
	if stateB.PreviousStepUpdateIndex != 0 {
		t.Fatalf("fresh session PreviousStepUpdateIndex = %d, want 0", stateB.PreviousStepUpdateIndex)
	}
}
