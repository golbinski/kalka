// Package resolve keeps what plugins said about references and issues: it
// asks them in the background, for the reader only, and never waits.
package resolve

import (
	"context"

	"github.com/golbinski/kalka/internal/plugin"
)

// Plugins runs the installed plugins (spec 10); *plugin.Host implements
// it. kalka asks a plugin only for what Capabilities declares.
type Plugins interface {
	Find(scheme string) (string, error)
	Installed() []string
	Capabilities(ctx context.Context, scheme string) (*plugin.Description, error)
	Resolve(ctx context.Context, scheme string, frontmatter map[string]any, refs []plugin.Ref) []plugin.Result
	IssueMeta(ctx context.Context, scheme string, issues []string) ([]plugin.IssueMeta, error)
	Export(ctx context.Context, scheme string, req plugin.ExportRequest) (*plugin.ExportResult, error)
	// Forget drops what is cached about the scheme's plugin.
	Forget(scheme string)
}
