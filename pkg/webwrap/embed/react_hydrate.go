package webwrap

import (
	context "context"
	"fmt"
)

func reactHydrate(ctx context.Context, bundleKey string, data []byte, doc *htmlDoc) (*htmlDoc, context.Context) {
	// If server rendering fails, the browser still receives the client script.
	innerServerHTML, _ := renderReact(ctx, bundleKey, data)
	if style := pageStyle(bundleKey); style != "" {
		doc.Head = append(doc.Head, style)
	}

	if v := ctx.Value(OrbitManifest); v == nil {
		doc.Head = append(doc.Head, fmt.Sprintf(`<script id="orbit_manifest" type="application/json">%s</script>`, data))
		ctx = context.WithValue(ctx, OrbitManifest, true)
	}

	doc.Body = append(doc.Body, fmt.Sprintf(`<script class="orbit_bk" src="/p/%s.js%s"></script>`, bundleKey, scriptVersion[bundleKey]))
	// The mount point must precede the script that renders into it.
	frame := fmt.Sprintf(`<div id="%s_react_frame">%s</div>`, bundleKey, innerServerHTML)
	doc.Body = append([]string{frame}, doc.Body...)
	return doc, ctx
}
