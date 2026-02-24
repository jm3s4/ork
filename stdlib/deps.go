package stdlib

import (
	gohttp "net/http"
	gotime "time"

	"github.com/ju4n97/ork/stdlib/llm"
)

// Deps holds optional dependencies for stdlib blocks.
// All fields are optional. Blocks that require a nil dependency will
// return an error at runtime; not at registration time.
type Deps struct {
	LLM   llm.LLM
	HTTP  *gohttp.Client
	Clock func() gotime.Time
}
