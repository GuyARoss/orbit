// Copyright (c) 2021 Guy A. Ross
// This source code is licensed under the GNU GPLv3 found in the
// license file in the root directory of this source tree.

package internal

import (
	"context"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/GuyARoss/orbit/pkg/hotreload"
	"github.com/GuyARoss/orbit/pkg/log"
	"github.com/fsnotify/fsnotify"
	"github.com/spf13/viper"
)

type DevServer struct {
	hr             *hotreload.HotReload
	logger         log.Logger
	session        *devSession
	fileChangeOpts *ChangeRequestOpts
}

func NewDevServer(hotReload *hotreload.HotReload, logger log.Logger, session *devSession, changeOpts *ChangeRequestOpts) *DevServer {
	return &DevServer{
		hr:             hotReload,
		logger:         logger,
		session:        session,
		fileChangeOpts: changeOpts,
	}
}

func (s *DevServer) report(err error) {
	s.logger.Error(err.Error())
	s.hr.EmitLog(hotreload.Error, err.Error())
}

func (s *DevServer) startApp(ctx context.Context, app *goApp) {
	s.logger.Info("Building Go app " + app.target)
	if err := app.restart(ctx); err != nil {
		if ctx.Err() == nil {
			s.report(err)
		}
		return
	}
	s.logger.Success(fmt.Sprintf("Started Go app (PID %d)", app.cmd.Process.Pid))
	if err := s.hr.RestartSignal(); err != nil {
		s.logger.Warn(err.Error())
	}
}

// Run serializes browser navigation, batched edits and app restarts. Bind the
// reload port before starting the app so a port conflict cannot orphan a server.
func (s *DevServer) Run(ctx context.Context, timeout time.Duration, appEntry string) error {
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return err
	}
	defer watcher.Close()

	roots := []string{s.session.ApplicationDir}
	if appEntry != "" {
		roots = append(roots, ".", filepath.Join(s.session.OutDir, s.session.PackageName))
	}
	if err := watchTrees(watcher, roots, nil); err != nil {
		return err
	}

	listener, err := net.Listen("tcp", fmt.Sprintf("localhost:%d", s.session.HotReloadPort))
	if err != nil {
		return err
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/ws", s.hr.HandleWebSocket)
	server := &http.Server{Handler: mux}
	defer server.Close()
	serveErr := make(chan error, 1)
	go func() { serveErr <- server.Serve(listener) }()
	s.logger.Info("Hot reload server listening on " + listener.Addr().String())

	app := &goApp{target: appEntry}
	defer app.stop()
	if app.target != "" {
		s.startApp(ctx, app)
	} else {
		s.logger.Info("Run your Go app separately or use --app_entry to let Orbit start it")
	}

	pending := make(map[string]bool)
	var flush <-chan time.Time
	queue := func(path string) {
		if isGoSource(path) {
			if app.target == "" {
				return
			}
		} else if !s.session.isPage(path, s.fileChangeOpts.Parser) && len(s.session.SourceMap.FindRoot(path)) == 0 {
			return
		}
		pending[path] = true
		flush = time.After(timeout)
	}
	for {
		select {
		case <-ctx.Done():
			return nil
		case err := <-serveErr:
			return err
		case err := <-app.done:
			app.cleanup()
			message := "Go app exited"
			if err != nil {
				message += ": " + err.Error()
			}
			s.logger.Warn(message + ". Waiting for changes.")
		case event := <-s.hr.Redirected:
			opts, reload := s.batch()
			for _, key := range event.BundleKeys.Diff(event.PreviousBundleKeys) {
				if err := s.session.DoBundleKeyChangeRequest(key, opts); err != nil {
					s.hr.EmitLog(hotreload.Warning, err.Error())
				}
			}
			reload.flush()
		case err := <-watcher.Errors:
			return fmt.Errorf("watcher failed: %w", err)
		case event := <-watcher.Events:
			if event.Op&(fsnotify.Write|fsnotify.Create|fsnotify.Remove|fsnotify.Rename) == 0 {
				continue
			}
			path := filepath.Clean(event.Name)
			if event.Op&fsnotify.Create != 0 {
				if info, err := os.Stat(path); err == nil && info.IsDir() {
					// Files may already exist by the time a new directory is watched.
					if err := watchTrees(watcher, []string{path}, queue); err != nil && !os.IsNotExist(err) {
						s.report(err)
					}
					continue
				}
			}
			queue(path)
		case <-flush:
			flush = nil
			s.applyChanges(ctx, app, pending)
			if len(pending) != 0 {
				// A rapid second save must still be applied after the cooldown.
				flush = time.After(s.fileChangeOpts.SafeFileTimeout)
			}
		}
	}
}

// Collect reload requests so a save spanning Go and frontend files cannot
// refresh the browser halfway through a build.
type batchReload struct {
	hotreload.HotReloader
	requested bool
}

func (r *batchReload) ReloadSignal() error {
	r.requested = true
	return nil
}

func (s *DevServer) batch() (*ChangeRequestOpts, *batchReload) {
	reload := &batchReload{HotReloader: s.hr}
	opts := *s.fileChangeOpts
	opts.HotReload = reload
	return &opts, reload
}

func (r *batchReload) flush() {
	if r.requested {
		r.HotReloader.ReloadSignal()
	}
}

func (s *DevServer) applyChanges(ctx context.Context, app *goApp, pending map[string]bool) {
	opts, reload := s.batch()
	var rebuildGo, bundled, pageSetChanged bool
	for path := range pending {
		if isGoSource(path) {
			rebuildGo = true
			delete(pending, path)
			continue
		}
		before := s.session.RootComponents.Find(path)
		err := s.session.DoFileChangeRequest(path, opts)
		if err == ErrFileTooRecentlyProcessed {
			continue
		}
		delete(pending, path)
		if err != nil {
			s.report(err)
			continue
		}
		bundled = true
		if before != s.session.RootComponents.Find(path) {
			pageSetChanged = true
		}
	}
	if path := viper.GetString("dep_map_out_dir"); bundled && path != "" {
		if err := s.session.SourceMap.Write(path); err != nil {
			s.report(err)
		}
	}
	if pageSetChanged && app.target != "" {
		// The generator just wrote Go files. Join any simultaneous Go edits
		// with those queued events instead of starting the server twice.
		if rebuildGo {
			pending[s.session.outputPaths().EnvFile] = true
		}
		return
	}
	if rebuildGo && app.target != "" {
		s.startApp(ctx, app)
	} else {
		reload.flush()
	}
}

func isGoSource(path string) bool {
	name := filepath.Base(path)
	switch name {
	case "go.mod", "go.sum", "go.work", "go.work.sum":
		return true
	}
	return strings.HasSuffix(name, ".go") && !strings.HasSuffix(name, "_test.go") &&
		!strings.HasPrefix(name, ".") && !strings.HasPrefix(name, "_")
}

// The frontend, Go source and generated package trees commonly overlap.
// Register each directory once, preserving the frontend paths used by esbuild.
func watchTrees(watcher *fsnotify.Watcher, roots []string, onFile func(string)) error {
	seen := make(map[string]bool)
	visit := func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !entry.IsDir() {
			if onFile != nil {
				onFile(path)
			}
			return nil
		}
		switch entry.Name() {
		case "node_modules", ".orbit", ".git", "vendor":
			return filepath.SkipDir
		}
		dir, err := filepath.Abs(path)
		if err != nil {
			return err
		}
		if seen[dir] {
			return filepath.SkipDir
		}
		seen[dir] = true
		return watcher.Add(path)
	}
	for _, root := range roots {
		if err := filepath.WalkDir(filepath.Clean(root), visit); err != nil {
			return err
		}
	}
	return nil
}
