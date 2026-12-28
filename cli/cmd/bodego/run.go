package main

import (
 "bytes"
 "context"
 "encoding/json"
 "fmt"
 "io"
 "net"
 "net/http"
 "net/url"
 "os"
 "strings"
)

func nativeRun(host string,args []string)(bool,error){
 detach,remove:=false,false
 name:=""
 for len(args)>0 && strings.HasPrefix(args[0],"-"){
  switch args[0]{
  case "-d","--detach":detach=true
  case "--rm":remove=true
  case "--name":if len(args)<2{return true,fmt.Errorf("missing name")};name=args[1];args=args[1:]
  default:return false,nil
  };args=args[1:]
 }
 if len(args)==0{return true,fmt.Errorf("usage: bodego run [--rm] [-d] IMAGE [COMMAND]")}
 if detach&&remove{return false,nil}
 tr:=&http.Transport{DialContext:func(ctx context.Context,_,_ string)(net.Conn,error){return (&net.Dialer{}).DialContext(ctx,"unix",strings.TrimPrefix(host,"unix://"))}}
 defer tr.CloseIdleConnections()
 client:=&http.Client{Transport:tr}
 call:=func(method,path string,payload any)(*http.Response,error){
  var body io.Reader
  if payload!=nil{b,err:=json.Marshal(payload);if err!=nil{return nil,err};body=bytes.NewReader(b)}
  req,err:=http.NewRequest(method,"http://bodego"+path,body);if err!=nil{return nil,err}
  if body!=nil{req.Header.Set("Content-Type","application/json")}
  resp,err:=client.Do(req);if err!=nil{return nil,err}
  if resp.StatusCode>=300{defer resp.Body.Close();b,_:=io.ReadAll(io.LimitReader(resp.Body,65536));return nil,fmt.Errorf("engine HTTP %d: %s",resp.StatusCode,b)}
  return resp,nil
 }
 path:="/containers/create?"+url.Values{"name":{name}}.Encode()
 payload:=map[string]any{"Image":args[0],"Cmd":args[1:]}
 resp,err:=call("POST",path,payload);if err!=nil{return true,err}
 var created struct{ID string `json:"Id"`}
 err=json.NewDecoder(resp.Body).Decode(&created);resp.Body.Close();if err!=nil{return true,err}
 if created.ID==""{return true,fmt.Errorf("engine returned empty container ID")}
 base:="/containers/"+url.PathEscape(created.ID)
 if remove{defer func(){if r,e:=call("DELETE",base+"?force=1",nil);e==nil{r.Body.Close()}}()}
 resp,err=call("POST",base+"/start",nil);if err!=nil{return true,err};resp.Body.Close()
 if detach{fmt.Println(created.ID);return true,nil}
 resp,err=call("POST",base+"/wait?condition=not-running",nil);if err!=nil{return true,err}
 var status struct{StatusCode int}
 err=json.NewDecoder(resp.Body).Decode(&status);resp.Body.Close();if err!=nil{return true,err}
 resp,err=call("GET",base+"/logs?stdout=1&stderr=1",nil);if err!=nil{return true,err}
 err=copyLogs(os.Stdout,resp.Body,resp.Header.Get("Content-Type"));resp.Body.Close();if err!=nil{return true,err}
 if status.StatusCode!=0{return true,fmt.Errorf("container exited with status %d",status.StatusCode)}
 return true,nil
}
