package component

import (
	"bytes"
	"context"
	"io"

	"github.com/a-h/templ"
)

// StatusIndicatorComponent uses the label, then the children, as its content.
// A dot with no rendered content is decorative.
func StatusIndicatorComponent(props StatusIndicatorProps) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		if props.Label != "" {
			return statusIndicator(props, nil).Render(ctx, w)
		}

		var buf bytes.Buffer
		children := templ.GetChildren(ctx)
		ctx = templ.ClearChildren(ctx)
		if err := children.Render(ctx, &buf); err != nil {
			return err
		}
		var content templ.Component
		if buf.Len() != 0 {
			content = templ.ComponentFunc(func(_ context.Context, w io.Writer) error {
				_, err := buf.WriteTo(w)
				return err
			})
		}
		return statusIndicator(props, content).Render(ctx, w)
	})
}
