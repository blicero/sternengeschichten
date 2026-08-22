// /home/krylon/go/src/github.com/blicero/sternengeschichten/catcher/catcher_test.go
// -*- mode: go; coding: utf-8; -*-
// Created on 17. 08. 2026 by Benjamin Walkenhorst
// (c) 2026 Benjamin Walkenhorst
// Time-stamp: <2026-08-22 14:56:38 krylon>

package catcher

import (
	"os"
	"testing"

	"github.com/blicero/sternengeschichten/model"
)

var tc *Catcher

func TestCatcherCreate(t *testing.T) {
	var err error

	if tc, err = Create(1, 48, "audio/opus", false); err != nil {
		tc = nil
		t.Fatalf("Failed to create Catcher: %s",
			err.Error())
	}
} // func TestCatcherCreate(t *testing.T)

func TestCatcherParse(t *testing.T) {
	const testFile = "testdata/sternengeschichten.xml"
	var (
		err      error
		raw      []byte
		content  string
		episodes []model.Episode
	)

	if tc == nil {
		t.SkipNow()
	}

	if raw, err = os.ReadFile(testFile); err != nil {
		t.Fatalf("Failed to read sample feed content from %s: %s",
			testFile,
			err.Error())
	}

	content = string(raw)

	if episodes, err = tc.ParseFeed(content); err != nil {
		t.Fatalf("Failed to parse XML feed: %s\n",
			err.Error())
	} else if len(episodes) == 0 {
		t.Fatalf("Unexpected number of Episodes: %d",
			len(episodes))
	}
} // func TestCatcherParse(t *testing.T)
