package main

import (
	"fmt"
	"os"
	"xpruzir00/isa-proj/src/config"
	"xpruzir00/isa-proj/src/consts/exit"
)

func main() {
	cfg, result := config.Parse(os.Args[1:])

	switch result {
	case config.HELP_CALLED:
		{
			os.Exit(exit.ALL_GOOD)
		}
	case config.ERROR:
		{
			fmt.Fprintln(os.Stderr, "Wrong arguments, try ./isa-dnsproxy -h")
			os.Exit(exit.USAGE)
		}
	case config.FILE_ERROR:
		{
			os.Exit(exit.CONFIG)
		}
	case config.ALL_GOOD:
		{
			fmt.Printf("%+v\n", cfg)
			os.Exit(exit.ALL_GOOD)
		}
	default:
		{
			fmt.Fprintln(os.Stderr, "Internal error")
			os.Exit(exit.INTERNAL)
		}
	}
}
