package shell

import "testing"

func TestSimpleCommand(t *testing.T) {
	for _, cmd := range []string{"ls -la", "grep ERROR app.log", "git status", "kubectl get pods -A", "kubectl logs pod -n test --tail=5", "aws eks list-clusters --region us-west-2", "custom-tool inspect resource", "docker ps"} {
		if !SimpleCommand(cmd) {
			t.Errorf("unexpected confirmation for %q", cmd)
		}
	}
	for _, cmd := range []string{"", "  ", "/bin/ls", "./tool info", "A=1 tool", "rm file", "git reset --hard", "git status --output=file", "kubectl delete pod foo", "kubectl edit deploy foo", "kubectl get pods --field-selector=status.count>0", "ls > out", "cat file | sh", "ls; rm x", "ls $(touch x)", "awk 'BEGIN {system(1)}'", "sudo ls", "ls && pwd", "ls\npwd", "tool --force=true", "find . -delete"} {
		if SimpleCommand(cmd) {
			t.Errorf("unsafe automatic execution: %q", cmd)
		}
	}
}

func TestRiskyOperationsRequireReview(t *testing.T) {
	for _, command := range []string{"git push origin main -f", "git push origin main", "kill -9 123", "dd if=in of=out", "tool scale service --replicas=0", "tool -f file", "tool -rf path", "tool --force-with-lease=main", "tool PATCH resource", "tool restart service"} {
		if SimpleCommand(command) {
			t.Errorf("expected review for %q", command)
		}
	}
}
