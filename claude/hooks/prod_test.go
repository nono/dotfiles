package main

import (
	"strings"
	"testing"
)

func TestProdBlocks(t *testing.T) {
	cases := map[string]string{
		"rm":                 "ssh stef-vitry rm -rf /tmp/x",
		"quoted rm":          "ssh stef-vitry 'rm -rf /tmp/x'",
		"user@host":          "ssh bmichel@stef-vitry 'rm x'",
		"ssh:// url":         "ssh ssh://bmichel@stef-vitry:22 'rm x'",
		"fqdn":               "ssh stef-vitry.example.com 'rm x'",
		"option before host": "ssh -q -p 22 stef-vitry 'rm x'",
		"option after host":  "ssh stef-vitry -t 'rm x'",
		"second command":     "ssh stef-vitry 'ls; rm x'",
		"in a pipe":          "ssh stef-vitry 'ls | xargs rm'",
		"in a substitution":  "ssh stef-vitry 'echo $(rm x)'",
		"redirect":           "ssh stef-vitry 'ls > /tmp/x'",
		"append":             "ssh stef-vitry 'ls >> /tmp/x'",
		"redirect on a loop": "ssh stef-vitry 'for f in a; do echo $f; done > /tmp/x'",
		"no command":         "ssh stef-vitry",
		"shell":              "ssh stef-vitry bash",
		"sudo shell":         "ssh stef-vitry sudo -i",
		"sudo rm":            "ssh stef-vitry sudo rm x",
		"sudo bash -c":       "ssh stef-vitry sudo bash -c 'ls'",
		"path command":       "ssh stef-vitry /tmp/ls",
		"local expansion":    `ssh stef-vitry "cat $FILE"`,

		"port forward":              "ssh -L 5432:localhost:5432 stef-vitry sleep 60",
		"-N":                        "ssh -N stef-vitry",
		"-o RemoteCommand":          "ssh -o RemoteCommand=rm stef-vitry ls",
		"-F":                        "ssh -F /tmp/cfg stef-vitry ls",
		"systemctl restart":         "ssh stef-vitry sudo systemctl restart nginx",
		"docker rm":                 "ssh stef-vitry docker rm x",
		"docker compose down":       "ssh stef-vitry docker compose down",
		"git -c":                    "ssh stef-vitry git -c core.pager=x log",
		"git checkout":              "ssh stef-vitry git checkout .",
		"journalctl vacuum":         "ssh stef-vitry journalctl --vacuum-time=1d",
		"find -delete":              "ssh stef-vitry find /tmp -delete",
		"find -exec":                "ssh stef-vitry find /tmp -exec rm {} +",
		"sort -o":                   "ssh stef-vitry sort -o /tmp/x /etc/hosts",
		"uniq output":               "ssh stef-vitry uniq in out",
		"date -s":                   "ssh stef-vitry date -s now",
		"hostname set":              "ssh stef-vitry hostname foo",
		"dmesg -c":                  "ssh stef-vitry dmesg -c",
		"watch":                     "ssh stef-vitry watch ls",
		"wrapped ssh":               "timeout 5 ssh stef-vitry rm x",
		"ssh in bash -c":            "bash -c 'ssh stef-vitry rm x'",
		"hop":                       "ssh other ssh stef-vitry rm x",
		"xargs feeds the command":   "echo rm x | xargs ssh stef-vitry",
		"scp to":                    "scp file stef-vitry:/tmp/",
		"rsync to":                  "rsync -a dir/ bmichel@stef-vitry:/tmp/dir/",
		"rsync remove source":       "rsync --remove-source-files stef-vitry:/tmp/x .",
		"sftp":                      "sftp stef-vitry",
		"docker host":               "DOCKER_HOST=ssh://stef-vitry docker rm x",
		"git push":                  "git push stef-vitry:repo main",
		"sudo -s":                   "ssh stef-vitry sudo -s",
		"unparsable remote script":  "ssh stef-vitry 'ls ('",
		"time -o":                   "ssh stef-vitry command time -o /etc/x ls",
		"remote curl PUT":           `ssh stef-vitry 'curl -s -X PUT -d "{}" localhost:8125/api/v0.1/scheduling/enabled'`,
		"remote curl -XPOST":        "ssh stef-vitry 'curl -sXPOST localhost:8125/x'",
		"remote curl data":          "ssh stef-vitry 'curl -s --data-binary @f localhost:8125/x'",
		"remote curl json":          "ssh stef-vitry 'curl --json {} localhost:8125/x'",
		"remote curl form":          "ssh stef-vitry 'curl -F a=b localhost:8125/x'",
		"remote curl upload":        "ssh stef-vitry 'curl -T f localhost:8125/x'",
		"remote curl config":        "ssh stef-vitry 'curl -K cfg localhost:8125/x'",
		"remote curl -o file":       "ssh stef-vitry 'curl -sk localhost/api -o /tmp/skus.json'",
		"remote curl -O":            "ssh stef-vitry 'curl -O localhost/a.json'",
		"remote curl unknown flag":  "ssh stef-vitry 'curl --zzz -d x localhost/a'",
		"remote wget":               "ssh stef-vitry 'wget localhost/a'",
		"local curl PUT":            `curl -s -X PUT -H "Content-Type: application/json" -d '{"enabled":true}' http://stef-services:8125/api/v0.1/scheduling/enabled`,
		"local curl DELETE":         "curl -X DELETE https://stef-services/api/x",
		"local curl POST no scheme": "curl -d x stef-services:8125/api/x",
		"local curl by IP":          "curl -d x http://100.85.14.88:8125/api/x",
		"local tool with URL":       "restock-bench load --ws-url http://stef-services:8124",
		"local wget":                "wget -q -O- --post-data x http://stef-services:8125/x",
		"ssh stef-services":         "ssh stef-services rm x",
		"URL in a variable":         `B=http://stef-vitry:8125; curl -X PUT -d x "$B/api/x"`,
		"curl --next":               "curl -G http://stef-vitry:8125/a --next -d x http://stef-vitry:8125/b",
		"curl bare host":            "curl -X POST stef-vitry/api/x",
		"curl abbreviation":         "curl --req POST http://stef-vitry:8125/x",
		"curl -Q":                   "curl -Q 'rm /x' sftp://stef-vitry/",
		"curl -:":                   "curl http://stef-vitry/a -: -d x http://stef-vitry/b",
	}
	for name, command := range cases {
		t.Run(name, func(t *testing.T) {
			code, stderr := runBashHook(t, command)
			if code != 2 || !strings.Contains(stderr, "stef-vitry") {
				t.Errorf("got exit %d, stderr %q; want exit 2 and the production message", code, stderr)
			}
		})
	}
}

func TestProdAllows(t *testing.T) {
	cases := map[string]string{
		"uptime":                "ssh stef-vitry uptime",
		"quoted pipeline":       "ssh stef-vitry 'ps aux | grep nginx | head -5'",
		"sudo journalctl":       "ssh -q stef-vitry sudo journalctl -u app -n 100 --no-pager",
		"systemctl status":      "ssh stef-vitry systemctl status nginx",
		"docker logs":           "ssh stef-vitry docker logs --tail 50 app",
		"compose ps":            "ssh stef-vitry docker compose ps",
		"git log":               "ssh stef-vitry git -C /srv/app log -5",
		"remote expansion":      "ssh stef-vitry 'cat $HOME/.profile'",
		"to /dev/null":          "ssh stef-vitry 'ls /x 2>/dev/null; df -h 2>&1'",
		"safe -o":               "ssh -o ConnectTimeout=5 -o BatchMode=yes stef-vitry df -h",
		"find":                  "ssh stef-vitry find /var/log -name '*.log' -mtime -1",
		"sort uniq":             "ssh stef-vitry 'cut -d\" \" -f1 /var/log/x | sort | uniq -c'",
		"scp from":              "scp stef-vitry:/var/log/app.log /tmp/",
		"rsync from":            "rsync -a stef-vitry:/var/log/ /tmp/logs/",
		"other host":            "ssh gridlab rm -rf /tmp/x",
		"ssh -G":                "ssh -G stef-vitry",
		"grep in ssh config":    "grep -n stef-vitry ~/.ssh/config",
		"local echo":            "echo stef-vitry",
		"cd then git":           "ssh stef-vitry 'cd /srv/app && git log -3'",
		"remote curl GET":       "ssh -o BatchMode=yes stef-vitry 'curl -s -m10 localhost:3100/ready; curl -sk -m5 https://localhost/assets/config/settings.json | head -c 2500'",
		"remote curl -G data":   `ssh stef-vitry 'curl -sG -m60 localhost:3100/loki/api/v1/query_range --data-urlencode "query=x" --data-urlencode "limit=5000"'`,
		"remote curl header":    `ssh stef-vitry 'curl -sk -m30 -H "X-Tenant-ID: default" https://localhost/api/v1/internal/inventory/skus -w "%{http_code}\n" -o /dev/null'`,
		"remote curl -X GET":    "ssh stef-vitry 'curl -X GET localhost/a'",
		"remote curl HEAD":      "ssh stef-vitry 'curl -sI localhost/a'",
		"local curl GET":        `curl -s "http://stef-services:8124/api/v0.2/world_states/WorkBox%20BER2%20(imported)" > /tmp/ws.json`,
		"local curl GET header": `curl -s -H "X-Tenant-ID: default" http://stef-services:8127/api/v1/internal/inventory/totes/sections`,
		"local curl dev PUT":    `curl -s -X PUT -d '{"enabled":true}' http://dijkstra:8125/api/v0.1/scheduling/enabled`,
		"local curl -o to file": "curl -s -o /tmp/a.json http://stef-services:8125/api/v0.1/restocks",
		"message with host:":    "git commit -m 'stef-vitry: block writes'",
		"pkill on other host":   "ssh gridlab 'pkill -f x'",
		"stash on other host":   "ssh gridlab 'git stash'",
		"heredoc on other host": "ssh gridlab 'cat > f <<EOF\nx\nEOF'",
	}
	for name, command := range cases {
		t.Run(name, func(t *testing.T) {
			if code, stderr := runBashHook(t, command); code != 0 {
				t.Errorf("got exit %d, stderr %q; want exit 0", code, stderr)
			}
		})
	}
}

func TestProdDynamicHost(t *testing.T) {
	code, stderr := runBashHook(t, `ssh "$HOST" ls`)
	if code != 2 || !strings.Contains(stderr, "Write the host literally") {
		t.Errorf("got exit %d, stderr %q; want exit 2 and a request for a literal host", code, stderr)
	}
}
