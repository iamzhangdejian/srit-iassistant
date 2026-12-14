package types

import "testing"

func TestExpertPackUsesWorkspaceModelFallback(t *testing.T) {
	cases := []struct {
		name  string
		agent *CustomAgent
		want  bool
	}{
		{
			name:  "yaml expert pack",
			agent: &CustomAgent{ID: "builtin-expert-contract", IsBuiltin: true},
			want:  true,
		},
		{
			name:  "custom expert pack",
			agent: &CustomAgent{ID: "builtin-expert-1a2b3c4d", IsBuiltin: false},
			want:  true,
		},
		{
			name:  "other builtin without model",
			agent: &CustomAgent{ID: "builtin-smart-reasoning", IsBuiltin: true},
			want:  false,
		},
		{
			name:  "plain custom agent",
			agent: &CustomAgent{ID: "agent-123", IsBuiltin: false},
			want:  false,
		},
		{
			name:  "nil agent",
			agent: nil,
			want:  false,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := UsesWorkspaceModelFallback(c.agent); got != c.want {
				t.Fatalf("UsesWorkspaceModelFallback(%v) = %v, want %v", c.agent, got, c.want)
			}
		})
	}
}
