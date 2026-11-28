package sluggable

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

var (
	// ErrEmptySlug is returned when the input produces an empty slug and no fallback is configured.
	ErrEmptySlug = errors.New("sluggable: empty slug generated from input")
	// ErrNilExistsFunc is returned when Unique is called without an existence check function.
	ErrNilExistsFunc = errors.New("sluggable: exists function must not be nil")
)

type config struct {
	separator rune
	maxLength int
	fallback  string
}

func defaultConfig() config {
	return config{
		separator: '-',
	}
}

// Option customizes slug generation behavior.
type Option func(*config)

// WithSeparator sets the word separator rune (defaults to '-').
func WithSeparator(sep rune) Option {
	return func(c *config) {
		if sep != 0 && !unicode.IsSpace(sep) {
			c.separator = sep
		}
	}
}

// WithMaxLength caps the maximum rune length of the generated slug (0 means unlimited).
func WithMaxLength(maxLen int) Option {
	return func(c *config) {
		if maxLen > 0 {
			c.maxLength = maxLen
		}
	}
}

// WithFallback sets a fallback input string used when the primary input produces an empty slug.
func WithFallback(fallback string) Option {
	return func(c *config) {
		c.fallback = fallback
	}
}

// Slugify converts an arbitrary string into a URL- and code-safe slug.
func Slugify(input string, opts ...Option) string {
	cfg := defaultConfig()
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}

	slug := buildSlug(input, cfg.separator)
	if slug == "" && cfg.fallback != "" {
		slug = buildSlug(cfg.fallback, cfg.separator)
	}

	if cfg.maxLength > 0 {
		slug = truncateRunes(slug, cfg.maxLength, cfg.separator)
	}

	return slug
}

// ExistsFunc reports whether a candidate slug is already taken.
type ExistsFunc func(ctx context.Context, candidate string) (bool, error)

// Unique generates a slug from source and appends numeric suffixes (-2, -3, ...)
// until exists reports that the candidate is available.
func Unique(ctx context.Context, source string, exists ExistsFunc, opts ...Option) (string, error) {
	if exists == nil {
		return "", ErrNilExistsFunc
	}

	cfg := defaultConfig()
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}

	base := Slugify(source, opts...)
	if base == "" {
		return "", ErrEmptySlug
	}

	if err := ctx.Err(); err != nil {
		return "", err
	}

	taken, err := exists(ctx, base)
	if err != nil {
		return "", fmt.Errorf("check slug %q: %w", base, err)
	}
	if !taken {
		return base, nil
	}

	for suffixNum := 2; ; suffixNum++ {
		if err := ctx.Err(); err != nil {
			return "", err
		}

		suffix := string(cfg.separator) + strconv.Itoa(suffixNum)
		candidate := appendSuffixWithLimit(base, suffix, cfg.maxLength, cfg.separator)

		taken, err := exists(ctx, candidate)
		if err != nil {
			return "", fmt.Errorf("check slug %q: %w", candidate, err)
		}
		if !taken {
			return candidate, nil
		}
	}
}

func buildSlug(input string, sep rune) string {
	normalized := norm.NFKD.String(input)

	var b strings.Builder
	b.Grow(len(normalized))

	pendingSep := false
	for _, r := range normalized {
		if unicode.Is(unicode.Mn, r) {
			continue
		}

		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			if pendingSep && b.Len() > 0 {
				b.WriteRune(sep)
			}
			b.WriteRune(unicode.ToLower(r))
			pendingSep = false
			continue
		}

		if b.Len() > 0 {
			pendingSep = true
		}
	}

	return b.String()
}

func appendSuffixWithLimit(base, suffix string, maxLength int, sep rune) string {
	if maxLength <= 0 {
		return base + suffix
	}

	suffixRunes := len([]rune(suffix))
	if suffixRunes >= maxLength {
		return truncateRunes(strings.TrimLeft(suffix, string(sep)), maxLength, sep)
	}

	trimmedBase := truncateRunes(base, maxLength-suffixRunes, sep)
	if trimmedBase == "" {
		return strings.TrimLeft(suffix, string(sep))
	}
	return trimmedBase + suffix
}

func truncateRunes(s string, maxLength int, sep rune) string {
	if maxLength <= 0 {
		return s
	}

	runes := []rune(s)
	if len(runes) <= maxLength {
		return s
	}

	truncated := strings.TrimRight(string(runes[:maxLength]), string(sep))
	return truncated
}
