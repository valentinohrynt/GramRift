package autopilot

import (
 "bytes"
 "encoding/json"
 "errors"
 "io"
)

// PrepareRegistryUpdate is a maintainer-only preparation step. It is not a
// validation receipt and must not be called by runtime repair or AI advice.
// The resulting file is reviewed and merged through the ordinary GitHub flow.
func PrepareRegistryUpdate(registry,proposal []byte)([]byte,error){
 v,e:=ParseSharedRegistry(registry);if e!=nil{return nil,e}
 if len(proposal)==0||len(proposal)>32*1024{return nil,errors.New("invalid proposal size")}
 var p struct{
  Version int `json:"schema_version"`
  Operation string `json:"operation"`
  Path string `json:"path"`
  Document string `json:"doc_id"`
  Flags map[string]bool `json:"read_flags,omitempty"`
  Layout string `json:"response_layout,omitempty"`
  Digest string `json:"evidence_digest"`
  Validator int `json:"validator_version"`
  Tests []string `json:"review_tests"`
  Limits []string `json:"limitations"`
 }
 d:=json.NewDecoder(bytes.NewReader(proposal));d.DisallowUnknownFields()
 if d.Decode(&p)!=nil||d.Decode(new(any))!=io.EOF||(p.Version!=2&&p.Version!=4)||p.Validator!=ValidatorVersion||!hexDigest.MatchString(p.Digest)||p.Layout!=""||!RepairAllowed(p.Operation,p.Path){return nil,errors.New("proposal requires source review or is incompatible")}
 for i,c:=range v.Contracts{if c.Operation==p.Operation&&c.Path==p.Path{
  v.Contracts[i]=SharedContract{Operation:p.Operation,Path:p.Path,Document:p.Document,Flags:p.Flags,Published:true}
  b,e:=json.MarshalIndent(v,"","  ");if e!=nil{return nil,e};if _,e=ParseSharedRegistry(b);e!=nil{return nil,e}
  return append(b,'\n'),nil
 }}
 return nil,errors.New("proposal operation not supported")
}
