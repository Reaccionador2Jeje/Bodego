package main

import (
 "context"
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "io"
 "net"
 "net/http"
 "net/url"
 "os"
 "runtime"
 "strings"
 "time"
)

const defaultHub="https://nelroot-hub.cristopheriguaran-7.workers.dev"
type hubEntry struct {
 ID string `json:"id"`
 Name string `json:"name"`
 Architecture string `json:"architecture"`
 ManifestURL string `json:"manifest_url"`
 ManifestSHA string `json:"manifest_sha256"`
}
type hubManifest struct {
 Schema int `json:"schema_version"`
 Image struct {
 ID string `json:"id"`
 Architecture string `json:"architecture"`
 Rootfs struct {
 Format string `json:"format"`
 Size int64 `json:"size_bytes"`
 SHA string `json:"sha256"`
 URL string `json:"download_url"`
 } `json:"rootfs"`
 } `json:"image"`
}
func secureURL(s string)bool{u,e:=url.Parse(s);return e==nil&&u.Scheme=="https"&&u.Host!=""&&u.User==nil}
func hubCommand(host string,args []string)error{
 if len(args)>0 && args[0]=="shell"{return hubShell(host,args[1:])}
 if len(args)==0{return fmt.Errorf("usage: bodego hub list | search QUERY | pull ID | shell ID [NAME]")}
 base:=os.Getenv("NELROOT_HUB_URL");if base==""{base=defaultHub}
 client:=&http.Client{Timeout:30*time.Minute,CheckRedirect:func(r *http.Request,via []*http.Request)error{if !secureURL(r.URL.String())||len(via)>=10{return fmt.Errorf("unsafe redirect")};return nil}}
 get:=func(s string)(*http.Response,error){if !secureURL(s){return nil,fmt.Errorf("HTTPS required")};r,e:=client.Get(s);if e!=nil{return nil,e};if r.StatusCode!=200{r.Body.Close();return nil,fmt.Errorf("hub HTTP %d",r.StatusCode)};return r,nil}
 metadata:=func(s string)([]byte,error){r,e:=get(s);if e!=nil{return nil,e};defer r.Body.Close();b,e:=io.ReadAll(io.LimitReader(r.Body,8*1024*1024+1));if len(b)>8*1024*1024{return nil,fmt.Errorf("metadata too large")};return b,e}
 b,e:=metadata(strings.TrimRight(base,"/")+"/v1/catalog");if e!=nil{return e}
 var cat struct{Schema int `json:"schema_version"`;Images []hubEntry `json:"images"`}
 if e=json.Unmarshal(b,&cat);e!=nil{return e};if cat.Schema!=1{return fmt.Errorf("unsupported catalog schema")}
 fmt.Println("Bodego — Powered by NELRoot")
 if args[0]=="list"||args[0]=="search"{
 q:="";if args[0]=="search"{if len(args)!=2{return fmt.Errorf("search requires query")};q=strings.ToLower(args[1])}
 for _,v:=range cat.Images{if strings.Contains(strings.ToLower(v.ID+" "+v.Name),q){fmt.Printf("%-36s %-12s %s\n",v.ID,v.Architecture,v.Name)}};return nil
 }
 if args[0]!="pull"||len(args)!=2{return fmt.Errorf("usage: bodego hub pull ID")}
 arch:=map[string]string{"amd64":"x86_64","arm64":"aarch64","386":"i686","arm":"armv7","riscv64":"riscv64","ppc64le":"ppc64le","s390x":"s390x"}[runtime.GOARCH]
 if arch==""{return fmt.Errorf("unsupported host architecture")}
 for _,v:=range cat.Images{
 if v.ID!=args[1]||v.Architecture!=arch{continue}
 b,e:=metadata(v.ManifestURL);if e!=nil{return e};sum:=sha256.Sum256(b);if !strings.EqualFold(hex.EncodeToString(sum[:]),v.ManifestSHA){return fmt.Errorf("manifest checksum mismatch")}
 var m hubManifest;if e=json.Unmarshal(b,&m);e!=nil{return e};a:=m.Image.Rootfs
 if m.Schema!=1||m.Image.ID!=v.ID||m.Image.Architecture!=arch||a.Format!="tar.gz"||a.Size<=0||a.Size>512*1024*1024{return fmt.Errorf("invalid manifest")}
 res,e:=get(a.URL);if e!=nil{return e};defer res.Body.Close()
 f,e:=os.CreateTemp("","bodego-rootfs-*.tar.gz");if e!=nil{return e};defer os.Remove(f.Name());defer f.Close()
 h:=sha256.New();n,e:=io.Copy(io.MultiWriter(f,h),io.LimitReader(res.Body,a.Size+1));if e!=nil{return e};if n!=a.Size||!strings.EqualFold(hex.EncodeToString(h.Sum(nil)),a.SHA){return fmt.Errorf("rootfs verification failed")}
 if _,e=f.Seek(0,0);e!=nil{return e}
 if !strings.HasPrefix(host,"unix://"){return fmt.Errorf("hub import requires Unix socket")}
 tr:=&http.Transport{DialContext:func(ctx context.Context,_,_ string)(net.Conn,error){return (&net.Dialer{}).DialContext(ctx,"unix",strings.TrimPrefix(host,"unix://"))}}
 defer tr.CloseIdleConnections()
 engine:=&http.Client{Transport:tr}
 repo:="nelroot/"+v.ID
 req,e:=http.NewRequest("POST","http://bodego/images/create?"+url.Values{"fromSrc":{"-"},"repo":{repo},"tag":{"latest"},"platform":{ "linux/"+runtime.GOARCH}}.Encode(),f);if e!=nil{return e};req.Header.Set("Content-Type","application/x-tar");req.ContentLength=n
 out,e:=engine.Do(req);if e!=nil{return e};defer out.Body.Close();if out.StatusCode>=300{msg,_:=io.ReadAll(io.LimitReader(out.Body,65536));return fmt.Errorf("import HTTP %d: %s",out.StatusCode,msg)}
 dec:=json.NewDecoder(out.Body);for{var event map[string]any;e=dec.Decode(&event);if e==io.EOF{break};if e!=nil{return e};if msg,ok:=event["error"].(string);ok{return fmt.Errorf("%s",msg)};if msg,ok:=event["status"];ok{fmt.Println(msg)}}
 fmt.Println("Imported:",repo+":latest");return nil
 }
 return fmt.Errorf("image not found for %s",arch)
}
