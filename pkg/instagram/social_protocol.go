package instagram

import (
 "context"
 "encoding/json"
 "errors"
 "fmt"
 "math/big"
 "strings"
)

// Keep observed read-only social queries separate from the DM profile.
// Source references and limitations are documented in docs/API.md.
type socialReadProfile struct{Document,Name,Path string}
var storyReadProfile=socialReadProfile{"28449850404637481","PolarisStoriesV3ReelPageStandaloneQuery","/graphql/query"}
var postReadProfile=socialReadProfile{"27128499623469141","PolarisPostRootQuery","/api/graphql"}
// Observed in a browser capture. No built-in document ID: the alternative is
// usable only after an account-owned read passes the existing semantic decoder.
var postActionReadProfile=socialReadProfile{"","PolarisPostActionLoadPostQueryShortcodeQuery","/api/graphql"}

func isSocialQuery(name string)bool{return name=="PolarisProfilePageContentQuery"||name==storyDeleteProfile.Name||name==storyReplyProfile.Name||name==noteTrayProfile.Name||name==noteCreateProfile.Name||name==noteDeleteProfile.Name||name==noteActorProfile.Name||name==stickerTrayProfile.Name||name==storeStickerProfile.Name||name==savedCollectionsProfile.Name||name==storyReadProfile.Name||name==postReadProfile.Name||name==postActionReadProfile.Name||name==storyLikeProfile.Name||name==storyUnlikeProfile.Name||name==postUnlikeProfile.Name||name==postSaveProfile.Name||name==postUnsaveProfile.Name||name==postCommentProfile.Name}
func(c *Client) socialQuery(ctx context.Context,p socialReadProfile,vars Object,referer string)(Object,error){
 return c.queryAtPath(ctx,p.Document,p.Name,vars,referer,p.Path)
}
type socialProtocolError struct{category string}
func(e *socialProtocolError) Error()string{return "Instagram social protocol: "+e.category}
func(e *socialProtocolError) Unwrap()error{return ErrDrift}
func classifySocialGraphQLError(v Object)error{
 // Inspect only for fixed error markers; never return or log upstream text.
 b,_:=json.Marshal(v["errors"]);s:=strings.ToLower(string(b))
 switch{
 case strings.Contains(s,"missing_required_variable_value"):return &socialProtocolError{"GRAPHQL_REQUIRED_VARIABLE_CHANGED"}
 case strings.Contains(s,"missing_required_field_value"):return &socialProtocolError{"GRAPHQL_REQUIRED_FIELD_CHANGED"}
 case strings.Contains(s,"execution error"):return &socialProtocolError{"GRAPHQL_EXECUTION_ERROR"}
 default:return &socialProtocolError{"GRAPHQL_REJECTED"}
 }
}
func socialShortcode(id string)(string,error){
 if !ValidSocialID(id){return "",errors.New("valid media ID required")}
 pk:=strings.Split(id,"_")[0]
 n,ok:=new(big.Int).SetString(pk,10);if !ok||n.Sign()<=0||n.BitLen()>64{return "",errors.New("invalid media ID")}
 const alphabet="ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-_"
 digits:=[]byte{};base:=big.NewInt(64);rem:=new(big.Int)
 for n.Sign()>0{n.QuoRem(n,base,rem);digits=append(digits,alphabet[rem.Int64()])}
 for i,j:=0,len(digits)-1;i<j;i,j=i+1,j-1{digits[i],digits[j]=digits[j],digits[i]}
 return string(digits),nil
}
func postReadVariables(operation,code string)Object{
 v:=Object{"shortcode":code}
 if operation==postReadProfile.Name{v["__relay_internal__pv__PolarisAIGMMediaWebLabelEnabledrelayprovider"]=false}
 return v
}
func(c *Client) postWeb(ctx context.Context,id string)(Object,error){
 parts:=strings.Split(id,"_")
 account:=c.Session().AccountID
 if c.mediaIndex!=nil&&(len(parts)==1||parts[1]==account){if m,ok:=c.mediaIndex.lookup(parts[0]);ok{return c.postWebWithCode(ctx,m.PK+"_"+m.Owner,m.Code)}}
 if len(parts)==2&&parts[1]==account{
  identity,e:=c.findOwnProfileIdentity(ctx,parts[1],parts[0],"")
  if e==nil&&identity.Code!=""{return c.postWebWithCode(ctx,id,identity.Code)}
  if e!=nil&&!errors.Is(e,ErrValidationPostRequired){return nil,e}
 }
 code,e:=socialShortcode(id);if e!=nil{return nil,e};return c.postWebWithCode(ctx,id,code)
}
func(c *Client) postWebWithCode(ctx context.Context,id,code string)(Object,error){
 if (id!=""&&!ValidSocialID(id))||!validationPostToken.MatchString(code){return nil,ErrDrift}
 if c.adaptive!=nil{
  if doc:=c.adaptive.activeDocument(postActionReadProfile.Name,postActionReadProfile.Path);doc!=""{
   p:=postActionReadProfile;p.Document=doc
   raw,e:=c.socialQuery(ctx,p,postReadVariables(p.Name,code),Origin+"/p/"+code+"/")
   if e==nil{
    out,decodeErr:=decodePostWeb(raw,id,code);c.observeReadDecode(p.Name,p.Path,decodeErr)
    if decodeErr==nil{c.rememberMedia(out,c.Session().AccountID);return out,nil}
    // This is a read-only fallback. Absence or identity mismatch does not
    // establish global drift and must not automatically disable a contract.
   }else if !storySchemaFallback(e){return nil,e}
   // Never fall back after auth, throttling, transport, or ambiguous writes.
  }
 }
 raw,e:=c.socialQuery(ctx,postReadProfile,postReadVariables(postReadProfile.Name,code),Origin+"/p/"+code+"/")
 if e!=nil{return nil,e}
 out,e:=decodePostWeb(raw,id,code);c.observeReadDecode(postReadProfile.Name,postReadProfile.Path,e);if e==nil{c.rememberMedia(out,c.Session().AccountID)};return out,e
}
func decodePostWeb(raw Object,id,code string)(Object,error){
 feed:=Obj(Obj(raw["data"])["xdt_api__v1__media__shortcode__web_info"])
 if feed==nil{return nil,fmt.Errorf("%w: post GraphQL response missing",ErrDrift)}
 rows,ok:=feed["items"].([]any);if !ok{return nil,fmt.Errorf("%w: post GraphQL item list missing",ErrDrift)}
 pk:=strings.Split(id,"_")[0];requestedOwner:="";if parts:=strings.Split(id,"_");len(parts)==2{requestedOwner=parts[1]}
 var match Object
 for _,v:=range rows{
  m:=Obj(v);if m==nil||mediaRestricted(m){continue}
  identity,e:=mediaIdentity(m);if e!=nil||pk!=""&&identity.PK!=pk{continue}
  if pk==""&&identity.Code!=code{continue}
  if identity.Code!=""&&identity.Code!=code{continue}
  if requestedOwner!=""&&identity.Owner!=requestedOwner{continue}
  if match!=nil{return nil,ErrDrift};match=m
 }
 if match!=nil{return Object{"items":[]any{match}},nil}
 return nil,&socialProtocolError{"POST_UNAVAILABLE_OR_ID_MISMATCH"}
}
