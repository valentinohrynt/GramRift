package instagram

import (
 "encoding/json"
 "strings"
 "testing"
)

func TestPostReadFeatureFlags(t *testing.T){
 key:="__relay_internal__pv__PolarisFixtureEnabledrelayprovider"
 op:=postActionReadProfile.Name
 flags:=postFlags(Object{key:true,"shortcode":"PRIVATE","token":"SECRET","__relay_internal__pv__PolarisStringrelayprovider":"PRIVATE"})
 if len(flags)!=1||!flags[key]{t.Fatal(flags)}
 vars:=mergePostFlags(op,Object{"shortcode":"B"},flags)
 if vars[key]!=true||vars["shortcode"]!="B"{t.Fatal(vars)}
 if validPostFlags(storyDeleteProfile.Name,flags)||validPostFlags(op,map[string]bool{"shortcode":true}){t.Fatal("unsafe flags accepted")}
 dir:=t.TempDir();a,e:=OpenAdaptiveRegistry(dir,"123");if e!=nil{t.Fatal(e)}
 doc:="30469030499366397"
 if e=a.activate(AdaptiveDocument{Operation:op,Path:postActionReadProfile.Path,Document:doc,ReadFlags:flags});e!=nil{t.Fatal(e)}
 b,e:=OpenAdaptiveRegistry(dir,"123");if e!=nil{t.Fatal(e)}
 id,got:=b.resolveRead(op,postActionReadProfile.Path,"",Object{"shortcode":"B"});if id!=doc||got[key]!=true{t.Fatal(id,got)}
 report:=WebCaptureReport{Complete:true,Records:[]captureRecord{{Operation:op,Endpoint:postActionReadProfile.Path,Document:doc,HTTPStatus:200,ReadFlags:flags}}}
 if !report.ObservedReadFlags(op,postActionReadProfile.Path,doc)[key]{t.Fatal("missing captured flags")}
 report.Records=append(report.Records,captureRecord{Operation:op,Endpoint:postActionReadProfile.Path,Document:doc,HTTPStatus:200,ReadFlags:map[string]bool{key:false}})
 if report.ObservedReadFlags(op,postActionReadProfile.Path,doc)!=nil{t.Fatal("conflicting flags")}
 blob,_:=json.Marshal(flags);if strings.Contains(string(blob),"PRIVATE")||strings.Contains(string(blob),"SECRET"){t.Fatal("leaked values")}
}

func TestProfileReadFeatureFlags(t *testing.T){
 key:="__relay_internal__pv__PolarisFixtureEnabledrelayprovider"
 for _,p:=range []socialReadProfile{profileInitialPostsProfile,profilePostsProfile}{
  if !postFlagOperation(p.Name)||!validPostFlags(p.Name,map[string]bool{key:true}){t.Fatal(p.Name)}
  vars:=mergePostFlags(p.Name,Object{"username":"fixture"},map[string]bool{key:true})
  if vars[key]!=true||vars["username"]!="fixture"{t.Fatal(vars)}
 }
}
