package sluggable

import (
	"context"
	"errors"
	"testing"
)

func TestSlugify(t *testing.T) {
	tests := []struct {
		name  string
		input string
		opts  []Option
		want  string
	}{
		{
			name:  "basic branch name",
			input: "Garasi Purwokerto Selatan",
			want:  "garasi-purwokerto-selatan",
		},
		{
			name:  "strips punctuation and collapses separators",
			input: "  RentGo -- Cabang #1 (Jawa Tengah)!  ",
			want:  "rentgo-cabang-1-jawa-tengah",
		},
		{
			name:  "folds diacritics",
			input: "Café & Résumé Garage",
			want:  "cafe-resume-garage",
		},
		{
			name:  "custom separator",
			input: "Purwokerto Utara 02",
			opts:  []Option{WithSeparator('_')},
			want:  "purwokerto_utara_02",
		},
		{
			name:  "max length trims trailing separator",
			input: "garasi purwokerto selatan",
			opts:  []Option{WithMaxLength(17)},
			want:  "garasi-purwokerto",
		},
		{
			name:  "fallback used when input has no alphanumeric characters",
			input: "!!! --- ???",
			opts:  []Option{WithFallback("garage")},
			want:  "garage",
		},
		{
			name:  "empty when no alphanumeric characters and no fallback",
			input: "!!!",
			want:  "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Slugify(tt.input, tt.opts...)
			if got != tt.want {
				t.Errorf("Slugify(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestUnique(t *testing.T) {
	t.Run("returns base slug when available", func(t *testing.T) {
		got, err := Unique(context.Background(), "Garasi Cilacap", func(ctx context.Context, candidate string) (bool, error) {
			return false, nil
		})
		if err != nil {
			t.Fatalf("Unique() error = %v", err)
		}
		if got != "garasi-cilacap" {
			t.Errorf("Unique() = %q, want %q", got, "garasi-cilacap")
		}
	})

	t.Run("increments suffix on collision", func(t *testing.T) {
		existing := map[string]bool{
			"garasi-cilacap":   true,
			"garasi-cilacap-2": true,
		}

		got, err := Unique(context.Background(), "Garasi Cilacap", func(ctx context.Context, candidate string) (bool, error) {
			return existing[candidate], nil
		})
		if err != nil {
			t.Fatalf("Unique() error = %v", err)
		}
		if got != "garasi-cilacap-3" {
			t.Errorf("Unique() = %q, want %q", got, "garasi-cilacap-3")
		}
	})

	t.Run("respects max length when appending suffix", func(t *testing.T) {
		existing := map[string]bool{
			"garasi-cilacap": true,
		}

		got, err := Unique(context.Background(), "Garasi Cilacap", func(ctx context.Context, candidate string) (bool, error) {
			return existing[candidate], nil
		}, WithMaxLength(14))
		if err != nil {
			t.Fatalf("Unique() error = %v", err)
		}
		if len([]rune(got)) > 14 {
			t.Errorf("Unique() length = %d, want <= 14 (%q)", len([]rune(got)), got)
		}
		if got != "garasi-cilac-2" {
			t.Errorf("Unique() = %q, want %q", got, "garasi-cilac-2")
		}
	})

	t.Run("errors on empty slug", func(t *testing.T) {
		_, err := Unique(context.Background(), "###", func(ctx context.Context, candidate string) (bool, error) {
			return false, nil
		})
		if !errors.Is(err, ErrEmptySlug) {
			t.Errorf("Unique() error = %v, want ErrEmptySlug", err)
		}
	})

	t.Run("propagates checker error", func(t *testing.T) {
		sentinel := errors.New("db unavailable")
		_, err := Unique(context.Background(), "Garasi Banyumas", func(ctx context.Context, candidate string) (bool, error) {
			return false, sentinel
		})
		if !errors.Is(err, sentinel) {
			t.Errorf("Unique() error = %v, want %v", err, sentinel)
		}
	})
}

func TestIsValidIdentifier(t *testing.T) {
	if !isValidIdentifier("code") {
		t.Error("expected 'code' to be valid")
	}
	if !isValidIdentifier("garage_code_1") {
		t.Error("expected 'garage_code_1' to be valid")
	}
	for _, bad := range []string{"", "code; DROP TABLE garages", "code name", "garages.code"} {
		if isValidIdentifier(bad) {
			t.Errorf("expected %q to be invalid", bad)
		}
	}
}
