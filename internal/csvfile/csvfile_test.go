package csvfile

import (
	"bytes"
	"errors"
	"reflect"
	"slices"
	"testing"

	"localpass/internal/vault"
)

func TestFilesFromOtherPrograms(t *testing.T) {
	github := vault.Fields{Kind: vault.Login, Title: "GitHub", URL: "https://github.com", Username: "octocat", Password: "s3,cret\"!"}
	noTitle := github
	noTitle.Title = "github.com"
	complete := github
	complete.Folder, complete.Notes, complete.TOTP, complete.Favorite = "Work", "first line\nsecond line", "JBSWY3DPEHPK3PXP", true
	inFolder := complete
	inFolder.Favorite = false

	tests := []struct {
		program, file string
		want          vault.Fields
	}{
		{"Chrome and Edge", "name,url,username,password,note\n" +
			"GitHub,https://github.com,octocat,\"s3,cret\"\"!\",\n", github},
		{"Firefox", "\"url\",\"username\",\"password\",\"httpRealm\",\"formActionOrigin\",\"guid\",\"timeCreated\",\"timeLastUsed\",\"timePasswordChanged\"\r\n" +
			"\"https://github.com\",\"octocat\",\"s3,cret\"\"!\",,\"https://github.com\",\"{5f3c}\",\"1700000000000\",\"1700000000000\",\"1700000000000\"\r\n", noTitle},
		{"Bitwarden", "folder,favorite,type,name,notes,fields,reprompt,login_uri,login_username,login_password,login_totp\n" +
			"Work,1,login,GitHub,\"first line\nsecond line\",,0,https://github.com,octocat,\"s3,cret\"\"!\",JBSWY3DPEHPK3PXP\n", complete},
		{"KeePassXC", "\"Group\",\"Title\",\"Username\",\"Password\",\"URL\",\"Notes\",\"TOTP\",\"Icon\",\"Last Modified\",\"Created\"\n" +
			"\"Work\",\"GitHub\",\"octocat\",\"s3,cret\"\"!\",\"https://github.com\",\"first line\nsecond line\",\"JBSWY3DPEHPK3PXP\",\"0\",\"2026-01-01T00:00:00Z\",\"2026-01-01T00:00:00Z\"\n", inFolder},
		{"LastPass", "url,username,password,totp,extra,name,grouping,fav\n" +
			"https://github.com,octocat,\"s3,cret\"\"!\",JBSWY3DPEHPK3PXP,\"first line\nsecond line\",GitHub,Work,1\n", complete},
		{"a file saved with a byte order mark", "\ufeff\"name\",\"url\",\"username\",\"password\"\n" +
			"GitHub,https://github.com,octocat,\"s3,cret\"\"!\"\n", github},
	}
	for _, tt := range tests {
		got, err := Read([]byte(tt.file))
		if err != nil || !slices.Equal(got, []vault.Fields{tt.want}) {
			t.Errorf("%s: %+v, %v\nwant %+v", tt.program, got, err, tt.want)
		}
	}
}

func TestEveryEntryGetsATitle(t *testing.T) {
	got, err := Read([]byte("url,username,password\nhttps://www.example.com/login,jan,a\n,jan,b\n,,c\n"))
	if err != nil {
		t.Fatal(err)
	}
	var titles []string
	for _, f := range got {
		titles = append(titles, f.Title)
	}
	if want := []string{"www.example.com", "jan", "No title"}; !slices.Equal(titles, want) {
		t.Errorf("titles = %q, want %q", titles, want)
	}
}

func TestUnknownKindBecomesALogin(t *testing.T) {
	got, err := Read([]byte("type,name,password\nsshKey,Server,a\nnote,Recipe,\n"))
	if err != nil || got[0].Kind != vault.Login || got[1].Kind != vault.Note {
		t.Errorf("Read = %+v, %v", got, err)
	}
}

func TestOwnFileKeepsEveryField(t *testing.T) {
	all := vault.Fields{
		Kind: vault.Card, Title: "Visa", Folder: "Bank", Favorite: true, Username: "Jan Nowak", Password: "=1+1", TOTP: "GEZDGNBV",
		URL: "https://bank.example", Number: "4111 1111", Expires: "09/29", Code: "377", PIN: "0042", Notes: "Zażółć,\n\"gęślą\"",
	}
	for i, v := 0, reflect.ValueOf(all); i < v.NumField(); i++ {
		if v.Field(i).IsZero() {
			t.Fatalf("give %s a value, or this test cannot see that it is lost", v.Type().Field(i).Name)
		}
	}
	list := []vault.Fields{all, {Kind: vault.Note, Title: "Empty"}}

	var file bytes.Buffer
	if err := Write(&file, list); err != nil {
		t.Fatal(err)
	}

	if got, err := Read(file.Bytes()); err != nil || !slices.Equal(got, list) {
		t.Errorf("read back %+v, %v\nwant %+v", got, err, list)
	}
}

func TestFilesThatCannotBeImported(t *testing.T) {
	for name, tt := range map[string]struct {
		file string
		want error
	}{
		"empty":                   {"", ErrColumns},
		"no names of the columns": {"GitHub,https://github.com,octocat,s3cret\n", ErrColumns},
		"other separator":         {"name;url;username;password\nGitHub;https://github.com;octocat;s3cret\n", ErrColumns},
		"Polish letters in the old Windows encoding": {"name,password\nZa\xbf\xf3\xb3\xe6,a\n", ErrEncoding},
	} {
		if got, err := Read([]byte(tt.file)); !errors.Is(err, tt.want) {
			t.Errorf("%s: %+v, %v, want %v", name, got, err, tt.want)
		}
	}

	// A shifted column would put passwords into another field.
	if got, err := Read([]byte("name,username,password\nGitHub,s3cret\n")); err == nil {
		t.Errorf("a line with a missing column was read as %+v", got)
	}
}
