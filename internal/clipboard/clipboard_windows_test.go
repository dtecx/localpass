package clipboard

import (
	"bufio"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

const secret = "Zażółć-42!"

// The tests check the clipboard from PowerShell, so they see what any other
// program would get. They replace what the user has copied, so they run only
// on request: set LOCALPASS_TEST_CLIPBOARD=1.
func TestMain(m *testing.M) {
	if os.Getenv("LOCALPASS_TEST_CLIPBOARD") == "" {
		println("clipboard tests skipped: set LOCALPASS_TEST_CLIPBOARD=1 to run them")
		return
	}
	m.Run()
}

func powershell(t *testing.T, script string) string {
	t.Helper()
	script = "[Console]::OutputEncoding = [Text.Encoding]::UTF8; Add-Type -AssemblyName System.Windows.Forms; " + script
	out, err := exec.Command("powershell", "-NoProfile", "-STA", "-Command", script).CombinedOutput()
	if err != nil {
		t.Fatalf("powershell: %v\n%s", err, out)
	}
	return strings.TrimSpace(string(out))
}

func pasted(t *testing.T) string {
	t.Helper()
	return powershell(t, "[System.Windows.Forms.Clipboard]::GetText()")
}

func copySecret(t *testing.T, c *Clipboard, ttl time.Duration) {
	t.Helper()
	if err := c.Copy(secret, ttl); err != nil {
		t.Fatal(err)
	}
}

func TestOtherProgramsCanPasteTheSecret(t *testing.T) {
	var c Clipboard
	copySecret(t, &c, time.Minute)

	if got := pasted(t); got != secret {
		t.Errorf("pasted %q, want %q", got, secret)
	}
	// Windows leaves out of the clipboard history (Win+V) and of the cloud
	// clipboard everything that carries this format.
	formats := powershell(t, "[System.Windows.Forms.Clipboard]::GetDataObject().GetFormats()")
	if !strings.Contains(formats, "ExcludeClipboardContentFromMonitorProcessing") {
		t.Errorf("the secret would be kept in the clipboard history; formats: %q", formats)
	}
}

func TestSecretDisappearsAfterItsTime(t *testing.T) {
	var c Clipboard
	copySecret(t, &c, 50*time.Millisecond)
	time.Sleep(200 * time.Millisecond)

	if got := pasted(t); got != "" {
		t.Errorf("pasted %q after the time was up", got)
	}
}

func TestSomethingCopiedLaterIsLeftAlone(t *testing.T) {
	var c Clipboard
	copySecret(t, &c, time.Second)
	powershell(t, "[System.Windows.Forms.Clipboard]::SetText('shopping list')")
	time.Sleep(time.Second)

	if err := c.Clear(); err != nil {
		t.Fatal(err)
	}

	if got := pasted(t); got != "shopping list" {
		t.Errorf("pasted %q, want the text copied later", got)
	}
}

func TestClearRemovesTheSecretAtOnce(t *testing.T) {
	var c Clipboard
	copySecret(t, &c, time.Minute)

	if err := c.Clear(); err != nil {
		t.Fatal(err)
	}

	if got := pasted(t); got != "" {
		t.Errorf("pasted %q after Clear", got)
	}
}

func TestCopyingAgainRestartsTheTime(t *testing.T) {
	var c Clipboard
	copySecret(t, &c, 300*time.Millisecond)
	copySecret(t, &c, time.Minute)
	time.Sleep(500 * time.Millisecond)

	if got := pasted(t); got != secret {
		t.Errorf("pasted %q: the time of the first copy cleared the second one", got)
	}
}

// Windows locks the clipboard only for a program that opens it with a window,
// as most programs do, so the test starts one.
func TestSecretIsRemovedEvenIfTheClipboardWasBusy(t *testing.T) {
	holder := exec.Command("powershell", "-NoProfile", "-Command", `
		Add-Type -AssemblyName System.Windows.Forms
		$window = New-Object System.Windows.Forms.Form
		$api = Add-Type -PassThru -Name Api -MemberDefinition '
			[DllImport("user32.dll")] public static extern bool OpenClipboard(IntPtr window);
			[DllImport("user32.dll")] public static extern bool CloseClipboard();'
		"ready"
		[void][Console]::ReadLine()
		$api::OpenClipboard($window.Handle)
		Start-Sleep -Seconds 2
		[void]$api::CloseClipboard()`)
	stdin, err := holder.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	stdout, err := holder.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := holder.Start(); err != nil {
		t.Fatal(err)
	}
	lines := bufio.NewScanner(stdout)
	lines.Scan() // ready

	var c Clipboard
	copySecret(t, &c, 300*time.Millisecond)
	stdin.Write([]byte("\n"))
	if lines.Scan(); lines.Text() != "True" {
		t.Fatalf("the other process could not open the clipboard: %q", lines.Text())
	}
	if err := holder.Wait(); err != nil {
		t.Fatal(err)
	}
	time.Sleep(1200 * time.Millisecond)

	if got := pasted(t); got != "" {
		t.Errorf("pasted %q: the program gave up on removing the secret", got)
	}
}
