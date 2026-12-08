//go:build e2e

package main

// The automation of MyGo (plugins/automation), for an agent driving the
// built app from outside: go build -tags e2e, then MYGO_AUTOMATION=<socket>.
// Left out of every other build.
import _ "github.com/egoist/mygo/plugins/automation"
