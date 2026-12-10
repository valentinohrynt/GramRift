package instagram

import (
 "reflect"
 "regexp"
)

// Only boolean Relay provider flags with a bounded protocol-specific key
// grammar are retained. No arbitrary input, IDs, strings or tokens.
var postProviderFlag=regexp.MustCompile(`^__relay_internal__pv__Polaris[A-Za-z0-9_]{1,96}relayprovider$`)
func postFlagOperation(op string)bool{return op==postReadProfile.Name||op==postActionReadProfile.Name||op==profileInitialPostsProfile.Name||op==profilePostsProfile.Name||op==profileReelsProfile.Name}
func postFlags(vars Object)map[string]bool{
 out:=map[string]bool{}
 for k,v:=range vars{if postProviderFlag.MatchString(k){if b,ok:=v.(bool);ok{out[k]=b}}}
 if len(out)>24{return nil};return out
}
func validPostFlags(op string,flags map[string]bool)bool{
 if len(flags)==0{return true}
 if !postFlagOperation(op)||len(flags)>24{return false}
 for k:=range flags{if !postProviderFlag.MatchString(k){return false}}
 return true
}
func mergePostFlags(op string,vars Object,flags map[string]bool)Object{
 if !postFlagOperation(op)||!validPostFlags(op,flags)||len(flags)==0{return vars}
 out:=Object{};for k,v:=range vars{out[k]=v};for k,v:=range flags{out[k]=v};return out
}
func(v WebCaptureReport) ObservedReadFlags(op,path,doc string)map[string]bool{
 if !v.Complete||!postFlagOperation(op)||!adaptiveAllowed(op,path){return nil}
 var found map[string]bool
 for _,r:=range v.Records{
  if r.Operation!=op||r.Endpoint!=path||r.Document!=doc||r.HTTPStatus!=200||len(r.ReadFlags)==0||!validPostFlags(op,r.ReadFlags){continue}
  if found!=nil&&!reflect.DeepEqual(found,r.ReadFlags){return nil}
  found=r.ReadFlags
 }
 return found
}
