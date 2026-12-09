package gateway

import (
 "errors"
 "testing"
 "github.com/valentinohrynt/GramRift/pkg/instagram"
)
func TestAutoValidationStopsOnlyOnUnsafeOrUnknownErrors(t *testing.T){
 for _,e:=range []error{instagram.ErrRate,instagram.ErrAuth,errors.New("transport")}{if !stopAutoValidation(e){t.Fatal("did not stop",e)}}
 for _,e:=range []error{nil,instagram.ErrDrift,instagram.ErrRecipient,instagram.ErrValidationPostRequired}{if stopAutoValidation(e){t.Fatal("independent validation blocked",e)}}
}
