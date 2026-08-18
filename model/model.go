// /home/krylon/go/src/github.com/blicero/sternengeschichten/model/model.go
// -*- mode: go; coding: utf-8; -*-
// Created on 17. 08. 2026 by Benjamin Walkenhorst
// (c) 2026 Benjamin Walkenhorst
// Time-stamp: <2026-08-18 11:02:54 krylon>

// Package model defines several data types used throughout the application.
package model

import (
	"fmt"
	"time"
)

// SuffixTable maps MIME types to the appropriate suffixes for file names.
var SuffixTable = map[string]string{
	"audio/mpeg": "mp3",
	"audio/mp4":  "m4a",
	"audio/opus": "opus",
	"audio/ogg":  "oga",
}

// Episode represents an episode of the Sternengeschichten Podcast
type Episode struct {
	EpisodeNo   int64
	URL         string
	LocalPath   string
	Title       string
	Size        int64
	Date        time.Time
	Description string
	MediaType   string
}

// FileName returns the appropriate name for the file to save the Episode in.
func (ep *Episode) FileName() string {
	var (
		suffix string
		ok     bool
	)

	if suffix, ok = SuffixTable[ep.MediaType]; ok {
		return fmt.Sprintf("%s.%s",
			ep.Title,
			suffix)
	}

	return ep.Title
} // func (ep *Episode) FileName() string
