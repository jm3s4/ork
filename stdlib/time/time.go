// Package time provides time-related blocks for ork.
package time

import (
	"context"
	"fmt"
	gotime "time"

	"github.com/ju4n97/ork/runtime"
)

// Register registers time blocks with the runtime registry.
func Register(reg *runtime.Registry, clock func() gotime.Time) {
	if clock == nil {
		clock = gotime.Now
	}

	reg.Register("time.now", func(_ context.Context, block any, env *runtime.Env) error {
		cfg, ok := block.(*NowConfig)
		if !ok {
			return fmt.Errorf("time.now: invalid config")
		}
		env.Vars.Set(cfg.Prefix+".value", clock().Format(cfg.Format))
		return nil
	})
}

// NowConfig is the compiled config for time.now.
type NowConfig struct {
	Prefix string
	Format string
}
