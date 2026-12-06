package caldav

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/FacileStudio/tronc/testdb"
	"github.com/momoirodouhu/Agenda/apps/api/schemas"

	gocaldav "github.com/emersion/go-webdav/caldav"
	"gorm.io/gorm"
)

const testBootstrap = "docker compose up -d db   # or any PostgreSQL 16"

var (
	testDBOnce sync.Once
	testDB     *gorm.DB
	testDBErr  error
	testDBCfg  = testdb.Config{Prefix: "agenda_caldav_test", Migrate: schemas.Migrate}
)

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

const propfindAll = `<?xml version="1.0" encoding="utf-8"?><d:propfind xmlns:d="DAV:"><d:allprop/></d:propfind>`

const proppatchColor = `<?xml version="1.0" encoding="utf-8"?>
<d:propertyupdate xmlns:d="DAV:" xmlns:a="http://apple.com/ns/ical/">
<d:set><d:prop><a:calendar-color>#FF0000FF</a:calendar-color></d:prop></d:set>
</d:propertyupdate>`

const proppatchUnsupported = `<?xml version="1.0" encoding="utf-8"?>
<d:propertyupdate xmlns:d="DAV:">
<d:set><d:prop><d:displayname>Renamed</d:displayname></d:prop></d:set>
</d:propertyupdate>`

type davCase struct {
	method, path, body string
	status             int
	contains           []string
}

func patchedServer(t *testing.T) (*httptest.Server, string) {
	t.Helper()
	db := openTestDatabase(t)
	user := schemas.User{Email: "alice@example.com", Name: "Alice"}
	if err := db.Create(&user).Error; err != nil {
		t.Fatalf("create user: %v", err)
	}
	cal := schemas.Calendar{OwnerID: user.ID, Slug: "work", Name: "Work", Color: "#1D9BF6", SyncToken: "ctag-42"}
	if err := db.Create(&cal).Error; err != nil {
		t.Fatalf("create calendar: %v", err)
	}
	handler := &gocaldav.Handler{Backend: NewBackend(db), Prefix: davPrefix}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		handler.ServeHTTP(w, r.WithContext(withUser(r.Context(), &user)))
	}))
	t.Cleanup(server.Close)
	return server, davPrefix + "/" + user.Email + "/calendars/" + strconv.FormatInt(cal.ID, 10)
}

func runDAV(t *testing.T, server *httptest.Server, c davCase) {
	t.Helper()
	req, err := http.NewRequest(c.method, server.URL+c.path, strings.NewReader(c.body))
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	req.Header.Set("Depth", "0")
	req.Header.Set("Content-Type", "application/xml")
	resp, err := server.Client().Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", c.method, c.path, err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	text := string(raw)
	if resp.StatusCode != c.status {
		t.Fatalf("%s %s = %d, want %d: %s", c.method, c.path, resp.StatusCode, c.status, text)
	}
	for _, want := range c.contains {
		if !strings.Contains(text, want) {
			t.Fatalf("%s %s: body lacks %q: %s", c.method, c.path, want, text)
		}
	}
}

func TestVendoredGoWebdavPatches(t *testing.T) {
	server, calPath := patchedServer(t)
	cases := map[string]davCase{
		"root href is the request path": {
			method: "PROPFIND", path: "/dav/", body: propfindAll, status: http.StatusMultiStatus,
			contains: []string{"<href>/dav/</href>"},
		},
		"principal with a trailing slash": {
			method: "PROPFIND", path: "/dav/alice@example.com/", body: propfindAll, status: http.StatusMultiStatus,
			contains: []string{"calendar-home-set", "/dav/alice@example.com/calendars"},
		},
		"home set with a trailing slash": {
			method: "PROPFIND", path: "/dav/alice@example.com/calendars/", body: propfindAll,
			status: http.StatusMultiStatus, contains: []string{"<resourcetype"},
		},
		"calendar exposes cs:getctag": {
			method: "PROPFIND", path: calPath + "/", body: propfindAll, status: http.StatusMultiStatus,
			contains: []string{"http://calendarserver.org/ns/", "getctag", "ctag-42"},
		},
		"calendar exposes apple calendar-color": {
			method: "PROPFIND", path: calPath + "/", body: propfindAll, status: http.StatusMultiStatus,
			contains: []string{"http://apple.com/ns/ical/", "calendar-color", "#1D9BF6"},
		},
		"proppatch calendar-color answers 207 with 200": {
			method: "PROPPATCH", path: calPath + "/", body: proppatchColor, status: http.StatusMultiStatus,
			contains: []string{"calendar-color", "200"},
		},
		"proppatch unsupported prop answers 207 with 403": {
			method: "PROPPATCH", path: calPath + "/", body: proppatchUnsupported, status: http.StatusMultiStatus,
			contains: []string{"displayname", "403"},
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) { runDAV(t, server, c) })
	}
}
