package instagram

import (
 "errors"
 "fmt"
 "sort"
 "strconv"
 "strings"
)

type graphQLDiagnosticError struct{
 cause error
 summary string
}
func(e *graphQLDiagnosticError) Error()string{return e.cause.Error()}
func(e *graphQLDiagnosticError) Unwrap()error{return e.cause}

// Only bounded numeric error codes and fixed diagnostic markers are
// exposed. Never surface upstream messages, IDs, paths or variable values.
func withGraphQLDiagnostic(cause error,raw Object,operation string,vars Object)error{
 if !captureOperation.MatchString(operation){return cause}
 codes:=map[int]bool{}
 add:=func(v any){
  n,e:=strconv.Atoi(Str(v));if e==nil&&n>0&&n<=9999999&&len(codes)<8{codes[n]=true}
 }
 inspect:=func(v Object){
  for _,k:=range []string{"code","error_code","error_subcode"}{add(v[k])}
  ext:=Obj(v["extensions"])
  for _,k:=range []string{"code","error_code","error_subcode"}{add(ext[k])}
 }
 add(raw["error"]);inspect(raw)
 rows,_:=raw["errors"].([]any)
 for i,v:=range rows{if i>=16{break};inspect(Obj(v))}
 inspect(Obj(raw["error"]))
 ordered:=[]int{};for n:=range codes{ordered=append(ordered,n)};sort.Ints(ordered)
 parts:=[]string{operation}
 if len(ordered)>0{ss:=[]string{};for _,n:=range ordered{ss=append(ss,strconv.Itoa(n))};parts=append(parts,"upstream codes "+strings.Join(ss,","))}else{parts=append(parts,"no numeric error code")}
 if postFlagOperation(operation){parts=append(parts,fmt.Sprintf("shortcode present: %t; provider flags: %d",Str(vars["shortcode"])!="",len(postFlags(vars))))}
 return &graphQLDiagnosticError{cause:cause,summary:strings.Join(parts," · ")}
}
func GraphQLDiagnosticSummary(e error)string{
 var detail *graphQLDiagnosticError
 if errors.As(e,&detail){return detail.summary};return ""
}
