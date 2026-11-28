package ai

import "strings"

// guardHookCommand is the fail-closed Claude Code hook shared with the
// repository settings. It resolves devzone from PATH and accepts only the
// exact protocol announcement from a current guard.
const guardHookCommand = `bash -c 'o=$(devzone ai guard claude --protocol 1); [ "$o" = "devzone-guard/1 allow" ] || { echo "devzone guard unavailable: command refused" >&2; exit 2; }'`

// guardHookEntry returns the single hook entry installed in user settings.
func guardHookEntry() map[string]any {
	return map[string]any{
		"matcher": "Bash",
		"hooks":   []any{map[string]any{"type": "command", "command": guardHookCommand}},
	}
}

// hookItems returns the command-bearing map of a flat entry or the nested hook
// items of an entry with a hooks array, so both layouts get the same upgrade.
func hookItems(entry map[string]any) []any {
	if _, ok := entry["command"].(string); ok {
		return []any{entry}
	}
	inner, _ := entry["hooks"].([]any)
	return inner
}

// isGuardCommand reports whether a command is the current fail-closed guard
// call, which must never be duplicated during installation.
func isGuardCommand(command string) bool {
	return command == guardHookCommand
}

// isOldGuardCommand reports whether a command calls the guard installed by a
// previous release, which must be replaced instead of kept side by side.
func isOldGuardCommand(command string) bool {
	return strings.Contains(command, guardScript)
}

// hasGuardHook reports whether a hook array already has the current guard call.
func hasGuardHook(hooks []any) bool {
	for _, entry := range hooks {
		doc, ok := entry.(map[string]any)
		if !ok {
			continue
		}
		for _, item := range hookItems(doc) {
			h, ok := item.(map[string]any)
			if !ok {
				continue
			}
			command, ok := h["command"].(string)
			if ok && isGuardCommand(command) {
				return true
			}
		}
	}
	return false
}

// cloneStringMap copies a settings map before one of its commands is changed.
func cloneStringMap(src map[string]any) map[string]any {
	dst := make(map[string]any, len(src))
	for key, value := range src {
		dst[key] = value
	}
	return dst
}

// upgradeGuardHooks replaces a stale guard call, removes duplicate guard calls
// and appends the current one when absent, leaving all other hooks untouched.
func upgradeGuardHooks(hooks []any) []any {
	out := make([]any, 0, len(hooks)+1)
	installed := false
	for _, entry := range hooks {
		doc, ok := entry.(map[string]any)
		if !ok {
			out = append(out, entry)
			continue
		}
		items := hookItems(doc)
		if len(items) == 0 {
			out = append(out, entry)
			continue
		}
		_, flat := doc["command"].(string)
		kept := make([]any, 0, len(items))
		for _, raw := range items {
			item, ok := raw.(map[string]any)
			if !ok {
				kept = append(kept, raw)
				continue
			}
			command, hasCommand := item["command"].(string)
			if hasCommand && (isGuardCommand(command) || isOldGuardCommand(command)) {
				if installed {
					continue
				}
				updated := cloneStringMap(item)
				updated["command"] = guardHookCommand
				kept = append(kept, updated)
				installed = true
				continue
			}
			kept = append(kept, raw)
		}
		if len(kept) == 0 {
			continue
		}
		if flat {
			out = append(out, kept[0])
			continue
		}
		updated := cloneStringMap(doc)
		updated["hooks"] = kept
		out = append(out, updated)
	}
	if !installed && !hasGuardHook(out) {
		out = append(out, guardHookEntry())
	}
	return out
}

// removeGuardHooksEntry removes current and stale guard calls from one hook
// array, keeping every other hook and item of the entries it touches.
func removeGuardHooksEntry(hooks []any) []any {
	out := make([]any, 0, len(hooks))
	for _, entry := range hooks {
		doc, ok := entry.(map[string]any)
		if !ok {
			out = append(out, entry)
			continue
		}
		items := hookItems(doc)
		if len(items) == 0 {
			out = append(out, entry)
			continue
		}
		_, flat := doc["command"].(string)
		kept := make([]any, 0, len(items))
		for _, raw := range items {
			item, ok := raw.(map[string]any)
			if !ok {
				kept = append(kept, raw)
				continue
			}
			command, hasCommand := item["command"].(string)
			if hasCommand && (isGuardCommand(command) || isOldGuardCommand(command)) {
				continue
			}
			kept = append(kept, raw)
		}
		if len(kept) == 0 {
			continue
		}
		if flat {
			out = append(out, kept[0])
			continue
		}
		updated := cloneStringMap(doc)
		updated["hooks"] = kept
		out = append(out, updated)
	}
	return out
}
