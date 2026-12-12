package server

// A model's default thinking level (think-default hook): the model's config
// (`xollama tweak model --think-default`) or its `think_default` parameter
// (the publisher's, in the params layer) replaces the renderer's default.
// A request that names no level, or sends true, gets it. A request that
// names a level the renderer serves, or false, keeps its own. Without either
// setting nothing here changes a thing, so upstream's resolution stands.

import (
	"errors"
	"fmt"
	"log/slog"
	"sync"

	"github.com/ollama/ollama/api"
	"github.com/ollama/ollama/model/renderers"
	"github.com/ollama/ollama/types/model"
	"github.com/ollama/ollama/types/xollama"
)

const thinkDefaultParam = "think_default"

// thinkDefaultError is a think_default the create refuses: a 400.
type thinkDefaultError struct{ error }

func isBadThinkDefault(err error) bool {
	var e thinkDefaultError
	return errors.As(err, &e)
}

// modelThinkDefault is the level the model states, and where it says so.
func modelThinkDefault(m *Model) (any, string) {
	if m == nil {
		return nil, ""
	}
	if m.Xollama != nil {
		if v, ok, err := xollama.ParseThinkDefault(m.Xollama.ThinkDefault); err == nil && ok {
			return v, "config"
		}
	}
	if raw, ok := m.Options[thinkDefaultParam]; ok && raw != nil {
		if v, ok, err := xollama.ParseThinkDefault(fmt.Sprint(raw)); err == nil && ok {
			return v, "parameter"
		}
	}
	return nil, ""
}

// thinkDefaultFits says whether the contract takes v as its default. true
// on a contract with levels and no true keeps the renderer's level: true
// asks for thinking, and the renderer's default is a level that thinks.
func thinkDefaultFits(t *model.Thinking, v any) (fits, keep bool) {
	if t.Supports(v) {
		return true, false
	}
	if v == true && t.Default != false {
		return false, true
	}
	return false, false
}

var thinkDefaultWarned sync.Map

// withThinkDefault applies the model's level to its thinking contract. A
// level the contract lacks is said at Warn, once per model and value, and the
// renderer's default stands.
func withThinkDefault(m *Model, t *model.Thinking) *model.Thinking {
	v, source := modelThinkDefault(m)
	if v == nil || !t.Valid() {
		return t
	}
	fits, keep := thinkDefaultFits(t, v)
	if keep {
		return t
	}
	if !fits {
		key := fmt.Sprintf("%s\x00%v", m.Digest, v)
		if _, seen := thinkDefaultWarned.LoadOrStore(key, true); !seen {
			slog.Warn("think_default: the model's level is not one its renderer serves; the renderer's default stands",
				"model", m.ShortName, "think_default", v, "from", source, "levels", t.Values, "default", t.Default)
		}
		return t
	}
	t.Default = v
	return t
}

// thinkTrueAsDefault turns a request's think true into the model's own level.
// Upstream sends true on, and a renderer with levels reads it as medium
// (ThinkValue.String); a model that states its level means that level.
func thinkTrueAsDefault(m *Model, requested, resolved *api.ThinkValue, thinking *model.Thinking) *api.ThinkValue {
	if requested == nil || requested.Value != true || resolved == nil || resolved.Value != true || !thinking.Valid() {
		return resolved
	}
	if v, _ := modelThinkDefault(m); v == nil {
		return resolved
	}
	if level, ok := thinking.Default.(string); ok && level != "" {
		return &api.ThinkValue{Value: level}
	}
	return resolved
}

// checkThinkDefault refuses, at create, a think_default the model's renderer
// does not serve, from the Modelfile's parameters or the model's config. A
// model with no renderer is checked when it loads (withThinkDefault).
func checkThinkDefault(config *model.ConfigV2, params map[string]any, x *xollama.Config) error {
	var stated []struct {
		v    any
		from string
	}
	if raw, ok := params[thinkDefaultParam]; ok && raw != nil {
		v, ok, err := xollama.ParseThinkDefault(fmt.Sprint(raw))
		if err != nil {
			return thinkDefaultError{err}
		}
		if ok {
			stated = append(stated, struct {
				v    any
				from string
			}{v, "PARAMETER think_default"})
		}
	}
	if x != nil && x.ThinkDefault != "" {
		v, _, err := xollama.ParseThinkDefault(x.ThinkDefault)
		if err != nil {
			return thinkDefaultError{err}
		}
		stated = append(stated, struct {
			v    any
			from string
		}{v, "the model's think_default setting"})
	}
	if len(stated) == 0 || config == nil || config.Renderer == "" {
		return nil
	}
	t := renderers.ThinkingForRenderer(config.Renderer)
	if !t.Valid() {
		return nil
	}
	for _, s := range stated {
		if fits, keep := thinkDefaultFits(t, s.v); !fits && !keep {
			return thinkDefaultError{fmt.Errorf("%s %v is not a thinking level renderer %s serves; it serves %v", s.from, s.v, config.Renderer, t.Values)}
		}
	}
	return nil
}
