package instagram

import (
 "strings"
 "testing"
 "encoding/json"
 "errors"
)

func TestGraphQLDiagnosticPrivacyAndCategory(t *testing.T){
 raw:=Object{"errors":[]any{Object{"message":"PRIVATE_TOKEN","code":json.Number("1357006"),"extensions":Object{"error_subcode":"321","code":"PRIVATE_CODE"}}}}
 cause:=classifySocialGraphQLError(raw)
 e:=withGraphQLDiagnostic(cause,raw,postActionReadProfile.Name,Object{"shortcode":"SECRET_POST"})
 if SocialErrorCategory(e)!="GRAPHQL_REJECTED"||!errors.Is(e,ErrDrift){t.Fatal(e)}
 s:=GraphQLDiagnosticSummary(e)
 if !strings.Contains(s,"321,1357006")||!strings.Contains(s,"shortcode present: true"){t.Fatal(s)}
 for _,private:=range []string{"PRIVATE","SECRET_POST"}{if strings.Contains(s,private)||strings.Contains(e.Error(),private){t.Fatal("private value leaked")}}
}
