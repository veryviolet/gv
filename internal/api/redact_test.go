package api

import (
	"strings"
	"testing"
)

func TestRedactURLHidesSecretQuery(t *testing.T) {
	got := RedactURL("https://api.gitverse.ru/repos/a/b/actions/secrets/TOKEN?value=s3cret&page=1")
	if strings.Contains(got, "s3cret") {
		t.Fatalf("secret leaked: %s", got)
	}
	if !strings.Contains(got, "value=") || !strings.Contains(got, "page=1") {
		t.Fatalf("url damaged: %s", got)
	}
}

func TestRedactTextHidesSecondQueryParameter(t *testing.T) {
	got := RedactText(`see https://host/x?page=1\u0026value=s3cret`)
	if strings.Contains(got, "s3cret") {
		t.Fatalf("leaked %s", got)
	}
}

func TestRedactBodyHidesMigrationToken(t *testing.T) {
	in := []byte(`{"name":"cli","source_token":"sekret","source_password":"pw"}`)
	got := string(RedactBody(in))
	if strings.Contains(got, "sekret") || strings.Contains(got, `"pw"`) {
		t.Fatalf("body leaked: %s", got)
	}
	if !strings.Contains(got, `"name":"cli"`) {
		t.Fatalf("body damaged: %s", got)
	}
}
