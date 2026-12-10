package autopilot

// LayoutAllowed permits only compiled, non-executable normalizers on the
// existing read allowlist. An empty layout preserves the original decoder.
// No arbitrary JSONPath, field rewriting, identity conversion or code.
func LayoutAllowed(operation,path,layout string)bool{
 if layout==""{return true}
 return RepairAllowed(operation,path)&&layout=="connection_nodes_v1"
}
