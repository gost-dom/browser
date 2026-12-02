# React Example with Gost-DOM

This example demonstrates how to render and test a React application using [Gost-DOM](https://github.com/gost-dom/browser).

## `index.html`

Serve `index.html` from your Go `http.Handler` and open it with `browser.New()`:

```go
package react_test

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

func TestReactApp(t *testing.T) {
	b := browser.New(browser.WithHandler(http.FileServer(http.FS(assets))))
	win, err := b.Open("http://localhost/index.html")
	require.NoError(t, err)

	heading := win.Document().QuerySelector("h1")
	require.NotNil(t, heading)
	assert.Equal(t, "Hello from React", heading.TextContent())
}
```
