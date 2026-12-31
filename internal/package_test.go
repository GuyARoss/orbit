// Copyright (c) 2021 Guy A. Ross
// This source code is licensed under the GNU GPLv3 found in the
// license file in the root directory of this source tree.

package internal

import (
	"fmt"
	"os"
	"testing"
)

func TestPackageJSONTemplateWrite(t *testing.T) {
	j := &PackageJSONTemplate{
		Name:    "test",
		Version: "0.0.0",
	}

	path := fmt.Sprintf("%s/%s", t.TempDir(), "template")

	err := j.Write(path)
	if err != nil {
		t.Error("err writing json", err)
		return
	}

	_, err = os.Stat(path)
	if err != nil {
		t.Error("file does not exist", err)
	}
}

func TestMakeDeleteFileStructure(t *testing.T) {
	d := t.TempDir()
	mdir := fmt.Sprintf("%s/%s", d, "things")
	s := &FileStructure{
		PackageName: "test",
		OutDir:      d,
		Mkdirs:      []string{mdir},
	}
	err := s.Make()
	if err != nil {
		t.Fatal(err)
	}

	_, err = os.Stat(mdir)
	if err != nil {
		t.Error("mkdir should exist")
	}

	_, err = os.Stat(fmt.Sprintf("%s/%s", d, "test"))
	if err != nil {
		t.Error("package dir should exist")
	}

	err = s.Cleanup()
	if err != nil {
		t.Error("delete should be successful")
	}

	_, err = os.Stat(mdir)
	if !os.IsNotExist(err) {
		t.Error("Cleanup failure")
	}
}

func BenchmarkMakeFileStructure(b *testing.B) {
	tDir := b.TempDir()
	s := &FileStructure{
		PackageName: "thing",
		OutDir:      tDir,
	}
	for i := 0; i < b.N; i++ {
		if err := s.Make(); err != nil {
			b.Fatal(err)
		}
	}
}

func TestCachedEnvFromFile(t *testing.T) {
	path := t.TempDir() + "/thing.go"

	err := os.WriteFile(path, []byte(`const (
		// orbit:page
		// orbit:page broken
		Broken PageRender
		// orbit:page pages/with spaces.jsx
		WithSpaces PageRender = "cached-key"
		// orbit:page .//pages/example2.jsx
		ExampleTwoPage PageRender = "fe9faa2750e8559c8c213c2c25c4ce73"
		// orbit:page .//pages/example.jsx
		ExamplePage PageRender = "496a05464c3f5aa89e1d8bed7afe59d4"
	)`), 0777)
	if err != nil {
		t.Errorf("err occurred in test: cannot make file '%s'", err)
		return
	}

	env, err := CachedEnvFromFile(path)
	if err != nil {
		t.Errorf("'%s'", err)
		return
	}

	if len(env) != 3 || env["pages/with spaces.jsx"] != "cached-key" {
		t.Fatalf("unexpected cached pages: %v", env)
	}
	if env[".//pages/example2.jsx"] != "fe9faa2750e8559c8c213c2c25c4ce73" {
		t.Errorf("expected bundle key to exist (0)")
	}

	if env[".//pages/example.jsx"] != "496a05464c3f5aa89e1d8bed7afe59d4" {
		t.Errorf("expected bundle key to exist (1)")
	}
}
