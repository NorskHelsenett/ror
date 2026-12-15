package stringhelper_test

import (
	"testing"

	"github.com/NorskHelsenett/ror/pkg/helpers/optional"
	"github.com/NorskHelsenett/ror/pkg/helpers/stringhelper"
)

func TestCompareOptionalLabels(t *testing.T) {
	tests := []struct {
		search map[string]string
		labels optional.Map[string, string]
		name   string
		want   bool
	}{
		{
			name:   "every searched key matches",
			search: map[string]string{"team": "infra", "env": "dev"},
			labels: optional.NewMap(map[string]string{"team": "infra", "env": "dev", "extra": "x"}),
			want:   true,
		},
		{
			name:   "a searched key differs",
			search: map[string]string{"team": "infra"},
			labels: optional.NewMap(map[string]string{"team": "platform"}),
			want:   false,
		},
		{
			name:   "a searched key is missing",
			search: map[string]string{"team": "infra"},
			labels: optional.NewMap(map[string]string{"env": "dev"}),
			want:   false,
		},
		{
			name:   "a key marked for deletion does not match an empty value search",
			search: map[string]string{"team": ""},
			labels: mustDelete("team"),
			want:   false,
		},
		{
			name:   "an empty search matches",
			search: map[string]string{},
			labels: optional.NewMap(map[string]string{"team": "infra"}),
			want:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := stringhelper.CompareOptionalLabels(tt.search, tt.labels); got != tt.want {
				t.Errorf("CompareOptionalLabels(%v, %v) = %v, want %v", tt.search, tt.labels, got, tt.want)
			}
		})
	}
}

func mustDelete(key string) optional.Map[string, string] {
	labels := optional.Map[string, string]{}
	labels.Delete(key)
	return labels
}
