package main

import (
 "fmt"
 "os"
 "os/exec"
 "path/filepath"
 "syscall"
 "strings"
)

func main() {
 args := os.Args[1:]
 if len(args)==1 && (args[0]=="--version" || args[0]=="-v") {
  fmt.Println("Bodego 0.1.0-dev — Powered by NELRoot")
  return
 }
 host := os.Getenv("BODEGO_HOST")
 if host=="" {
  host="unix:///run/bodego.sock"
  if os.Getuid()!=0 && os.Getenv("XDG_RUNTIME_DIR")!="" {
   p:=filepath.Join(os.Getenv("XDG_RUNTIME_DIR"),"bodego.sock")
   if _,err:=os.Stat(p);err==nil {host="unix://"+p}
  }
 }
 if len(args)>0 && args[0]=="hub"{if err:=hubCommand(host,args[1:]);err!=nil{fmt.Fprintln(os.Stderr,err);os.Exit(1)};return}
 if len(args)==2 && args[0]=="pull" && strings.HasPrefix(args[1],"nelroot/"){
  id:=strings.TrimSuffix(strings.TrimPrefix(args[1],"nelroot/"),":latest")
  if err:=hubCommand(host,[]string{"pull",id});err!=nil{fmt.Fprintln(os.Stderr,err);os.Exit(1)}
  return
 }
 if handled,err:=native(host,args);handled {if err!=nil {fmt.Fprintln(os.Stderr,err);os.Exit(1)};return}
 client:=os.Getenv("BODEGO_CLIENT")
 if client=="" {client="docker"}
 path,err:=exec.LookPath(client)
 if err!=nil {fmt.Fprintln(os.Stderr,"bodego: compatible client not installed:",err);os.Exit(127)}
 os.Setenv("DOCKER_HOST",host)
 os.Unsetenv("DOCKER_CONTEXT")
 if os.Getenv("BODEGO_CONFIG")!="" {os.Setenv("DOCKER_CONFIG",os.Getenv("BODEGO_CONFIG"))} else if home,err:=os.UserHomeDir();err==nil {os.Setenv("DOCKER_CONFIG",filepath.Join(home,".config","bodego"))}
 if err:=syscall.Exec(path,append([]string{client,"--host",host},args...),os.Environ());err!=nil {fmt.Fprintln(os.Stderr,err);os.Exit(1)}
}
