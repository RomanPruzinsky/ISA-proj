package main

import (
	"os"
	"os/signal"
	"syscall"
	"time"
	"xpruzir00/isa-proj/src/config"
	"xpruzir00/isa-proj/src/consts/exit"
	"xpruzir00/isa-proj/src/consts/limits"
	"xpruzir00/isa-proj/src/consts/print"
	"xpruzir00/isa-proj/src/server"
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
			print.Err("Wrong arguments, try ./isa-dnsproxy -h")
			os.Exit(exit.USAGE)
		}
	case config.FILE_ERROR:
		{
			os.Exit(exit.CONFIG)
		}
	case config.ALL_GOOD:
		{
			srv, err := server.Bind(cfg)
			if err != nil {
				print.Err("%s", err)
				os.Exit(exit.UNAVAILABLE)
			}

			// Platform dependent: Linux
			signal.Ignore(syscall.SIGPIPE)

			stop := make(chan os.Signal, 1)
			signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

			srv.PrintListening()

			go server.ListenUDP(srv)
			go server.ListenTCP(srv)

			<-stop

			time.AfterFunc(limits.SHUTDOWN_TIMEOUT_MILLISECONDS*time.Millisecond, func() {
				os.Exit(exit.ALL_GOOD)
			})

			srv.Close()
			os.Exit(exit.ALL_GOOD)
		}
	default:
		{
			print.Err("Internal error")
			os.Exit(exit.INTERNAL)
		}
	}
}
