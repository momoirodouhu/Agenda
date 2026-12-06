package schemas

import (
	"fmt"
	"sync"
	"testing"

	"github.com/FacileStudio/tronc/testdb"
	"gorm.io/gorm"
)

const testBootstrap = "docker compose up -d db   # or any PostgreSQL 16"

var (
	testDBOnce sync.Once
	testDB     *gorm.DB
	testDBErr  error
	testDBCfg  = testdb.Config{Prefix: "agenda_test", Migrate: Migrate}
)

// openTestDatabase hands the test a migrated Postgres, emptied per case. Postgres and not
// SQLite: these tests assert what the shipped SQL does, and SQLite would build a different
// schema from the struct tags and then agree with itself.
func openTestDatabase(t *testing.T) *gorm.DB {
	t.Helper()

	url, configured := testdb.URL()
	if !configured {
		testdb.Announce(testBootstrap)
		t.Skip(testdb.SkipReason(testBootstrap))
	}

	testDBOnce.Do(func() { testDB, testDBErr = testdb.Open(url, testDBCfg) })
	if testDBErr != nil {
		t.Fatalf("test database: %v", testDBErr)
	}
	if err := testdb.Truncate(testDB, testDBCfg); err != nil {
		t.Fatalf("reset test database: %v", err)
	}
	return testDB
}

func TestAvatarPrecedence(t *testing.T) {
	const oidcPhoto = "https://auth.example.com/media/user-avatars/x.png"

	cases := []struct {
		name       string
		user       User
		wantURL    string
		wantOrigin string
	}{
		{"OIDC photo wins over an upload", User{OIDCPictureURL: oidcPhoto, AvatarUploadPath: "avatars/user-3-1.png"}, oidcPhoto, "oidc"},
		{"upload is the fallback", User{AvatarUploadPath: "avatars/user-3-1.png"}, "/files/avatars/user-3-1.png", "upload"},
		{"only OIDC", User{OIDCPictureURL: oidcPhoto}, oidcPhoto, "oidc"},
		{"neither, so the client draws initials", User{}, "", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.user.Avatar(); got != tc.wantURL {
				t.Errorf("Avatar() = %q, want %q", got, tc.wantURL)
			}
			if got := tc.user.AvatarOrigin(); got != tc.wantOrigin {
				t.Errorf("AvatarOrigin() = %q, want %q", got, tc.wantOrigin)
			}
		})
	}
}

// The member joins in calendars read the avatar in SQL rather than loading the
// row, so the two spellings of the same rule have to agree. This is the test that fails
// when someone edits one and forgets the other.
func TestAvatarSelectExprMatchesAvatar(t *testing.T) {
	orm := openTestDatabase(t)

	users := []User{
		{Email: "both@example.com", OIDCPictureURL: "https://auth.example.com/media/user-avatars/a.png", AvatarUploadPath: "avatars/user-1-1.png"},
		{Email: "upload@example.com", AvatarUploadPath: "avatars/user-2-1.png"},
		{Email: "oidc@example.com", OIDCPictureURL: "https://auth.example.com/media/user-avatars/b.png"},
		{Email: "neither@example.com"},
	}
	for i := range users {
		if err := orm.Create(&users[i]).Error; err != nil {
			t.Fatalf("create %s: %v", users[i].Email, err)
		}
	}

	for _, want := range users {
		var got string
		if err := orm.Raw(
			fmt.Sprintf(`SELECT %s FROM users u WHERE u.id = ?`, AvatarSelectExpr),
			want.ID).Scan(&got).Error; err != nil {
			t.Fatalf("select for %s: %v", want.Email, err)
		}
		if got != want.Avatar() {
			t.Errorf("%s: SQL gave %q, Avatar() gave %q", want.Email, got, want.Avatar())
		}
	}
}
