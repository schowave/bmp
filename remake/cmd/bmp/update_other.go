//go:build !darwin && !windows

package main

// startUpdates does nothing on Linux and the like: there is no release for
// them, so whoever builds the game updates it the same way.
func startUpdates(string) {}
