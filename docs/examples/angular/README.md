# Angular Example with Gost-DOM

This example demonstrates how to render and test an Angular application using [Gost-DOM](https://github.com/gost-dom/browser).

## `main_test.go`

Serve the built Angular `dist/` assets from your Go `http.Handler` and open the page with `browser.New()`:

```go
package angular_test

import (
	"embed"
	"net/http"
	"testing"

	"github.com/gost-dom/browser"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

//go:embed index.html
var assets embed.FS

func TestAngularApp(t *testing.T) {
	b := browser.New(browser.WithHandler(http.FileServer(http.FS(assets))))
	win, err := b.Open("http://localhost/index.html")
	require.NoError(t, err)

	heading := win.Document().QuerySelector("h1")
	require.NotNil(t, heading)
	assert.Equal(t, "Hello from Angular", heading.TextContent())
}
```
