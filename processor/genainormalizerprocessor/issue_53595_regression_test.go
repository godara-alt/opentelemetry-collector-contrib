// Copyright The OpenTelemetry Authors
// SPDX-License-Identifier: Apache-2.0

package genainormalizerprocessor

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestNormalize_BuiltInKindGates ensures generic steps do not become agent
// invocations or inference calls, even when originals are removed.
func TestNormalize_BuiltInKindGates(t *testing.T) {
	cases := []struct {
		name          string
		source        SourceName
		sourceKey     string
		kind          string
		operationName string
		agentName     bool
	}{
		{"openinference chain", SourceOpenInference, "openinference.span.kind", "CHAIN", "", false},
		{"openinference prompt", SourceOpenInference, "openinference.span.kind", "PROMPT", "", false},
		{"openinference llm", SourceOpenInference, "openinference.span.kind", "LLM", "chat", false},
		{"openinference agent", SourceOpenInference, "openinference.span.kind", "AGENT", "invoke_agent", false},
		{"openllmetry task", SourceOpenLLMetry, "traceloop.span.kind", "task", "", false},
		{"openllmetry tool", SourceOpenLLMetry, "traceloop.span.kind", "tool", "execute_tool", false},
		{"openllmetry workflow", SourceOpenLLMetry, "traceloop.span.kind", "workflow", "invoke_workflow", true},
		{"openllmetry agent", SourceOpenLLMetry, "traceloop.span.kind", "agent", "invoke_agent", true},
		{"openllmetry unknown", SourceOpenLLMetry, "traceloop.span.kind", "custom-step", "", false},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			p := newGenaiNormalizerProcessor(&Config{
				Sources: []Source{{Name: tt.source, RemoveOriginals: true}},
			})
			td, span := newSpan()
			span.Attributes().PutStr(tt.sourceKey, tt.kind)
			if tt.source == SourceOpenLLMetry {
				span.Attributes().PutStr("traceloop.entity.name", "step-name")
			}
			out, err := p.processTraces(t.Context(), td)
			require.NoError(t, err)
			attrs := out.ResourceSpans().At(0).ScopeSpans().At(0).Spans().At(0).Attributes()

			gotOperation, ok := attrs.Get("gen_ai.operation.name")
			if tt.operationName == "" {
				assert.False(t, ok, "non-operation must not create gen_ai.operation.name")
				original, exists := attrs.Get(tt.sourceKey)
				require.True(t, exists, "unmapped source kind must be preserved")
				assert.Equal(t, tt.kind, original.Str())
			} else {
				require.True(t, ok)
				assert.Equal(t, tt.operationName, gotOperation.Str())
				_, exists := attrs.Get(tt.sourceKey)
				assert.False(t, exists, "mapped source kind should be removed")
			}

			if tt.source == SourceOpenLLMetry {
				gotAgent, hasAgent := attrs.Get("gen_ai.agent.name")
				assert.Equal(t, tt.agentName, hasAgent)
				if hasAgent {
					assert.Equal(t, "step-name", gotAgent.Str())
					_, exists := attrs.Get("traceloop.entity.name")
					assert.False(t, exists)
				} else {
					original, exists := attrs.Get("traceloop.entity.name")
					require.True(t, exists)
					assert.Equal(t, "step-name", original.Str())
				}
			}
		})
	}
}

