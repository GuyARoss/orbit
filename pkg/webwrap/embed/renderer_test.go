// Copyright (c) 2021 Guy A. Ross
// This source code is licensed under the GNU GPLv3 found in the
// license file in the root directory of this source tree.

package webwrap

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestHydrationIncludesPageStyles(t *testing.T) {
	previous := bundleDir
	bundleDir = t.TempDir()
	t.Cleanup(func() { bundleDir = previous })
	for key, css := range map[string]string{
		"first":  ".first { color: red }",
		"second": `.second::before { content: "</STYLE>" }`,
	} {
		if err := os.WriteFile(filepath.Join(bundleDir, key+".css"), []byte(css), 0644); err != nil {
			t.Fatal(err)
		}
	}
	ctx, doc := context.Background(), &htmlDoc{}
	for _, key := range []string{"first", "second", "unstyled"} {
		doc, ctx = reactHydrate(ctx, key, []byte("{}"), doc)
	}
	head := strings.Join(doc.Head, "")
	if strings.Count(head, "<style>") != 2 || strings.Count(strings.ToLower(head), "</style>") != 2 ||
		!strings.Contains(head, ".first { color: red }") || !strings.Contains(head, `.second::before { content: "<\/STYLE>" }`) {
		t.Fatalf("missing, duplicated or unsafe inline styles: %s", head)
	}
}

// These functions are also copied into generated packages. Exercise them
// together to check that they agree on manifest and script ordering.
func TestMixedRenderers(t *testing.T) {
	ctx := context.Background()
	doc := &htmlDoc{}
	props := []byte(`{"name":"Orbit"}`)
	doc, ctx = javascript(ctx, "first", props, doc)
	doc, ctx = reactCSR(ctx, "second", props, doc)
	// Without a Node process hydration should still emit a usable client entry.
	doc, _ = reactHydrate(ctx, "third", props, doc)
	if len(doc.Head) != 1 || !strings.Contains(doc.Head[0], string(props)) {
		t.Fatalf("expected a single props manifest, got %v", doc.Head)
	}
	body := strings.Join(doc.Body, "")
	for _, key := range []string{"first", "second", "third"} {
		script := strings.Index(body, "/p/"+key+".js")
		if script == -1 {
			t.Fatalf("missing %s script in %s", key, body)
		}
		if key != "first" {
			if frame := strings.Index(body, key+"_react_frame"); frame == -1 || frame > script {
				t.Fatalf("expected %s mount point before script in %s", key, body)
			}
		}
	}
}
