package main

import (
	"io"
	"net/http"
)

var stubMode string // set only by: go build -ldflags "-X main.stubMode=<name>"

type invocation struct {
	Args   []string
	Stdin  io.Reader
	Stdout io.Writer
	Stderr io.Writer
}

type commandFunc func(inv *invocation) int
type routeFunc func(s *stubServer) http.HandlerFunc

var (
	commands   = make(map[string]commandFunc)
	routes     = make(map[string]routeFunc)
	startHooks []func(s *stubServer) error
	modes      = make(map[string]struct{})
)

func registerCommand(path string, fn commandFunc) { register(commands, path, fn) }
func registerRoute(pattern string, fn routeFunc)  { register(routes, pattern, fn) }
func registerMode(name string)                    { register(modes, name, struct{}{}) }
func modeIs(name string) bool                     { return stubMode == name }

func registerStartHook(fn func(s *stubServer) error) {
	startHooks = append(startHooks, fn)
}

func register[T any](registry map[string]T, key string, value T) {
	if _, exists := registry[key]; exists {
		panic("duplicate stub registration: " + key)
	}
	registry[key] = value
}

var lockBearerStore func(path string) (unlock func(), err error) = lockFileExclusive
