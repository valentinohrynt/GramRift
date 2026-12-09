//go:build linux

package main
import("os";"strings";"strconv";"syscall")
func platformMetrics(dir string)map[string]any{
 out:=map[string]any{}
 var st syscall.Statfs_t;if syscall.Statfs(dir,&st)==nil{out["disk_total_bytes"]=uint64(st.Blocks)*uint64(st.Bsize);out["disk_available_bytes"]=uint64(st.Bavail)*uint64(st.Bsize)}
 if b,e:=os.ReadFile("/proc/loadavg");e==nil{v:=strings.Fields(string(b));if len(v)>0{if n,e:=strconv.ParseFloat(v[0],64);e==nil{out["system_load_1m"]=n}}}
 if b,e:=os.ReadFile("/proc/meminfo");e==nil{for _,line:=range strings.Split(string(b),"\n"){v:=strings.Fields(line);if len(v)<2{continue};n,e:=strconv.ParseUint(v[1],10,64);if e!=nil{continue};switch v[0]{case "MemTotal:":out["system_memory_bytes"]=n*1024;case "MemAvailable:":out["system_memory_available_bytes"]=n*1024}}}
 if b,e:=os.ReadFile("/proc/self/status");e==nil{for _,line:=range strings.Split(string(b),"\n"){v:=strings.Fields(line);if len(v)>=2&&v[0]=="VmRSS:"{if n,e:=strconv.ParseUint(v[1],10,64);e==nil{out["process_rss_bytes"]=n*1024}}}}
 return out
}
