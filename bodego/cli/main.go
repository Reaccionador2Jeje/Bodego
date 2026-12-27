package main

import (
 "context"
 "encoding/json"
 "fmt"
 "io"
 "net"
 "net/http"
 "net/url"
 "os"
 "strings"
 "time"
)

func main() {
 if err := run(os.Args[1:]); err != nil {
  fmt.Fprintln(os.Stderr, "bodego:", err)
  os.Exit(1)
 }
}

func run(args []string) error {
 if len(args)==0 || args[0]=="help" || args[0]=="--help" {
  fmt.Println("Bodego CLI 0.1.0-dev\nCommands: version, info, ps [-a], images, networks, volumes, inspect ID, start ID, stop ID, restart ID, rm ID, pull IMAGE")
  return nil
 }
 socket:=os.Getenv("BODEGO_SOCKET")
 if socket=="" {socket="/run/bodego/engine.sock"}
 client:= &http.Client{Transport:&http.Transport{DialContext:func(ctx context.Context, _, _ string)(net.Conn,error){
  return (&net.Dialer{Timeout:5*time.Second}).DialContext(ctx,"unix",socket)
 }},Timeout:30*time.Minute}
 method,path:="GET",""
 switch args[0] {
 case "version": path="/version"
 case "info": path="/info"
 case "ps": path="/containers/json"; if len(args)==2 && args[1]=="-a" {path+="?all=1"} else if len(args)!=1 {return fmt.Errorf("usage: ps [-a]")}
 case "images": path="/images/json"
 case "networks": path="/networks"
 case "volumes": path="/volumes"
 case "inspect","start","stop","restart","rm":
  if len(args)!=2 {return fmt.Errorf("usage: %s ID",args[0])}
  path="/containers/"+url.PathEscape(args[1])
  switch args[0] {
  case "inspect":path+="/json"
  case "rm":method="DELETE"
  default:method="POST";path+="/"+args[0]
  }
 case "pull":
  if len(args)!=2{return fmt.Errorf("usage: pull IMAGE")}
  method="POST";path="/images/create?"+url.Values{"fromImage":{args[1]}}.Encode()
 default:return fmt.Errorf("unknown command %q",args[0])
 }
 req,err:=http.NewRequest(method,"http://bodego"+path,nil)
 if err!=nil{return err}
 res,err:=client.Do(req)
 if err!=nil{return err}
 defer res.Body.Close()
 if res.StatusCode>=300 {b,_:=io.ReadAll(io.LimitReader(res.Body,65536));return fmt.Errorf("%s: %s",res.Status,strings.TrimSpace(string(b)))}
 if args[0]=="pull" {
  dec:=json.NewDecoder(res.Body)
  for {var msg map[string]interface{};err:=dec.Decode(&msg);if err==io.EOF{return nil};if err!=nil{return err};if e,ok:=msg["error"].(string);ok && e!="" {return fmt.Errorf("%s",e)};if s,ok:=msg["status"].(string);ok {fmt.Println(s)}}
 }
 if res.StatusCode==204 {fmt.Println("OK");return nil}
 _,err=io.Copy(os.Stdout,res.Body)
 return err
}
