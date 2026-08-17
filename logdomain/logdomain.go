// /home/krylon/go/src/github.com/blicero/sternengeschichten/logdomain/logdomain.go
// -*- mode: go; coding: utf-8; -*-
// Created on 17. 08. 2026 by Benjamin Walkenhorst
// (c) 2026 Benjamin Walkenhorst
// Time-stamp: <2026-08-17 11:33:26 krylon>

//go:generate stringer -type=ID

// Package logdomain provides symbolic constants to refer to the subsystems
// that make up the application.
package logdomain

// ID represents a subsystem within the application.
type ID uint8

const (
	Common ID = iota
	Catcher
	Converter
)

// AllDomains returns all valid values for ID
func AllDomains() []ID {
	return []ID{
		Common,
		Catcher,
		Converter,
	}
} // func AllDomains() []ID
