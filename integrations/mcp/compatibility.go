package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"io"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// This is the four-tool v1 contract captured from the previous executable.
// It is independent of the regression golden and contains no resource state.
// Keep it explicit: dependency upgrades must not silently change our schemas.
//
//go:embed tools.v1.json
var compatibleToolSchemas string

const compatibleToolSchemaLimit = 64 << 10

type compatibleToolSchema struct {
	Name         string          `json:"name"`
	InputSchema  json.RawMessage `json:"inputSchema"`
	OutputSchema json.RawMessage `json:"outputSchema"`
}

type compatibleToolSchemaDocument struct {
	Version int                    `json:"version"`
	Tools   []compatibleToolSchema `json:"tools"`
}

// newCompatibilityServer keeps the three previously supported protocol versions.
// The SDK still owns framing, parsing, cancellation and tool validation.
func newCompatibilityServer(implementation *mcp.Implementation) *mcp.Server {
	server := mcp.NewServer(implementation, &mcp.ServerOptions{
		SupportedProtocolVersions: []string{"2025-06-18", "2025-03-26", "2024-11-05"},
	})
	server.AddReceivingMiddleware(compatibleToolsList)
	return server
}

// addCompatibleTool supplies the established schemas to the normal typed SDK
// registration. Each registration owns its decoded bytes; there is no mutable
// shared schema catalog or second resource/provider owner.
func addCompatibleTool[In, Out any](server *mcp.Server, tool *mcp.Tool, handler mcp.ToolHandlerFor[In, Out]) {
	if tool == nil {
		panic("nil NearMitra MCP tool")
	}
	schema, err := compatibleSchema(tool.Name)
	if err != nil {
		panic(err)
	}
	definition := *tool
	definition.InputSchema = schema.InputSchema
	definition.OutputSchema = schema.OutputSchema
	mcp.AddTool(server, &definition, handler)
}

func compatibleSchema(name string) (compatibleToolSchema, error) {
	if len(compatibleToolSchemas) == 0 || len(compatibleToolSchemas) > compatibleToolSchemaLimit {
		return compatibleToolSchema{}, errors.New("invalid embedded NearMitra MCP schema size")
	}
	var document compatibleToolSchemaDocument
	decoder := json.NewDecoder(strings.NewReader(compatibleToolSchemas))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&document); err != nil {
		return compatibleToolSchema{}, errors.New("invalid embedded NearMitra MCP schema contract")
	}
	if err := decoder.Decode(new(any)); err != io.EOF || document.Version != 1 || len(document.Tools) != 4 {
		return compatibleToolSchema{}, errors.New("unsupported embedded NearMitra MCP schema contract")
	}
	seen := make(map[string]bool, 4)
	var selected compatibleToolSchema
	for _, tool := range document.Tools {
		if tool.Name == "" || seen[tool.Name] || len(tool.InputSchema) == 0 || len(tool.OutputSchema) == 0 {
			return compatibleToolSchema{}, errors.New("incomplete embedded NearMitra MCP schema contract")
		}
		seen[tool.Name] = true
		if tool.Name == name {
			selected = tool
		}
	}
	if selected.Name == "" {
		return compatibleToolSchema{}, errors.New("tool is outside the NearMitra MCP v1 contract")
	}
	return selected, nil
}

// SDK 1.9 emits explicit false hints and new cache fields. Our legacy-only
// server projects tools/list through its public middleware API to preserve the
// existing wire description. It never changes requests, parsers or handlers.
func compatibleToolsList(next mcp.MethodHandler) mcp.MethodHandler {
	return func(ctx context.Context, method string, request mcp.Request) (mcp.Result, error) {
		result, err := next(ctx, method, request)
		if err != nil || method != "tools/list" {
			return result, err
		}
		listed, ok := result.(*mcp.ListToolsResult)
		if !ok || listed == nil {
			return result, nil
		}
		meta, err := compatibleMeta(listed.GetMeta())
		if err != nil {
			return nil, err
		}
		view := &compatibleToolsListResult{NextCursor: listed.NextCursor}
		view.SetMeta(meta)
		if listed.Tools != nil {
			view.Tools = make([]*compatibleToolView, len(listed.Tools))
		}
		for i, tool := range listed.Tools {
			if tool == nil {
				continue
			}
			view.Tools[i], err = compatibleToolProjection(tool)
			if err != nil {
				return nil, err
			}
		}
		return view, nil
	}
}

type compatibleToolsListResult struct {
	mcp.ResultBase
	NextCursor string                `json:"nextCursor,omitempty"`
	Tools      []*compatibleToolView `json:"tools"`
}

type compatibleToolView struct {
	mcp.Meta     `json:"_meta,omitempty"`
	Annotations  *compatibleToolAnnotations `json:"annotations,omitempty"`
	Description  string                     `json:"description,omitempty"`
	InputSchema  json.RawMessage            `json:"inputSchema"`
	Name         string                     `json:"name"`
	OutputSchema json.RawMessage            `json:"outputSchema,omitempty"`
	Title        string                     `json:"title,omitempty"`
}

type compatibleToolAnnotations struct {
	DestructiveHint *bool  `json:"destructiveHint,omitempty"`
	IdempotentHint  bool   `json:"idempotentHint,omitempty"`
	OpenWorldHint   *bool  `json:"openWorldHint,omitempty"`
	ReadOnlyHint    bool   `json:"readOnlyHint,omitempty"`
	Title           string `json:"title,omitempty"`
}

func compatibleToolProjection(tool *mcp.Tool) (*compatibleToolView, error) {
	meta, err := compatibleMeta(tool.Meta)
	if err != nil {
		return nil, err
	}
	input, err := json.Marshal(tool.InputSchema)
	if err != nil {
		return nil, errors.New("invalid NearMitra MCP input schema projection")
	}
	view := &compatibleToolView{Meta: meta, Name: tool.Name, Title: tool.Title, Description: tool.Description, InputSchema: input}
	if tool.OutputSchema != nil {
		view.OutputSchema, err = json.Marshal(tool.OutputSchema)
		if err != nil {
			return nil, errors.New("invalid NearMitra MCP output schema projection")
		}
	}
	if a := tool.Annotations; a != nil {
		view.Annotations = &compatibleToolAnnotations{IdempotentHint: a.IdempotentHint, ReadOnlyHint: a.ReadOnlyHint, Title: a.Title}
		if a.DestructiveHint != nil {
			value := *a.DestructiveHint
			view.Annotations.DestructiveHint = &value
		}
		if a.OpenWorldHint != nil {
			value := *a.OpenWorldHint
			view.Annotations.OpenWorldHint = &value
		}
	}
	return view, nil
}

func compatibleMeta(meta mcp.Meta) (mcp.Meta, error) {
	if meta == nil {
		return nil, nil
	}
	data, err := json.Marshal(meta)
	if err != nil {
		return nil, errors.New("invalid NearMitra MCP metadata projection")
	}
	var copy mcp.Meta
	decoder := json.NewDecoder(strings.NewReader(string(data)))
	decoder.UseNumber()
	if err := decoder.Decode(&copy); err != nil {
		return nil, errors.New("invalid NearMitra MCP metadata projection")
	}
	return copy, nil
}
