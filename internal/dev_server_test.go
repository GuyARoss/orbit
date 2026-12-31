// Copyright (c) 2021 Guy A. Ross
// This source code is licensed under the GNU GPLv3 found in the
// license file in the root directory of this source tree.

// Copyright (c) 2021 Guy A. Ross
// This source code is licensed under the GNU GPLv3 found in the
// license file in the root directory of this source tree.

package internal

import (
	"context"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/GuyARoss/orbit/pkg/hotreload"
	"github.com/GuyARoss/orbit/pkg/jsparse"
	"github.com/GuyARoss/orbit/pkg/log"
)

func TestGoSource(t *testing.T) {
	for _, path := range []string{"cmd/server/main.go", "go.mod", "go.sum", "go.work", "go.work.sum", "orbitgen/orb_env.go"} {
		if !isGoSource(path) {
			t.Errorf("missed %s", path)
		}
	}
	for _, path := range []string{"main_test.go", ".temp.go", "_ignored.go", "pages/home.jsx", "style.css"} {
		if isGoSource(path) {
			t.Errorf("unexpected restart for %s", path)
		}
	}
}

type devTestLogger struct {
	log.Logger
	errors chan string
}

func (l *devTestLogger) Error(msg string) (int, error) {
	select {
	case l.errors <- msg:
	default:
	}
	return 0, nil
}

// Exercise the real watcher, compiler and generated routes without npm or
// fixed ports. The server lives outside the frontend directory.
func TestDevServerLifecycle(t *testing.T) {
	if testing.Short() {
		t.Skip("builds a Go server")
	}
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(cwd)
	t.Setenv("GOWORK", "off")
	write := func(path, body string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0644); err != nil {
			t.Fatal(err)
		}
	}
	read := func(path string) string {
		data, _ := os.ReadFile(path)
		return string(data)
	}
	write("go.mod", "module example.com/test\n\ngo 1.18\n")
	write("cmd/server/main.go", `package main
import (
	"fmt"
	"net"
	"net/http"
	"os"
	"example.com/test/orbitgen"
)
func main() {
	app, err := orbitgen.New()
	if err != nil { panic(err) }
	mux := app.Serve()
	mux.HandleFunc("/status", func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprintf(w, "%d-%s", os.Getpid(), version)
	})
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil { panic(err) }
	os.WriteFile("address", []byte("http://"+ln.Addr().String()), 0644)
	http.Serve(ln, mux)
}`)
	const version = "cmd/server/version.go"
	const page = "ui/pages/home.js"
	const source = "// orbit:route /home\nconst Home = () => document.title = 'first'\nexport default Home\n"
	write(version, "package main\nconst version = \"v1\"")
	write(page, source)

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	session, err := NewDevSession(ctx, &SessionOpts{BuildOpts: &BuildOpts{
		PackageName: "orbitgen", ApplicationDir: "ui", OutDir: ".", PublicPath: "./public/index.html", Mode: "development",
	}})
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	js := filepath.Join(".orbit", "dist", session.RootComponents.Find(page).BundleKey()+".js")
	hr := hotreload.New()
	logger := &devTestLogger{log.NewEmptyLogger(), make(chan string, 1)}
	server := NewDevServer(hr, logger, session, &ChangeRequestOpts{
		Parser: &jsparse.JSFileParser{MetadataOnly: true},
	})
	done := make(chan struct{})
	go func() {
		defer close(done)
		if err := server.Run(ctx, 40*time.Millisecond, "./cmd/server"); err != nil {
			t.Errorf("dev server: %v", err)
		}
	}()
	defer func() { cancel(); <-done }()

	client := http.Client{Timeout: time.Second}
	get := func(path string) string {
		res, err := client.Get(read("address") + path)
		if err != nil {
			return ""
		}
		defer res.Body.Close()
		body, _ := io.ReadAll(res.Body)
		if res.StatusCode != http.StatusOK {
			return ""
		}
		return string(body)
	}
	waitFor := func(description string, ready func() bool) {
		t.Helper()
		for !ready() {
			select {
			case msg := <-logger.errors:
				t.Fatalf("%s: %s", description, msg)
			case <-done:
				t.Fatalf("server stopped while waiting for %s", description)
			case <-time.After(20 * time.Millisecond):
			}
		}
	}
	waitFor("startup", func() bool { return strings.HasSuffix(get("/status"), "-v1") && get("/home") != "" })
	initial := get("/status")
	write(page, strings.Replace(source, "first", "edited", 1))
	waitFor("frontend rebuild", func() bool { return strings.Contains(read(js), "edited") })
	write(version, "package main\nconst version =")
	select {
	case msg := <-logger.errors:
		if !strings.Contains(msg, "go build") {
			t.Fatal(msg)
		}
	case <-done:
		t.Fatal("missing Go compiler error")
	}
	if get("/status") != initial {
		t.Fatal("frontend edit or failed build interrupted the running server")
	}
	write(version, "package main\nconst version = \"v2\"")
	waitFor("recovery", func() bool { return strings.HasSuffix(get("/status"), "-v2") })
	write(page, strings.Replace(source, "/home", "/moved", 1))
	waitFor("new route", func() bool { return get("/moved") != "" && get("/home") == "" })

	const second = "ui/pages/second.js"
	write(second, "// orbit:route /second\nconst Second = () => document.title = 'second'\nexport default Second\n")
	waitFor("added route", func() bool { return get("/second") != "" })
	if get("/second") == get("/moved") {
		t.Fatal("the two routes served the same page")
	}
	if err := os.Remove(second); err != nil {
		t.Fatal(err)
	}
	waitFor("removed route", func() bool { return get("/second") == "" && get("/moved") != "" })

	cancel()
	<-done
	if get("/status") != "" {
		t.Fatal("Go app still running after dev server stopped")
	}
	if paths, _ := filepath.Glob(".orbit/dev-*"); len(paths) != 0 {
		t.Fatalf("left temporary binaries in %v", paths)
	}
}
