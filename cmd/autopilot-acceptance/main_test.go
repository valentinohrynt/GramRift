package main

import (
 "encoding/json"
 "strings"
 "testing"
 "time"
)

func TestLocalOrigin(t *testing.T){
 for _,v:=range []string{"http://127.0.0.1:18743","http://[::1]:18743"}{if _,e:=localURL(v);e!=nil{t.Fatal(e)}}
 for _,v:=range []string{"https://example.com","http://localhost:80","http://127.0.0.1:80/anything","http://user:pass@127.0.0.1:80","http://127.0.0.1:80?q=secret"}{if _,e:=localURL(v);e==nil{t.Fatal("unsafe origin accepted")}}
}
func TestSanitizedSample(t *testing.T){
 var v reply
 v.Status="credential-looking-value";v.Mode="read_repair"
 j:=repair{State:"untrusted-private-text",Digest:strings.Repeat("a",64)}
 j.Candidate.Operation="PolarisProfilePostsQuery"
 v.State.Jobs=[]repair{j}
 invalid:=j;invalid.Candidate.Operation="PrivateToken";v.State.Jobs=append(v.State.Jobs,invalid)
 s:=summarize(v,time.Now());b,_:=json.Marshal(s)
 if s.Status!="unknown"||len(s.JobSamples)!=1||s.JobSamples[0].State!="unknown"||strings.Contains(string(b),"private-text")||strings.Contains(string(b),"PrivateToken")||strings.Contains(string(b),"credential-looking-value"){t.Fatal("unsafe export")}
}
