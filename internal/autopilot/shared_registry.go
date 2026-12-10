package autopilot
import (
 "bytes"
 "context"
 "crypto/sha1"
 "crypto/sha256"
 _ "embed"
 "encoding/base64"
 "encoding/hex"
 "encoding/json"
 "errors"
 "fmt"
 "io"
 "time"
)
const SharedRegistryPath="internal/autopilot/protocols/stable.json"
const maxSharedRegistry=32*1024
//go:embed protocols/stable.json
var embeddedRegistry []byte
type SharedContract struct {
 Operation string `json:"operation"`
 Path string `json:"path"`
 Document string `json:"doc_id"`
 Flags map[string]bool `json:"read_flags,omitempty"`
 Published bool `json:"published"`
}
type SharedRegistry struct {
 Version int `json:"schema_version"`
 Validator int `json:"validator_version"`
 Contracts []SharedContract `json:"contracts"`
}
func ParseSharedRegistry(raw []byte)(SharedRegistry,error){
 var v SharedRegistry
 if len(raw)==0||len(raw)>maxSharedRegistry{return v,errors.New("invalid shared registry size")}
 d:=json.NewDecoder(bytes.NewReader(raw));d.DisallowUnknownFields()
 if d.Decode(&v)!=nil||d.Decode(new(any))!=io.EOF||v.Version!=1||v.Validator!=ValidatorVersion||len(v.Contracts)!=3{return SharedRegistry{},errors.New("invalid shared registry")}
 seen:=map[string]bool{}
 for _,c:=range v.Contracts{
  k:=c.Operation+"|"+c.Path
  if seen[k]||!RepairAllowed(c.Operation,c.Path)||!documentPattern.MatchString(c.Document)||len(c.Flags)>24{return SharedRegistry{},errors.New("unsupported shared contract")}
  seen[k]=true
  for k:=range c.Flags{if !readFlag.MatchString(k){return SharedRegistry{},errors.New("unsupported shared flag")}}
 }
 return v,nil
}
var builtInRegistry=func()SharedRegistry{v,e:=ParseSharedRegistry(embeddedRegistry);if e!=nil{panic("invalid embedded protocol registry")};return v}()
func BaselineDocument(op,path string)string{for _,c:=range builtInRegistry.Contracts{if c.Operation==op&&c.Path==path{return c.Document}};return ""}
func BaselineFlags(op,path,id string)map[string]bool{
 for _,c:=range builtInRegistry.Contracts{if c.Operation==op&&c.Path==path&&c.Document==id{out:=map[string]bool{};for k,b:=range c.Flags{out[k]=b};return out}}
 return nil
}
type SharedSnapshot struct {
 Commit string `json:"commit"`
 FetchedAt time.Time `json:"fetched_at"`
 Registry SharedRegistry `json:"registry"`
}
func(s SharedSnapshot) Candidate(op,path string,now time.Time)(Candidate,bool){
 if !gitSHA.MatchString(s.Commit){return Candidate{},false}
 raw,e:=json.Marshal(s.Registry);if e!=nil{return Candidate{},false};v,e:=ParseSharedRegistry(raw);if e!=nil{return Candidate{},false}
 for _,c:=range v.Contracts{if c.Published&&c.Operation==op&&c.Path==path{
  raw,_:=json.Marshal(c);digest:=sha256.Sum256(raw)
  candidate:=Candidate{Operation:op,Path:path,Document:c.Document,Flags:c.Flags,CapturedAt:s.FetchedAt.UTC(),StructureHash:hex.EncodeToString(digest[:]),SharedCommit:s.Commit}
  return candidate,candidate.Valid(now)
 }}
 return Candidate{},false
}
// Published entries are local test candidates, never executable updates.
func(g *GitHubClient) SharedRegistry(ctx context.Context,now time.Time)(SharedSnapshot,ProposalResult){
 sha,result:=g.MainSHA(ctx);if result.State!=""{return SharedSnapshot{},result}
 var file struct{Encoding string `json:"encoding"`;Content string `json:"content"`;SHA string `json:"sha"`;Type string `json:"type"`}
 r:=g.call(ctx,"GET","/contents/"+SharedRegistryPath+"?ref="+sha,nil,&file)
 if !r.ok(){return SharedSnapshot{},r.failure(false)}
 b,e:=base64.StdEncoding.DecodeString(file.Content)
 if e!=nil||len(b)>maxSharedRegistry||file.Encoding!="base64"||file.Type!="file"||!gitSHA.MatchString(file.SHA){return SharedSnapshot{},ProposalResult{State:"blocked",Reason:"registry_invalid"}}
 h:=sha1.New();fmt.Fprintf(h,"blob %d%c",len(b),byte(0));h.Write(b)
 if hex.EncodeToString(h.Sum(nil))!=file.SHA{return SharedSnapshot{},ProposalResult{State:"blocked",Reason:"registry_invalid"}}
 v,e:=ParseSharedRegistry(b);if e!=nil{return SharedSnapshot{},ProposalResult{State:"blocked",Reason:"registry_invalid"}}
 return SharedSnapshot{Commit:sha,FetchedAt:now.UTC(),Registry:v},ProposalResult{}
}
