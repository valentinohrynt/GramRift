package instagram

import (
 "bytes"
 "encoding/json"
 "io"
 "mime/multipart"
 "reflect"
 "strconv"
 "strings"
)

// Shared framing parser: raw chunks remain in memory and never enter the
// capture report. Callers impose their own body and chunk limits.
func decodeResponseChunks(body []byte,limit,maxChunks int)(format string,chunks []any,issue string){
 if len(body)>limit{return "",nil,"capture_limit"}
 body=bytes.TrimSpace(body);if len(body)==0{return "",nil,"empty_body"}
 parse:=func(raw []byte)bool{
  raw=bytes.TrimSpace(bytes.TrimPrefix(bytes.TrimSpace(raw),[]byte("for (;;);")))
  d:=json.NewDecoder(bytes.NewReader(raw));d.UseNumber()
  for{
   var v any;e:=d.Decode(&v)
   if e==io.EOF{return true}
   if e!=nil||len(chunks)>=maxChunks{return false}
   switch v.(type){case map[string]any,[]any:default:return false}
   chunks=append(chunks,v)
  }
 }
 if bytes.HasPrefix(body,[]byte("--")){
  line:=bytes.IndexByte(body,'\n');if line<0||line>74{return "",nil,"unsupported_response"}
  boundary:=strings.TrimSpace(string(body[2:line]));if boundary==""||len(boundary)>70{return "",nil,"unsupported_response"}
  reader:=multipart.NewReader(bytes.NewReader(body),boundary)
  for count:=0;;count++{
   p,e:=reader.NextPart();if e==io.EOF{break};if e!=nil||count>=maxChunks{return "",nil,"unsupported_response"}
   b,e:=io.ReadAll(io.LimitReader(p,int64(limit)+1));p.Close()
   if e!=nil||len(b)>limit||!parse(b){return "",nil,"unsupported_response"}
  }
  format="multipart"
 }else{
  if !parse(body){return "",nil,"unsupported_response"}
  format="json";if len(chunks)>1{format="ndjson"}
 }
 if len(chunks)==0{return "",nil,"empty_body"}
 return format,chunks,""
}

// Only compiled read adapters use this decoder. Mutations continue to use
// their existing acknowledgement contracts. Unknown/incomplete patches fail
// closed; no patch can replace an already-observed non-null scalar or identity.
func decodeGraphQLRead(body []byte)(Object,error){
 _,chunks,issue:=decodeResponseChunks(body,16<<20,64);if issue!=""{return nil,ErrDrift}
 first,ok:=chunks[0].(map[string]any);if !ok{return nil,ErrDrift}
 if len(chunks)==1&&first["incremental"]==nil&&first["path"]==nil&&first["hasNext"]!=true{return first,nil}
 result:=Object{}
 var data any
 seenContinuation:=false
 pending:=false
 for _,chunk:=range chunks{
  m,ok:=chunk.(map[string]any);if !ok{return nil,ErrDrift}
  if m["error"]!=nil||m["errors"]!=nil{return m,nil}
  if next,exists:=m["hasNext"];exists{
   b,ok:=next.(bool);if !ok{return nil,ErrDrift};seenContinuation=true;pending=b
  }
  if m["path"]!=nil{
   if !applyReadPatch(&data,m){return nil,ErrDrift}
  }else if d,ok:=m["data"];ok{
   merged,valid:=mergeReadValue(data,d,0);if !valid{return nil,ErrDrift};data=merged
  }
  if inc,ok:=m["incremental"];ok{
   patches,valid:=inc.([]any);if !valid||len(patches)>128{return nil,ErrDrift}
   for _,p:=range patches{
    patch,ok:=p.(map[string]any);if !ok||!applyReadPatch(&data,patch){return nil,ErrDrift}
   }
  }
  if ext:=m["extensions"];ext!=nil&&result["extensions"]==nil{result["extensions"]=ext}
  // Unknown envelope keys are not interpreted as response data.
  for k:=range m{
   switch k{case "data","incremental","path","label","extensions","hasNext","items":default:return nil,ErrDrift}
  }
 }
 if seenContinuation&&pending{return nil,ErrDrift}
 if _,ok:=data.(map[string]any);!ok{return nil,ErrDrift}
 result["data"]=data
 return result,nil
}

func mergeReadValue(old,incoming any,depth int)(any,bool){
 if depth>32{return nil,false}
 if old==nil{return incoming,true}
 if incoming==nil{return old,true}
 if a,ok:=old.(map[string]any);ok{
  b,ok:=incoming.(map[string]any);if !ok{return nil,false}
  for k,v:=range b{merged,valid:=mergeReadValue(a[k],v,depth+1);if !valid{return nil,false};a[k]=merged}
  return a,true
 }
 if a,ok:=old.([]any);ok{
  b,ok:=incoming.([]any);if !ok||len(a)!=len(b){return nil,false}
  for i,v:=range b{merged,valid:=mergeReadValue(a[i],v,depth+1);if !valid{return nil,false};a[i]=merged}
  return a,true
 }
 return old,reflect.DeepEqual(old,incoming)
}

func applyReadPatch(root *any,p map[string]any)bool{
 if p["error"]!=nil||p["errors"]!=nil{return false}
 path,ok:=p["path"].([]any);if !ok||len(path)>16{return false}
 value,hasData:=p["data"];items,hasItems:=p["items"]
 if hasData==hasItems{return false}
 if hasItems{
  list,ok:=items.([]any);if !ok||len(list)>1024||len(path)==0{return false}
  index,ok:=readPatchIndex(path[len(path)-1]);if !ok{return false}
  return modifyReadPath(root,path[:len(path)-1],func(v any)(any,bool){
   a,ok:=v.([]any);if !ok||index!=len(a)||len(a)+len(list)>10000{return nil,false};return append(a,list...),true
  })
 }
 return modifyReadPath(root,path,func(v any)(any,bool){return mergeReadValue(v,value,0)})
}
func readPatchIndex(v any)(int,bool){
 n,ok:=v.(json.Number);if !ok{return 0,false}
 i,e:=strconv.Atoi(string(n));return i,e==nil&&i>=0&&i<=10000
}
func modifyReadPath(root *any,path []any,fn func(any)(any,bool))bool{
 if len(path)==0{v,ok:=fn(*root);if ok{*root=v};return ok}
 switch v:=(*root).(type){
 case map[string]any:
  k,ok:=path[0].(string);if !ok||k==""||len(k)>128{return false}
  child,exists:=v[k];if !exists&&len(path)>1{return false}
  if !modifyReadPath(&child,path[1:],fn){return false};v[k]=child;return true
 case []any:
  i,ok:=readPatchIndex(path[0]);if !ok||i>=len(v){return false}
  child:=v[i];if !modifyReadPath(&child,path[1:],fn){return false};v[i]=child;return true
 default:return false
 }
}
