package seed

import (
	"io/fs"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var snakeCase = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

// Every template must load and have unique snake_case keys, at most one fallback item per category and at
// least one fallback item overall (where unassignable costs go).
func TestTemplates(t *testing.T) {
	files, err := fs.Glob(templates, "templates/*.yaml")
	require.NoError(t, err)
	require.NotEmpty(t, files)

	for _, file := range files {
		name := strings.TrimSuffix(strings.TrimPrefix(file, "templates/"), ".yaml")

		t.Run(name, func(t *testing.T) {
			categories, err := Load(name)
			require.NoError(t, err)
			require.NotEmpty(t, categories)

			keys := map[string]bool{}
			totalFallbacks := 0

			for _, category := range categories {
				assert.NotEmpty(t, category.Name)

				fallbacks := 0

				for _, item := range category.Items {
					assert.Regexp(t, snakeCase, item.Key)
					assert.NotEmpty(t, item.Name, item.Key)
					assert.False(t, keys[item.Key], "duplicate key %s", item.Key)

					keys[item.Key] = true

					if item.IsFallback {
						fallbacks++
					}
				}

				assert.LessOrEqual(t, fallbacks, 1, "category %s has more than one fallback item", category.Name)

				totalFallbacks += fallbacks
			}

			assert.Positive(t, totalFallbacks, "template needs at least one fallback item")
			assert.True(t, keys["payment_fees"], "importers book fees on the payment_fees budget item")
		})
	}
}

func TestLoadUnknownTemplate(t *testing.T) {
	_, err := Load("evoke-2099")
	assert.ErrorIs(t, err, ErrUnknownTemplate)
}
