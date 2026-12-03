package leql

import (
	"context"
	"strings"
	"testing"
)

func TestPublicQueryAPIsRejectInvalidUTF8(t *testing.T) {
	for _, query := range []string{
		"where(key\xffword)",
		"where(status='bad\xffvalue')",
		"where(status=bad\xffvalue)",
		"where(sta\xfftus='value')",
		"from(source='bad\xff') where(status=200)",
		"where(status=200) groupby(sta\xfftus)",
	} {
		t.Run(query, func(t *testing.T) {
			result := ExtractConditions(query)
			if result == nil || len(result.Errors) == 0 || !result.ExpressionIncomplete || len(result.Conditions) != 0 || result.Expression != nil {
				t.Fatalf("ExtractConditions published malformed UTF-8: %#v", result)
			}

			semantic := AnalyzeQuery(query)
			if semantic == nil || len(semantic.Errors) == 0 || !semantic.ExpressionIncomplete || len(semantic.Conditions) != 0 || semantic.Expression != nil {
				t.Fatalf("AnalyzeQuery published malformed UTF-8: %#v", semantic)
			}
			contextResult := ExtractConditionsContext(context.Background(), query)
			if len(contextResult.Errors) == 0 || !contextResult.ExpressionIncomplete || len(contextResult.Conditions) != 0 || contextResult.Expression != nil {
				t.Fatalf("ExtractConditionsContext published malformed UTF-8: %#v", contextResult)
			}
			contextSemantic := AnalyzeQueryContext(context.Background(), query)
			if len(contextSemantic.Errors) == 0 || !contextSemantic.ExpressionIncomplete || len(contextSemantic.Conditions) != 0 || contextSemantic.Expression != nil {
				t.Fatalf("AnalyzeQueryContext published malformed UTF-8: %#v", contextSemantic)
			}

			options := Options{KnownFields: []string{"status"}}
			withOptions := ExtractConditionsWithOptions(query, options)
			if len(withOptions.Errors) == 0 || !withOptions.ExpressionIncomplete || len(withOptions.Conditions) != 0 || withOptions.Expression != nil {
				t.Fatalf("ExtractConditionsWithOptions published malformed UTF-8: %#v", withOptions)
			}
			contextOptions := ExtractConditionsContextWithOptions(context.Background(), query, options)
			if len(contextOptions.Errors) == 0 || !contextOptions.ExpressionIncomplete || len(contextOptions.Conditions) != 0 || contextOptions.Expression != nil {
				t.Fatalf("ExtractConditionsContextWithOptions published malformed UTF-8: %#v", contextOptions)
			}
			semanticOptions := AnalyzeQueryWithOptions(query, options)
			if len(semanticOptions.Errors) == 0 || !semanticOptions.ExpressionIncomplete || len(semanticOptions.Conditions) != 0 || semanticOptions.Expression != nil {
				t.Fatalf("AnalyzeQueryWithOptions published malformed UTF-8: %#v", semanticOptions)
			}
			contextSemanticOptions := AnalyzeQueryContextWithOptions(context.Background(), query, options)
			if len(contextSemanticOptions.Errors) == 0 || !contextSemanticOptions.ExpressionIncomplete || len(contextSemanticOptions.Conditions) != 0 || contextSemanticOptions.Expression != nil {
				t.Fatalf("AnalyzeQueryContextWithOptions published malformed UTF-8: %#v", contextSemanticOptions)
			}
		})
	}
}

func TestInvalidUTF8PreservesCancellationAndInputLimitPrecedence(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	result := ExtractConditionsContext(ctx, "where(status='\xff')")
	if len(result.Errors) == 0 || len(result.Conditions) != 0 || !strings.Contains(result.Errors[0], "context canceled") {
		t.Fatalf("cancellation did not take precedence: %#v", result)
	}
	semantic := AnalyzeQueryContext(ctx, "where(status='\xff')")
	if len(semantic.Errors) == 0 || len(semantic.Conditions) != 0 || semantic.Expression != nil || !strings.Contains(semantic.Errors[0], "context canceled") {
		t.Fatalf("semantic cancellation did not take precedence: %#v", semantic)
	}

	tooLarge := strings.Repeat("x", 128<<10+1) + "\xff"
	result = ExtractConditions(tooLarge)
	if len(result.Errors) == 0 || len(result.Conditions) != 0 || !strings.Contains(result.Errors[0], "input bytes") {
		t.Fatalf("input limit did not take precedence: %#v", result)
	}
}

func TestValidReplacementRuneRemainsValid(t *testing.T) {
	for _, query := range []string{"where(status='�')", "where(keyword='�')"} {
		result := AnalyzeQuery(query)
		if result == nil || len(result.Errors) != 0 || result.ExpressionIncomplete || len(result.Conditions) == 0 || result.Expression == nil {
			t.Fatalf("valid U+FFFD was rejected: %#v", result)
		}
	}
}

func TestKnownFieldOptionsRejectInvalidUTF8(t *testing.T) {
	result := ExtractConditionsWithOptions(`where(status='ok')`, Options{KnownFields: []string{"sta\xfftus"}})
	if result == nil || len(result.Errors) == 0 || !result.ExpressionIncomplete || len(result.Conditions) != 0 || result.Expression != nil {
		t.Fatalf("invalid known-field option was normalized or published: %#v", result)
	}
	semantic := AnalyzeQueryWithOptions(`where(status='ok')`, Options{KnownFields: []string{"sta\xfftus"}})
	if semantic == nil || len(semantic.Errors) == 0 || !semantic.ExpressionIncomplete || len(semantic.Conditions) != 0 || semantic.Expression != nil {
		t.Fatalf("invalid known-field option reached semantic output: %#v", semantic)
	}
}
