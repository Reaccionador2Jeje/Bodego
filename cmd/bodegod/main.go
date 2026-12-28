package main

import (
 "context"
 "fmt"
 "os"
 "os/signal"
 "strings"
 "syscall"
 "github.com/moby/sys/reexec"
 "github.com/moby/term"
 "github.com/moby/moby/v2/daemon/command"
)

func main() {
 if reexec.Init() {return}
 signal.Ignore(syscall.SIGPIPE)
 if len(os.Args)==2 && os.Args[1]=="--version" {fmt.Println("Bodegod 0.1.0-dev (Moby engine)");return}
 explicit:=false
 for _,a:=range os.Args[1:] {if a=="--config-file" || strings.HasPrefix(a,"--config-file="){explicit=true}}
 if !explicit {
  os.Args=append(os.Args,"--config-file=/etc/bodego/daemon.json")
 }
 _,out,errout:=term.StdStreams()
 runner,err:=command.NewDaemonRunner(out,errout)
 if err==nil {err=runner.Run(context.Background())}
 if err!=nil {fmt.Fprintln(errout,err);os.Exit(1)}
}
