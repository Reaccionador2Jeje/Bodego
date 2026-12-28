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

func native(host string,args []string)(bool,error){
 if len(args)==0 || !strings.HasPrefix(host,"unix://"){return false,nil}
 method,path:="GET",""
 switch args[0] {
 case "info": if len(args)!=1{return false,nil};path="/info"
 case "version": if len(args)!=1{return false,nil};path="/version"
 case "ping": path="/_ping"
 case "ps": if len(args)>2{return false,nil};path="/containers/json";if len(args)==2 {if args[1]!="-a" && args[1]!="--all"{return false,nil};path+="?all=1"}
 case "images": if len(args)!=1{return false,nil};path="/images/json"
 case "inspect": if len(args)!=2{return false,nil};path="/containers/"+url.PathEscape(args[1])+"/json"
 case "start","stop","restart","kill","pause","unpause":
  if len(args)!=2{return false,nil};method="POST";path="/containers/"+url.PathEscape(args[1])+"/"+args[0]
 case "rm": if len(args)!=2{return false,nil};method="DELETE";path="/containers/"+url.PathEscape(args[1])
 default:return false,nil
 }
 socket:=strings.TrimPrefix(host,"unix://")
 tr:=&http.Transport{DialContext:func(ctx context.Context,_,_ string)(net.Conn,error){return (&net.Dialer{Timeout:5*time.Second}).DialContext(ctx,"unix",socket)}}
 defer tr.CloseIdleConnections()
 client:=&http.Client{Transport:tr,Timeout:2*time.Minute}
 req,err:=http.NewRequest(method,"http://bodego"+path,nil);if err!=nil{return true,err}
 resp,err:=client.Do(req);if err!=nil{return true,err};defer resp.Body.Close()
 if resp.StatusCode>=300 {b,_:=io.ReadAll(io.LimitReader(resp.Body,65536));return true,fmt.Errorf("engine HTTP %d: %s",resp.StatusCode,b)}
 if method!="GET"{fmt.Println(args[1]);return true,nil}
 if args[0]=="ping"{_,err=io.Copy(os.Stdout,resp.Body);fmt.Println();return true,err}
 var data any
 if err=json.NewDecoder(resp.Body).Decode(&data);err!=nil{return true,err}
 enc:=json.NewEncoder(os.Stdout);enc.SetIndent("","  ");return true,enc.Encode(data)
}
