package media

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/egress"
)

// fakeFiles is Xenibase's management file API for one project.
type fakeFiles struct {
	mu      sync.Mutex
	buckets map[string]bucketInfo
	objects map[string]string // bucket/path -> content type
	data    map[string][]byte // bucket/path -> what was stored
	calls   []string
	patchOK bool
	putErr  *Error
	t       *testing.T
}

func (f *fakeFiles) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if r.Header.Get("Authorization") != "Bearer xb_tok" && !strings.HasPrefix(r.URL.Path, "/storage/v1/public/") {
		w.WriteHeader(401)
		return
	}
	f.calls = append(f.calls, r.Method+" "+r.URL.Path)
	const root = "/api/v1/projects/prj_1/files"
	p := strings.TrimPrefix(r.URL.Path, root)
	body, _ := io.ReadAll(r.Body)
	switch {
	case r.Method == "GET" && strings.HasPrefix(r.URL.Path, "/storage/v1/public/"):
		if strings.HasSuffix(r.URL.Path, ".txt") {
			_, _ = io.WriteString(w, "<html>not an image</html>")
			return
		}
		_, _ = w.Write(encodeJPEG(f.t, halves(40, 20)))
	case r.Method == "GET" && p == "":
		list := []bucketInfo{}
		for _, b := range f.buckets {
			list = append(list, b)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"buckets": list})
	case r.Method == "POST" && p == "/buckets":
		var b bucketInfo
		_ = json.Unmarshal(body, &b)
		if _, ok := f.buckets[b.ID]; ok {
			w.WriteHeader(409)
			_, _ = io.WriteString(w, `{"code":"conflict","message":"exists"}`)
			return
		}
		f.buckets[b.ID] = b
		w.WriteHeader(201)
		_ = json.NewEncoder(w).Encode(b)
	case r.Method == "PATCH" && strings.HasPrefix(p, "/buckets/"):
		if !f.patchOK {
			w.WriteHeader(403)
			_, _ = io.WriteString(w, `{"code":"forbidden","message":"no"}`)
			return
		}
		id := strings.TrimPrefix(p, "/buckets/")
		b := f.buckets[id]
		_ = json.Unmarshal(body, &b)
		f.buckets[id] = b
		_ = json.NewEncoder(w).Encode(b)
	case r.Method == "PUT" && strings.HasSuffix(p, "/object"):
		if f.putErr != nil {
			w.WriteHeader(f.putErr.Status)
			_ = json.NewEncoder(w).Encode(map[string]string{"code": f.putErr.Code, "message": f.putErr.Message})
			return
		}
		bucket := strings.TrimSuffix(strings.TrimPrefix(p, "/buckets/"), "/object")
		// As Xenibase sniffs an MP4: audio only when branded as audio.
		if len(body) >= 12 && string(body[4:8]) == "ftyp" {
			sniffed := "video/mp4"
			if b := string(body[8:12]); b == "M4A " || b == "M4B " || b == "M4P " {
				sniffed = "audio/mp4"
			}
			if declared := r.Header.Get("Content-Type"); declared != sniffed {
				w.WriteHeader(400)
				_ = json.NewEncoder(w).Encode(map[string]string{"code": "mime_mismatch", "message": "invalid: mime_mismatch: the file is declared " + declared + " but its contents are " + sniffed})
				return
			}
		}
		if b, ok := f.buckets[bucket]; ok && len(b.AllowedMIMETypes) > 0 && !slices.Contains(b.AllowedMIMETypes, r.Header.Get("Content-Type")) {
			w.WriteHeader(415)
			_ = json.NewEncoder(w).Encode(map[string]string{"code": "mime_not_allowed", "message": "the bucket does not allow it"})
			return
		}
		f.objects[bucket+"/"+r.URL.Query().Get("path")] = r.Header.Get("Content-Type")
		if f.data == nil {
			f.data = map[string][]byte{}
		}
		f.data[bucket+"/"+r.URL.Query().Get("path")] = body
		_ = json.NewEncoder(w).Encode(storedObject{Bucket: bucket, Path: r.URL.Query().Get("path"), Size: int64(len(body)), MIMEType: r.Header.Get("Content-Type")})
	case r.Method == "POST" && strings.HasSuffix(p, "/sign"):
		var in struct {
			Path      string `json:"path"`
			ExpiresIn int    `json:"expires_in"`
		}
		_ = json.Unmarshal(body, &in)
		_ = json.NewEncoder(w).Encode(map[string]any{"signed_url": "https://ref.xb.test/storage/v1/object/sign/taskiem-private/" + in.Path + "?token=t",
			"expires_at": time.Now().Add(time.Duration(in.ExpiresIn) * time.Second)})
	case r.Method == "DELETE" && strings.HasSuffix(p, "/objects"):
		var in struct {
			Paths []string `json:"paths"`
		}
		_ = json.Unmarshal(body, &in)
		bucket := strings.TrimSuffix(strings.TrimPrefix(p, "/buckets/"), "/objects")
		for _, x := range in.Paths {
			delete(f.objects, bucket+"/"+x)
		}
		_ = json.NewEncoder(w).Encode(map[string]int{"deleted": len(in.Paths)})
	default:
		f.t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
		w.WriteHeader(404)
	}
}

// scannerFunc is a Scanner for tests.
type scannerFunc func(data []byte) string

func (f scannerFunc) Scan(_ context.Context, data []byte) (string, error) { return f(data), nil }

func newService(t *testing.T) (*Service, *fakeFiles) {
	f := &fakeFiles{buckets: map[string]bucketInfo{}, objects: map[string]string{}, patchOK: true, t: t}
	srv := httptest.NewServer(f)
	t.Cleanup(srv.Close)
	s := &Service{
		Credentials: func(context.Context, uuid.UUID) (map[string]string, error) {
			return map[string]string{"token": "xb_tok", "project_id": "prj_1", "base_url": srv.URL, "api_url": "https://ref.xb.test"}, nil
		},
		Guard: &egress.Guard{Blocked: func(netip.Addr) bool { return false }},
	}
	return s, f
}

func TestPutImageMakesBuckets(t *testing.T) {
	s, f := newService(t)
	ctx, tenant := context.Background(), uuid.New()
	img, err := s.PutImage(ctx, tenant, encodeJPEG(t, halves(1200, 600)))
	if err != nil {
		t.Fatal(err)
	}
	pub, priv := f.buckets[PublicBucket], f.buckets[PrivateBucket]
	if !pub.Public || priv.Public || *priv.FileSizeLimit != MaxFileBytes || len(pub.AllowedMIMETypes) != 2 {
		t.Fatalf("buckets %+v %+v", pub, priv)
	}
	if img.Width != 1200 || len(img.Paths) != 3 || img.URLs[800] != "https://ref.xb.test/storage/v1/public/taskiem-public/images/"+img.Hash+"/800.jpg" {
		t.Fatalf("%+v", img)
	}
	if f.objects[PublicBucket+"/images/"+img.Hash+"/320.jpg"] != "image/jpeg" {
		t.Fatalf("objects %v", f.objects)
	}
	// The buckets are checked once, then remembered; the same image keeps
	// the same paths.
	n := len(f.calls)
	again, err := s.PutImage(ctx, tenant, encodeJPEG(t, halves(1200, 600)))
	if err != nil || again.Hash != img.Hash {
		t.Fatal(err)
	}
	for _, c := range f.calls[n:] {
		if !strings.HasPrefix(c, "PUT ") {
			t.Fatalf("buckets checked again: %v", f.calls[n:])
		}
	}
}

func TestPrivateBucketMadePublicIsPutBack(t *testing.T) {
	s, f := newService(t)
	f.buckets[PrivateBucket] = bucketInfo{ID: PrivateBucket, Public: true}
	f.buckets[PublicBucket] = wantBuckets[0]
	pdf := []byte("%PDF-1.7\n1 0 obj << /Type /Catalog >> endobj\n%%EOF")
	file, err := s.PutFile(context.Background(), uuid.New(), pdf)
	if err != nil || f.buckets[PrivateBucket].Public || !strings.HasPrefix(file.Path, "files/") || file.Type != "application/pdf" {
		t.Fatalf("%v %+v %+v", err, file, f.buckets[PrivateBucket])
	}

	// If it cannot be put back, nothing is written.
	s, f = newService(t)
	f.buckets[PrivateBucket] = bucketInfo{ID: PrivateBucket, Public: true}
	f.patchOK = false
	if _, err := s.PutFile(context.Background(), uuid.New(), pdf); !errors.Is(err, ErrBucket) {
		t.Fatalf("%v", err)
	}
	if len(f.objects) != 0 {
		t.Fatal("wrote to a public bucket meant to be private")
	}
}

func TestPutFileRefusals(t *testing.T) {
	s, f := newService(t)
	for name, data := range map[string][]byte{
		"a scripted PDF": []byte("%PDF-1.7\n<< /OpenAction << /S /JavaScript /JS (x) >> >>"),
		"an executable":  append([]byte("MZ\x90\x00"), make([]byte, 64)...),
		"html":           []byte("<!doctype html><p>hi"),
		"too large":      append([]byte("%PDF-1.7\n"), make([]byte, MaxFileBytes)...),
	} {
		if _, err := s.PutFile(context.Background(), uuid.New(), data); !errors.Is(err, ErrFile) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if len(f.calls) != 0 {
		t.Fatalf("refused files reached Xenibase: %v", f.calls)
	}
	// A photo is cleaned and kept at full size.
	file, err := s.PutFile(context.Background(), uuid.New(), withExif(encodeJPEG(t, halves(3000, 2000)), 1))
	if err != nil || file.Type != "image/jpeg" || !strings.HasSuffix(file.Path, ".jpg") {
		t.Fatalf("%v %+v", err, file)
	}
}

func TestSignDeleteAndErrors(t *testing.T) {
	s, f := newService(t)
	ctx, tenant := context.Background(), uuid.New()
	u, exp, err := s.SignURL(ctx, tenant, "files/a.pdf", time.Hour)
	if err != nil || !strings.Contains(u, "files/a.pdf?token=") || time.Until(exp) < 50*time.Minute {
		t.Fatalf("%q %v %v", u, exp, err)
	}
	if _, _, err := s.SignURL(ctx, tenant, "files/a.pdf", 8*24*time.Hour); err == nil {
		t.Fatal("longer than Xenibase allows")
	}
	f.objects[PrivateBucket+"/files/a.pdf"] = "application/pdf"
	if err := s.Delete(ctx, tenant, PrivateBucket, []string{"files/a.pdf"}); err != nil || len(f.objects) != 0 {
		t.Fatalf("%v %v", err, f.objects)
	}
	if err := s.Delete(ctx, tenant, "other", []string{"x"}); err == nil {
		t.Fatal("an unknown bucket")
	}
	f.putErr = &Error{Status: 413, Code: "quota_exceeded", Message: "storage quota"}
	_, err = s.PutImage(ctx, tenant, encodeJPEG(t, halves(100, 100)))
	var e *Error
	if !errors.As(err, &e) || !e.IsQuota() || e.Temporary() {
		t.Fatalf("%v", err)
	}
}

func TestPublicURL(t *testing.T) {
	if got := PublicURL("https://ref.xb.test/", "images/ab/800.jpg"); got != "https://ref.xb.test/storage/v1/public/taskiem-public/images/ab/800.jpg" {
		t.Fatal(got)
	}
	if got := PublicURL("https://ref.xb.test", "images/a b/#1.jpg"); !strings.HasSuffix(got, "/images/a%20b/%231.jpg") {
		t.Fatal(got)
	}
}

func TestFetchPublic(t *testing.T) {
	s, _ := newService(t)
	f := &fakeFiles{t: t}
	srv := httptest.NewServer(f)
	defer srv.Close()
	s.Credentials = func(context.Context, uuid.UUID) (map[string]string, error) {
		return map[string]string{"token": "xb_tok", "project_id": "prj_1", "base_url": srv.URL, "api_url": srv.URL}, nil
	}
	ok := srv.URL + "/storage/v1/public/taskiem-public/images/ab/320.jpg"
	data, ctype, err := s.FetchPublic(context.Background(), uuid.New(), ok)
	if err != nil || ctype != "image/jpeg" || len(data) == 0 {
		t.Fatalf("%v %s", err, ctype)
	}
	for _, bad := range []string{
		"https://evil.test/storage/v1/public/taskiem-public/images/ab/320.jpg",
		srv.URL + "/storage/v1/public/taskiem-private/files/x.pdf",
		srv.URL + "/storage/v1/public/taskiem-public/../taskiem-private/files/x.pdf",
		srv.URL + "/api/v1/projects/prj_1/files",
		ok + "?x=1",
		srv.URL + "/storage/v1/public/taskiem-public/images/ab/notes.txt",
	} {
		if _, _, err := s.FetchPublic(context.Background(), uuid.New(), bad); !errors.Is(err, ErrNotOurs) {
			t.Errorf("%s: %v", bad, err)
		}
	}
}

func TestChatFiles(t *testing.T) {
	for _, c := range []struct {
		data []byte
		want string
	}{
		{oggOpus(nil, false), "audio/ogg"},
		{webmOf(false), "audio/webm"},
		{mp3Of(true), "audio/mpeg"},
		{mp3Of(false), "audio/mpeg"},
		{mp4Of(false), "audio/mp4"},
		{[]byte("OggS\x00\x02rest"), ""},
		{[]byte{0xFF, 0xFB, 0x90, 0x00}, ""},
		{[]byte("%PDF-1.4"), ""},
		{[]byte("#!/bin/sh"), ""},
	} {
		if got := voiceType(c.data); got != c.want {
			t.Errorf("voiceType(%q) = %q, want %q", c.data, got, c.want)
		}
	}
	for ctype, want := range map[string]string{"image/jpeg": "photo", "audio/ogg": "voice", "application/pdf": "file"} {
		if got := ChatKind(ctype); got != want {
			t.Errorf("ChatKind(%s) = %s", ctype, got)
		}
	}

	s, f := newService(t)
	ctx, tenant := context.Background(), uuid.New()
	voice := oggOpus([]string{"TITLE=secret"}, false)
	got, err := s.PutChatFile(ctx, tenant, voice)
	if err != nil || got.Type != "audio/ogg" || !strings.HasPrefix(got.Path, "chat/") || !strings.HasSuffix(got.Path, ".ogg") {
		t.Fatalf("a voice note: %+v %v", got, err)
	}
	if f.objects[PrivateBucket+"/"+got.Path] != "audio/ogg" {
		t.Fatalf("stored privately: %v", f.objects)
	}
	if stored := f.data[PrivateBucket+"/"+got.Path]; len(stored) != len(voice) || strings.Contains(string(stored), "secret") {
		t.Fatalf("stored with its tags: %d bytes", len(stored))
	}
	// A phone's recording: AAC in an MP4 branded isom, which the storage
	// reads as video/mp4 and refuses as audio/mp4. Stored as it reads it,
	// and audio to Taskiem; one branded M4A stays audio/mp4 both ways.
	for _, c := range []struct{ brand, stored string }{{"isom", "video/mp4"}, {"mp42", "video/mp4"}, {"M4A ", "audio/mp4"}} {
		rec := mp4Of(false)
		copy(rec[8:12], c.brand)
		got, err := s.PutChatFile(ctx, tenant, rec)
		if err != nil || got.Type != "audio/mp4" || !strings.HasSuffix(got.Path, ".m4a") {
			t.Fatalf("a recording branded %q: %+v %v", c.brand, got, err)
		}
		if f.objects[PrivateBucket+"/"+got.Path] != c.stored {
			t.Fatalf("a recording branded %q declared %q, want %q", c.brand, f.objects[PrivateBucket+"/"+got.Path], c.stored)
		}
		// Read back, its type comes from its bytes (GetFile): audio.
		if back := voiceType(f.data[PrivateBucket+"/"+got.Path]); back != "audio/mp4" {
			t.Fatalf("a recording branded %q reads back as %q", c.brand, back)
		}
	}
	if _, err := s.PutChatFile(ctx, tenant, webmOf(true)); !errors.Is(err, ErrFile) {
		t.Fatalf("a video: %v", err)
	}
	if err := s.ScanChatFile(ctx, voice); !errors.Is(err, ErrNoScanner) {
		t.Fatalf("no scanner: %v", err)
	}
	s.Scanner = scannerFunc(func(data []byte) string {
		if strings.Contains(string(data), "EICAR") {
			return "Eicar-Test-Signature"
		}
		return ""
	})
	if err := s.ScanChatFile(ctx, voice); err != nil {
		t.Fatalf("scanned: %v", err)
	}
	if err := s.ScanChatFile(ctx, []byte("EICAR")); !errors.Is(err, ErrThreat) {
		t.Fatalf("a threat: %v", err)
	}
	if b := f.buckets[PrivateBucket]; !strings.Contains(strings.Join(b.AllowedMIMETypes, ","), "audio/ogg") {
		t.Errorf("the private bucket takes voice notes: %v", b.AllowedMIMETypes)
	}
	if got, err := s.PutChatFile(ctx, tenant, encodeJPEG(t, halves(100, 100))); err != nil || got.Type != "image/jpeg" || !strings.HasPrefix(got.Path, "files/") {
		t.Fatalf("a photo: %+v %v", got, err)
	}
	if _, err := s.PutChatFile(ctx, tenant, []byte("#!/bin/sh\necho hi\n")); !errors.Is(err, ErrFile) {
		t.Fatalf("a script: %v", err)
	}
	if _, err := s.PutChatFile(ctx, tenant, append([]byte("OggS"), make([]byte, MaxVoiceBytes)...)); !errors.Is(err, ErrFile) {
		t.Fatalf("a voice note too long: %v", err)
	}
	// A signed URL on a host that is not the tenant's own (the fake signs
	// on ref.xb.test) is never fetched.
	creds := s.Credentials
	s.Credentials = func(ctx context.Context, tenant uuid.UUID) (map[string]string, error) {
		c, err := creds(ctx, tenant)
		c["api_url"] = "https://elsewhere.test"
		return c, err
	}
	if _, _, err := s.GetFile(ctx, tenant, "chat/x.ogg"); !errors.Is(err, ErrNotOurs) {
		t.Fatalf("a signed URL elsewhere: %v", err)
	}
}
