package instagram

import (
 "context"
 "errors"
 "net"
)

// ClassifyAutopilotError never exposes upstream strings. An error that could
// mean either a changed contract or a privacy/identity restriction remains
// unconfirmed. The result describes evidence, not authorization to repair.
func ClassifyAutopilotError(e error,semantic bool)string{
 if e==nil{if semantic{return "semantic_ok"};return "response_ok"}
 switch{
 case errors.Is(e,ErrRate):return "rate_limit"
 case errors.Is(e,ErrAuth):return "auth"
 case errors.Is(e,ErrRecipient),errors.Is(e,ErrUsername),errors.Is(e,ErrValidationPostReference):return "identity_mismatch"
 case errors.Is(e,ErrValidationPostRequired):return "empty_data"
 case errors.Is(e,context.Canceled):return "cancelled"
 case errors.Is(e,context.DeadlineExceeded):return "network"
 }
 if storySchemaFallback(e)||errors.Is(e,errOwnReadShape){return "schema_drift"}
 var httpErr *upstreamHTTPError
 if errors.As(e,&httpErr){
  switch{
  case httpErr.status==401||httpErr.status==403:return "permission"
  case httpErr.status==429:return "rate_limit"
  case httpErr.status>=500:return "upstream_outage"
  default:return "other"
  }
 }
 var networkErr net.Error
 if errors.As(e,&networkErr){return "network"}
 if semantic||errors.Is(e,ErrDrift){return "semantic_unconfirmed"}
 return "other"
}
