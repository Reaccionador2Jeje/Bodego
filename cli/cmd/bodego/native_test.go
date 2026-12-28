package main

import (
 "net"
 "net/http"
 "path/filepath"
 "testing"
)

func TestNativeSocket(t *testing.T){
 p:=filepath.Join(t.TempDir(),"engine.sock")
 l,err:=net.Listen("unix",p);if err!=nil{t.Fatal(err)}
 defer l.Close()
 s:=&http.Server{Handler:http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  switch r.URL.Path {
  case "/_ping": w.Write([]byte("OK"))
  case "/containers/json": if r.URL.Query().Get("all")!="1"{w.WriteHeader(400);return};w.Write([]byte("[]"))
  case "/containers/demo/start": if r.Method!="POST"{w.WriteHeader(405);return};w.WriteHeader(204)
  default:w.WriteHeader(404)
  }
 })}
 go s.Serve(l)
 defer s.Close()
 for _,args:=range [][]string{{"ping"},{"ps","-a"},{"start","demo"}}{
  handled,err:=native("unix://"+p,args);if !handled||err!=nil{t.Fatalf("%v: %v %v",args,handled,err)}
 }
 handled,err:=native("unix://"+p,[]string{"run","-it","alpine"});if handled||err!=nil{t.Fatal("unexpected handling")}
 _,err=native("unix://"+p,[]string{"inspect","missing"});if err==nil{t.Fatal("expected API error")}
}
