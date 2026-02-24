package stdlib

import (
	"github.com/ju4n97/ork/runtime"
	"github.com/ju4n97/ork/stdlib/extract"
	orkhttp "github.com/ju4n97/ork/stdlib/http"
	"github.com/ju4n97/ork/stdlib/llm"
	"github.com/ju4n97/ork/stdlib/message"
	orktime "github.com/ju4n97/ork/stdlib/time"
)

// Register registers all standard library blocks with the registry.
func Register(reg *runtime.Registry, deps Deps) {
	llm.Register(reg, deps.LLM)
	message.Register(reg, deps.LLM)
	extract.Register(reg, deps.LLM)
	orkhttp.Register(reg, deps.HTTP)
	orktime.Register(reg, deps.Clock)
}
