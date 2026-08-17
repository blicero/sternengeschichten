// /home/krylon/go/src/github.com/blicero/sternengeschichten/main.go
// -*- mode: go; coding: utf-8; -*-
// Created on 17. 08. 2026 by Benjamin Walkenhorst
// (c) 2026 Benjamin Walkenhorst
// Time-stamp: <2026-08-17 12:51:08 krylon>

package main

import (
	"fmt"

	"github.com/blicero/sternengeschichten/common"
)

func main() {
	fmt.Printf("%s %s\n",
		common.AppName,
		common.Version)

	fmt.Println("Nothing to see here, move along.")
}
