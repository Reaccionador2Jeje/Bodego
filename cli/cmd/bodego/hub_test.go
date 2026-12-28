package main

import (
 "encoding/json"
 "testing"
)

func TestHubSecureURL(t *testing.T){
 for _,v:=range []string{"http://example.org","https://user:pass@example.org","file:///tmp/rootfs","https:///missing"}{if secureURL(v){t.Errorf("accepted %s",v)}}
 if !secureURL(defaultHub){t.Fatal("production hub URL rejected")}
}

func TestHubManifestSchema(t *testing.T){
 var m hubManifest
 err:=json.Unmarshal([]byte(`{"schema_version":1,"image":{"id":"atdev/test","architecture":"x86_64","rootfs":{"format":"tar.gz","size_bytes":42,"sha256":"abc","download_url":"https://example.org/rootfs"}}}`),&m)
 if err!=nil||m.Schema!=1||m.Image.ID!="atdev/test"||m.Image.Rootfs.Size!=42||m.Image.Rootfs.Format!="tar.gz"{t.Fatalf("invalid decoding: %+v %v",m,err)}
}
