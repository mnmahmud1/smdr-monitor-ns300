//go:build !windows

package main

import "log"

// Hanya untuk pengujian di luar Windows.
func protect(b []byte) ([]byte, error)   { return b, nil }
func unprotect(b []byte) ([]byte, error) { return b, nil }
func openURL(u string)                   {}
func openFolder(p string)                {}
func fatalBox(t string)                  { log.Print(t) }

func drives() []string { return []string{"/"} }
