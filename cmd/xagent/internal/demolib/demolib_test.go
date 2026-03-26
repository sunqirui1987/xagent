package demolib

import "testing"

func TestNormalizeOpenAIBase(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		in   string
		want string
	}{
		{name: "default", in: "", want: defaultOpenAIBase},
		{name: "trim spaces", in: " https://example.com ", want: "https://example.com/v1/"},
		{name: "already v1", in: "https://example.com/v1", want: "https://example.com/v1/"},
		{name: "already v1 slash", in: "https://example.com/v1/", want: "https://example.com/v1/"},
		{name: "nested path", in: "https://example.com/openai", want: "https://example.com/openai/v1/"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := normalizeOpenAIBase(tt.in); got != tt.want {
				t.Fatalf("got %q want %q", got, tt.want)
			}
		})
	}
}
