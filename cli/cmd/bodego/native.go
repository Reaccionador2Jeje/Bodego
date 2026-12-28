package main

import (
 "context"
 "bytes"
 "encoding/json"
 "encoding/binary"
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
 if args[0]=="run"{return nativeRun(host,args[1:])}
 method,path:="GET",""
 var body io.Reader
 stream:=false
 switch args[0] {
 case "create":
  if len(args)<2 || strings.HasPrefix(args[1],"-"){return false,nil}
  method="POST";path="/containers/create";b,_:=json.Marshal(map[string]any{"Image":args[1],"Cmd":args[2:]});body=bytes.NewReader(b)
 case "pull":
  if len(args)!=2{return false,nil};method="POST";path="/images/create?"+url.Values{"fromImage":{args[1]}}.Encode();stream=true
 case "logs":
  if len(args)!=2{return false,nil};path="/containers/"+url.PathEscape(args[1])+"/logs?stdout=1&stderr=1";stream=true
 case "network":
  if len(args)==2 && args[1]=="ls"{path="/networks"}else if len(args)==3 && args[1]=="create"{method="POST";path="/networks/create";b,_:=json.Marshal(map[string]string{"Name":args[2]});body=bytes.NewReader(b)}else if len(args)==3 && args[1]=="rm"{method="DELETE";path="/networks/"+url.PathEscape(args[2])}else{return false,nil}
 case "volume":
  if len(args)==2 && args[1]=="ls"{path="/volumes"}else if len(args)==3 && args[1]=="create"{method="POST";path="/volumes/create";b,_:=json.Marshal(map[string]string{"Name":args[2]});body=bytes.NewReader(b)}else if len(args)==3 && args[1]=="rm"{method="DELETE";path="/volumes/"+url.PathEscape(args[2])}else{return false,nil}
 case "rmi":
  if len(args)!=2{return false,nil};method="DELETE";path="/images/"+url.PathEscape(args[1])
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
 client:=&http.Client{Transport:tr,Timeout:0}
 req,err:=http.NewRequest(method,"http://bodego"+path,body);if err!=nil{return true,err}
 if body!=nil{req.Header.Set("Content-Type","application/json")}
 resp,err:=client.Do(req);if err!=nil{return true,err};defer resp.Body.Close()
 if resp.StatusCode>=300 {b,_:=io.ReadAll(io.LimitReader(resp.Body,65536));return true,fmt.Errorf("engine HTTP %d: %s",resp.StatusCode,b)}
 if stream {
  if args[0]=="logs"{return true,copyLogs(os.Stdout,resp.Body,resp.Header.Get("Content-Type"))}
  dec:=json.NewDecoder(resp.Body)
  for {var event map[string]any;err:=dec.Decode(&event);if err==io.EOF{return true,nil};if err!=nil{return true,err};if msg,ok:=event["error"].(string);ok{return true,fmt.Errorf("%s",msg)};if status,ok:=event["status"];ok{fmt.Println(status,event["progress"])}}
 }
 if method!="GET"{if resp.StatusCode==204{fmt.Println(args[len(args)-1]);return true,nil};_,err=io.Copy(os.Stdout,resp.Body);fmt.Println();return true,err}
 if args[0]=="ping"{_,err=io.Copy(os.Stdout,resp.Body);fmt.Println();return true,err}
 var data any
 if err=json.NewDecoder(resp.Body).Decode(&data);err!=nil{return true,err}
 enc:=json.NewEncoder(os.Stdout);enc.SetIndent("","  ");return true,enc.Encode(data)
}

func copyLogs(out io.Writer,src io.Reader,kind string)error{
 if !strings.Contains(kind,"multiplexed-stream"){_,err:=io.Copy(out,src);return err}
 var header [8]byte
 for {_,err:=io.ReadFull(src,header[:]);if err==io.EOF{return nil};if err!=nil{return err};if _,err=io.CopyN(out,src,int64(binary.BigEndian.Uint32(header[4:])));err!=nil{return err}}
}
