//go:build agentapi

package agentapi

// SetWorkspaceQuota lowers the workspace memory quota for a test and
// returns the function that puts it back.
func SetWorkspaceQuota(n int64) (restore func()) {
	old := workspaceQuota
	workspaceQuota = n
	return func() { workspaceQuota = old }
}
