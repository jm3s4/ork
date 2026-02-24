// Package http provides HTTP request blocks for ork.
package http

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/ju4n97/ork/runtime"
)

// Register registers HTTP blocks with the runtime registry.
func Register(reg *runtime.Registry, client *http.Client) {
	if client == nil {
		client = &http.Client{Timeout: 30 * time.Second}
	}

	exec := func(ctx context.Context, block any, env *runtime.Env) error {
		return execRequest(ctx, block.(*RequestConfig), env, client)
	}

	reg.Register("http.GET", exec)
	reg.Register("http.POST", exec)
	reg.Register("http.PUT", exec)
	reg.Register("http.PATCH", exec)
	reg.Register("http.DELETE", exec)
}

// RequestConfig is the compiled config for http.* blocks.
// This type is owned by this package and opaque to the runtime.
type RequestConfig struct {
	Method    string
	Name      string
	URL       string
	TimeoutMs int
	Headers   map[string]string
	Body      string
}

func execRequest(ctx context.Context, cfg *RequestConfig, env *runtime.Env, client *http.Client) error {
	if err := env.Budget.CheckHTTPCall(); err != nil {
		return err
	}

	url := env.Vars.Interpolate(cfg.URL)
	body := env.Vars.Interpolate(cfg.Body)

	if cfg.TimeoutMs > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, time.Duration(cfg.TimeoutMs)*time.Millisecond)
		defer cancel()
	}

	req, err := http.NewRequestWithContext(ctx, cfg.Method, url, strings.NewReader(body))
	if err != nil {
		setError(env.Vars, cfg.Name, err.Error())
		return nil // errors are values
	}

	for k, v := range cfg.Headers {
		req.Header.Set(k, env.Vars.Interpolate(v))
	}

	resp, err := client.Do(req)
	if err != nil {
		setError(env.Vars, cfg.Name, err.Error())
		return nil
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		setError(env.Vars, cfg.Name, err.Error())
		return nil
	}

	bodyStr := env.Budget.ClampVarValue(string(respBody))
	env.Vars.Set(cfg.Name+".body", bodyStr)
	env.Vars.Set(cfg.Name+".status_code", fmt.Sprintf("%d", resp.StatusCode))

	if err := env.Budget.CheckTotalVarBytes(env.Vars); err != nil {
		return err
	}

	switch {
	case resp.StatusCode >= 200 && resp.StatusCode < 300:
		if bodyStr == "" || bodyStr == "[]" || bodyStr == "{}" || bodyStr == "null" {
			env.Vars.Set(cfg.Name+".status", "empty")
		} else {
			env.Vars.Set(cfg.Name+".status", "success")
		}
	default:
		env.Vars.Set(cfg.Name+".status", "error")
		env.Vars.Set(cfg.Name+".error", fmt.Sprintf("HTTP %d", resp.StatusCode))
	}

	return nil
}

func setError(vars *runtime.Vars, name, msg string) {
	vars.Set(name+".body", "")
	vars.Set(name+".status", "error")
	vars.Set(name+".status_code", "0")
	vars.Set(name+".error", msg)
}
