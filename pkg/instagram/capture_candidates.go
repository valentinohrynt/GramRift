package instagram

import (
 "encoding/json"
 "os"
 "path/filepath"
 "strings"
 "time"
)

// Keep compact evidence independently of the rolling full report archive.
// No raw IDs of posts, request parameters, or response bodies are stored.
const maxRetainedReadCandidates=128
type retainedReadCandidate struct{
 Operation string `json:"operation"`
 Path string `json:"path"`
 Document string `json:"doc_id"`
 Flow string `json:"flow"`
 At time.Time `json:"at"`
 Shape bool `json:"response_shape_available"`
 Ambiguous bool `json:"ambiguous"`
 Flags map[string]bool `json:"read_feature_flags,omitempty"`
}
func candidateFile(dir,account string)string{return filepath.Join(dir,"capture-candidates-"+account+".json")}
func retainedReadEvidence(dir,account string)[]retainedReadCandidate{
 out:=[]retainedReadCandidate{};if !ValidThreadID(account){return out}
 seen:=map[string]bool{}
 add:=func(v retainedReadCandidate){
  if !adaptiveAllowed(v.Operation,v.Path)||!docPattern.MatchString(v.Document)||!ValidCaptureFlow(v.Flow)||!validPostFlags(v.Operation,v.Flags){return}
  key:=v.Operation+"|"+v.Path+"|"+v.Document
  if seen[key]{for i:=range out{if out[i].Operation==v.Operation&&out[i].Path==v.Path&&out[i].Document==v.Document&&out[i].Flags==nil&&v.Flags!=nil{out[i].Flags=v.Flags;break}};return};if len(out)>=maxRetainedReadCandidates{return};seen[key]=true;out=append(out,v)
 }
 report:=func(v WebCaptureReport){
  for _,r:=range v.ReadCandidates(){
   shape,_:=r["response_shape_available"].(bool);ambiguous,_:=r["ambiguous"].(bool)
   op,path,doc:=Str(r["operation"]),Str(r["path"]),Str(r["doc_id"])
   add(retainedReadCandidate{op,path,doc,v.Flow,v.At,shape,ambiguous,v.ObservedReadFlags(op,path,doc)})
  }
 }
 if v,e:=ReadWebCapture(dir,account);e==nil&&v.Complete{report(v)}
 names:=webCaptureHistoryNames(dir,account)
 for _,n:=range names[:min(13,len(names))]{
  id:=strings.TrimSuffix(strings.TrimPrefix(n,"capture-history-"+account+"-"),".json")
  if v,e:=ReadHistoricalWebCapture(dir,account,id);e==nil{report(v)}
 }
 if f,e:=os.Open(candidateFile(dir,account));e==nil{
  defer f.Close()
  if info,e:=f.Stat();e==nil&&info.Size()<=256*1024{
   var stored []retainedReadCandidate
   if json.NewDecoder(f).Decode(&stored)==nil&&len(stored)<=maxRetainedReadCandidates{for _,v:=range stored{add(v)}}
  }
 }
 return out
}
func persistReadCandidates(dir,account string)error{
 if !ValidThreadID(account){return ErrAuth}
 rows:=retainedReadEvidence(dir,account)
 f,e:=os.CreateTemp(dir,".capture-candidates-*");if e!=nil{return e};name:=f.Name();defer os.Remove(name)
 if e=json.NewEncoder(f).Encode(rows);e!=nil{f.Close();return e}
 if e=f.Sync();e!=nil{f.Close();return e};if e=f.Close();e!=nil{return e}
 return os.Rename(name,candidateFile(dir,account))
}
func RetainedReadCandidates(dir,account string)[]Object{
 rows:=retainedReadEvidence(dir,account);out:=[]Object{}
 for _,v:=range rows{for _,c:=range AdaptiveReadContracts(){
  if c.Operation==v.Operation&&c.Path==v.Path{
   out=append(out,Object{"operation":v.Operation,"path":v.Path,"doc_id":v.Document,"feature":c.Feature,"requires_owned_media":c.RequiresOwnedMedia,"response_shape_available":v.Shape,"ambiguous":v.Ambiguous,"flow":v.Flow,"at":v.At,"read_feature_flags":v.Flags});break
  }
 }}
 return out
}
func HasRetainedReadCandidate(dir,account,operation,path,doc string)bool{
 for _,v:=range retainedReadEvidence(dir,account){if v.Operation==operation&&v.Path==path&&v.Document==doc{return true}}
 return false
}

func RetainedReadFlags(dir,account,op,path,doc string)map[string]bool{
 for _,v:=range retainedReadEvidence(dir,account){if v.Operation==op&&v.Path==path&&v.Document==doc{return v.Flags}}
 return nil
}
