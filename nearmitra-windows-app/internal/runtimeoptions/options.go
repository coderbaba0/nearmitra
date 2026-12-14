package runtimeoptions

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"

	"nearmitra-windows-app/internal/extensions"
	"nearmitra-windows-app/internal/runtimeapi"
)

type Options struct {
	Headless  bool
	Command   string
	Selection *extensions.ExternalSelection
}

var ErrOptions = errors.New("use --headless alone (optional local extension profiles), or --runtime-command status|read_cached|read_selected|revoke_selected|shutdown; selected operations require --selection with the base64url selection returned by status; do not combine runtime commands with other startup options")

// Parse only the opt-in runtime namespace; no file, setting, IPC or provider is
// touched. A command never implicitly starts a host or retries an operation.
func ParseRuntime(args []string) (Options, error) {
	var options Options
	var selectionText string
	seen := make(map[string]bool)
	for i := 0; i < len(args); i++ {
		parts := strings.SplitN(args[i], "=", 2)
		name := parts[0]
		namespace := strings.TrimLeft(name, "-")
		reserved := strings.HasPrefix(name, "-") && (strings.HasPrefix(namespace, "headless") || strings.HasPrefix(namespace, "runtime") || strings.HasPrefix(namespace, "selection"))
		if !reserved {
			continue
		}
		if seen[name] {
			return options, ErrOptions
		}
		seen[name] = true
		switch name {
		case "--headless":
			if len(parts) != 1 {
				return options, ErrOptions
			}
			options.Headless = true
		case "--runtime-command", "--selection":
			value := ""
			if len(parts) == 2 {
				value = parts[1]
			} else if i+1 < len(args) {
				i++
				value = args[i]
			}
			if value == "" || strings.HasPrefix(value, "-") || len(value) > 6000 {
				return options, ErrOptions
			}
			if name == "--runtime-command" {
				options.Command = value
			} else {
				selectionText = value
			}
		default:
			return options, ErrOptions
		}
	}
	if !options.Headless && options.Command == "" && selectionText == "" {
		return options, nil
	}
	if options.Headless && (options.Command != "" || selectionText != "") {
		return options, ErrOptions
	}
	if !options.Headless && (!runtimeapi.SupportedOperation(options.Command) || options.Command == "detach") {
		return options, ErrOptions
	}
	if selectionText != "" {
		data, err := base64.RawURLEncoding.Strict().DecodeString(selectionText)
		if err != nil || len(data) > runtimeapi.RequestLimit {
			return options, ErrOptions
		}
		// Use the same strict wire validator, including nested duplicate keys.
		request := []byte(`{"version":1,"request_id":"` + strings.Repeat("0", 64) + `","operation":"` + options.Command + `","selection":` + string(data) + `}`)
		parsed, err := runtimeapi.DecodeRequest(request)
		if err != nil {
			return options, ErrOptions
		}
		options.Selection = parsed.Selection
	}
	needs := options.Command == "read_selected" || options.Command == "revoke_selected"
	if needs != (options.Selection != nil) {
		return options, ErrOptions
	}
	// Explicit modes do not silently ignore another namespace's startup flags.
	for i := 0; i < len(args); i++ {
		name := strings.SplitN(args[i], "=", 2)[0]
		switch name {
		case "--headless":
		case "--runtime-command", "--selection":
			if !strings.Contains(args[i], "=") {
				i++
			}
		case "--external-http-profile", "-external-http-profile", "--external-composite-profile", "-external-composite-profile":
			if !options.Headless {
				return options, ErrOptions
			}
			if !strings.Contains(args[i], "=") {
				i++
			}
		default:
			return options, ErrOptions
		}
	}
	return options, nil
}

func SelectionArgument(selection *extensions.ExternalSelection) string {
	data, _ := json.Marshal(selection)
	return base64.RawURLEncoding.EncodeToString(data)
}
