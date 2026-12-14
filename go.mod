module nearmitra-windows-app

go 1.25.0

replace github.com/modelcontextprotocol/go-sdk => ./third_party/mcp-go-sdk

require (
	github.com/Microsoft/go-winio v0.6.2
	github.com/modelcontextprotocol/go-sdk v1.9.1
	golang.org/x/sys v0.44.0
)

require (
	github.com/google/jsonschema-go v0.4.3 // indirect
	github.com/segmentio/asm v1.1.3 // indirect
	github.com/segmentio/encoding v0.5.4 // indirect
	github.com/yosida95/uritemplate/v3 v3.0.2 // indirect
	golang.org/x/oauth2 v0.35.0 // indirect
	golang.org/x/sync v0.20.0 // indirect
	golang.org/x/time v0.15.0 // indirect
)

// Keep immutable local evidence and legacy private configuration outside package discovery.
ignore ./build
ignore ./nearmitra-windows-app
