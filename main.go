package main

import (
	"github.com/danielgtaylor/huma/v2/humacli"
)

type Options struct{}

func main() {
	cli := humacli.New(func(hooks humacli.Hooks, opts *Options) {
	})

	cli.Run()
}
