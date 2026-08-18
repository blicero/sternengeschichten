// /home/krylon/go/src/github.com/blicero/sternengeschichten/model/model.go
// -*- mode: go; coding: utf-8; -*-
// Created on 17. 08. 2026 by Benjamin Walkenhorst
// (c) 2026 Benjamin Walkenhorst
// Time-stamp: <2026-08-18 10:23:09 krylon>

// Package model defines several data types used throughout the application.
package model

import "time"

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
