// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/discorgento/ouija/internal/workspace/plugins"
	"github.com/discorgento/ouija/internal/workspace/plugins/changes"
	"github.com/discorgento/ouija/internal/workspace/plugins/docker"
	"github.com/discorgento/ouija/internal/workspace/plugins/files"
	"github.com/discorgento/ouija/internal/workspace/plugins/liber"
)

// answerFor is how long a scene waits for the next answer a plugin asked for: more
// than git takes, and less than the two seconds after which an open card asks again.
const answerFor = 1500 * time.Millisecond

// resolve has the plugins take the answers to cmd, and to what they ask in turn,
// until only timers are left.
func resolve(w *workspace, cmd tea.Cmd) {
	answers, pending := make(chan tea.Msg, 64), 0
	ask := func(c tea.Cmd) {
		if c != nil {
			pending++
			go func() { answers <- c() }()
		}
	}
	ask(cmd)
	for pending > 0 {
		select {
		case msg := <-answers:
			pending--
			switch msg := msg.(type) {
			case tea.BatchMsg:
				for _, c := range msg {
					ask(c)
				}
			case plugins.Msg:
				ask(w.deliver(msg))
			}
		case <-time.After(answerFor):
			return
		}
	}
}

// key presses letters and waits for what comes of each.
func (s *stage) key(letters ...string) {
	for _, l := range letters {
		_, cmd := s.w.Update(tea.KeyPressMsg{Code: []rune(l)[0], Text: l})
		resolve(s.w, cmd)
	}
}

// write types text into the field of the open card; what it asks comes at the end.
func (s *stage) write(text string) {
	var all []tea.Cmd
	for _, r := range text {
		k := tea.KeyPressMsg{Code: r, Text: string(r)}
		if r == '\n' {
			k = keyEnter
		}
		_, cmd := s.w.Update(k)
		all = append(all, cmd)
	}
	resolve(s.w, tea.Batch(all...))
}

// shot is the screen with the credit at rest.
func (s *stage) shot() string {
	_ = s.w.View() // the credit starts its effect the first time it shows
	s.w.creditAt = time.Time{}
	return s.w.View().Content
}

const shopTotal = `import { Item } from './item'

const FREE_SHIPPING = 50

export function total(items: Item[]) {
  const sum = items.reduce(add, 0)
  const fee = sum > FREE_SHIPPING ? 0 : 5
  return sum + fee
}

function add(sum: number, item: Item) {
  return sum + item.price
}
`

const shopTotalBefore = `import { Item } from './item'

export function total(items: Item[]) {
  const sum = items.reduce(add, 0)
  return sum + 5
}

function add(sum: number, item: Item) {
  return sum + item.price
}
`

// shop makes a repository of the online store, with a history and what claude
// changed in it.
func shop(t *testing.T, root string) {
	t.Helper()
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_SYSTEM", os.DevNull)
	for _, who := range []string{"AUTHOR", "COMMITTER"} {
		t.Setenv("GIT_"+who+"_NAME", "Ada")
		t.Setenv("GIT_"+who+"_EMAIL", "ada@example.com")
	}
	git := func(ago time.Duration, args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = root
		at := time.Now().Add(-ago).Format(time.RFC3339)
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_DATE="+at, "GIT_COMMITTER_DATE="+at)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	add := func(path, text string) {
		t.Helper()
		write(t, filepath.Join(root, filepath.FromSlash(path)), text)
	}
	const day = 24 * time.Hour
	git(0, "init", "-q", "-b", "main")
	git(0, "symbolic-ref", "HEAD", "refs/heads/main")
	add("package.json", "{\n  \"name\": \"online-store\",\n  \"private\": true\n}\n")
	add("README.md", "# online-store\n\nA small shop. Run `npm test` before a push.\n")
	git(9*day, "add", ".")
	git(9*day, "commit", "-qm", "chore: first commit")
	add("src/cart/item.ts", "export interface Item {\n  name: string\n  price: number\n}\n")
	add("src/cart/total.ts", shopTotalBefore)
	git(6*day, "add", ".")
	git(6*day, "commit", "-qm", "feat: cart total")
	git(0, "checkout", "-qb", "feat/checkout")
	add("src/checkout/pay.ts", "export const pay = () => {}\n")
	git(4*day, "add", ".")
	git(4*day, "commit", "-qm", "feat: checkout page")
	git(0, "checkout", "-q", "main")
	add("tests/total.test.ts", "test('adds the shipping', () => {\n  expect(total([item(10)])).toBe(15)\n})\n")
	git(3*day, "add", ".")
	git(3*day, "commit", "-qm", "test: cover the cart total")
	git(2*day, "merge", "-q", "--no-ff", "-m", "merge feat/checkout", "feat/checkout")
	git(0, "checkout", "-qb", "feat/free-shipping")
	add("docs/cart.md", "# Cart\n")
	git(3*time.Hour, "add", ".")
	git(3*time.Hour, "commit", "-qm", "docs: describe the cart")

	add("src/cart/total.ts", shopTotal)
	add("tests/total.test.ts", "test('adds the shipping', () => {\n  expect(total([item(10)])).toBe(15)\n})\n\ntest('ships for free over $50', () => {\n  expect(total([item(60)])).toBe(60)\n})\n")
	add("docs/shipping.md", "# Shipping\n\nOrders over $50 ship for free.\n")
}

// fakeDocker puts a docker command on the PATH that tells of made-up containers.
func fakeDocker(t *testing.T) {
	t.Helper()
	const script = `#!/bin/sh
case "$1" in
ps) printf '%b' 'a1\tshop-api-1\trunning\tUp 2 hours (healthy)\t0.0.0.0:8080->8080/tcp\tonline-store-api\tonline-store\tapi\na2\tshop-db-1\trunning\tUp 2 hours\t0.0.0.0:5432->5432/tcp\tpostgres:18\tonline-store\tdb\na3\tshop-web-1\trunning\tUp 2 hours\t0.0.0.0:3000->3000/tcp\tonline-store-web\tonline-store\tweb\na4\tmailpit\texited\tExited (0) 3 days ago\t\taxllent/mailpit\t\t\n' ;;
logs) printf '%s\n' 'listening on :8080' 'GET /cart 200 12ms' 'POST /checkout 201 48ms' 'warn: slow query on orders 310ms' 'GET /cart 200 9ms' 'GET /products 200 14ms' 'error: card declined for order 1042' 'POST /checkout 402 51ms' 'GET /cart 200 8ms' ;;
esac
`
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "docker"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("DOCKER_HOST", "unix:///var/run/docker.sock")
}

// atWork is the busy stage over a real repository and made-up containers, so that
// the buttons of the plugins count what there is.
func atWork(t *testing.T) *stage {
	t.Helper()
	if runtime.GOOS != "windows" { // the made-up docker is a shell script
		fakeDocker(t)
	}
	s := busy(t)
	shop(t, filepath.Join(s.home, "code", "online-store"))
	s.w.plugins = []plugins.Plugin{s.w.plugins[0], files.New(), changes.New(), docker.New(), liber.New()}
	resolve(s.w, s.w.afterPlugins())
	return s
}

// TestPluginScreens writes the stills of the plugins, each open over the same
// work, and of Limbo.
func TestPluginScreens(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the made-up docker is a shell script")
	}
	dir := scenesDir(t)
	for _, scene := range []struct {
		name, want string
		play       func(s *stage)
	}{
		{"workspace-plugins", "Review and commit", func(s *stage) { s.key("w") }},
		{"workspace-files", "FREE_SHIPPING", func(s *stage) {
			s.key("e")
			s.write("total.ts")
		}},
		{"workspace-changes", "Commit 1 file", func(s *stage) { s.key("g", "j", " ") }},
		{"workspace-docker", "card declined", func(s *stage) { s.key("D") }},
		{"workspace-liber", "coupon", func(s *stage) {
			s.key("B")
			s.write("- ask codex about the 50\n- coupon code next\n- token expires on friday")
		}},
		{"workspace-limbo", "website", func(s *stage) {
			press(s.w, keyDown)
			s.key("o", "O")
		}},
	} {
		t.Run(scene.name, func(t *testing.T) {
			s := atWork(t)
			press(s.w, keyCtrlQ)
			scene.play(s)
			content := s.shot()
			if !strings.Contains(ansi.Strip(content), scene.want) {
				t.Errorf("no %q in\n%s", scene.want, ansi.Strip(content))
			}
			writeScene(t, filepath.Join(dir, scene.name+".ans"), content)
		})
	}
}
