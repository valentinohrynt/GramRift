package instagram

import (
 "testing"
 "github.com/chromedp/cdproto/network"
)
func TestCaptureTargetIsolation(t *testing.T){
 if captureScopedID("one",network.RequestID("1"))==captureScopedID("two",network.RequestID("1")){t.Fatal("cross-target collision")}
 if !capturePageURL(Origin+"/p/B/")||capturePageURL("https://evil.test/")||capturePageURL("http://www.instagram.com/"){t.Fatal("capture target origin")}
}
