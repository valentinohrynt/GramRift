package main
import("testing";"net")
func TestIncomingMediaSafety(t *testing.T){
 c:=defaultIncomingMedia();if !validIncomingMedia(c)||c.Auto{t.Fatal("unsafe defaults")}
 c.MaxMB=51;if validIncomingMedia(c){t.Fatal("size accepted")}
 for _,raw:=range []string{"127.0.0.1","10.0.0.1","169.254.169.254","100.64.1.1","::1","::ffff:192.168.0.1","fc00::1","2001:db8::1"}{if publicCDNIP(net.ParseIP(raw)){t.Fatal("private address accepted",raw)}}
 if verifiedMediaType([]byte("<html>not media</html>"),"image")!=""{t.Fatal("HTML accepted")}
}
