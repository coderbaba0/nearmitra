package ui

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type ingressAdapterBody struct {
	io.Reader
	reads int
}

func (b *ingressAdapterBody) Read(p []byte) (int, error) { b.reads++; return b.Reader.Read(p) }
func (*ingressAdapterBody) Close() error                 { return nil }

func TestLocalIngressAdapterBindsExistingAuthorizedPrincipal(t *testing.T) {
	f := newLocalAuthorityFixture()
	hs := f.server()
	session := f.session(t)
	r := authorityRequest(http.MethodPost, "/api/resources/check", session.Token)
	r.Body = io.NopCloser(strings.NewReader("{}"))
	calls := 0
	w := httptest.NewRecorder()
	localIngressWithAuthority(http.HandlerFunc(func(out http.ResponseWriter, request *http.Request) {
		calls++
		principal, valid := localOperationPrincipal(request)
		key, canonical := localTokenKey(session.Token)
		if !valid || !canonical || principal.Namespace != "same_user_local_session" || principal.Key != key || out != w {
			t.Fatal("ingress delegation lost the existing principal or streaming writer")
		}
		out.WriteHeader(http.StatusNoContent)
	}), ingressTestPort, hs.localAuthority().authorized).ServeHTTP(w, r)
	if w.Code != http.StatusNoContent || calls != 1 || hs.localAuthority() != f.a {
		t.Fatal("guard delegation constructed another authority or blocked a valid request")
	}
}

func TestLocalIngressAdapterRejectsBeforeReadingOrDispatch(t *testing.T) {
	for _, scenario := range []string{"missing authority", "missing credential", "unissued credential", "command token on another route"} {
		t.Run(scenario, func(t *testing.T) {
			f := newLocalAuthorityFixture()
			credential := ""
			if scenario == "unissued credential" {
				credential = strings.Repeat("f", 64)
			}
			if scenario == "command token on another route" {
				credential = f.commandSession(t).Token
			}
			r := authorityRequest(http.MethodPost, "/api/resources/check", credential)
			body := &ingressAdapterBody{Reader: strings.NewReader("{}")}
			r.Body, r.ContentLength = body, 2
			var authorize func(*http.Request) bool
			if scenario != "missing authority" {
				authorize = f.a.authorized
			}
			calls := 0
			w := httptest.NewRecorder()
			localIngressWithAuthority(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { calls++ }), ingressTestPort, authorize).ServeHTTP(w, r)
			if w.Code != http.StatusUnauthorized || calls != 0 || body.reads != 0 {
				t.Fatal("failed local authority reached the body or provider")
			}
			if _, bound := localOperationPrincipal(r); bound {
				t.Fatal("unverified input acquired operation authority")
			}
		})
	}
}

func TestLocalIngressAdapterBootstrapAndAssetsDoNotAcquirePrincipal(t *testing.T) {
	for _, scenario := range []struct{ method, path string }{
		{http.MethodPost, "/api/local/session"}, {http.MethodGet, "/app.js"}, {http.MethodHead, "/"},
	} {
		t.Run(scenario.method+scenario.path, func(t *testing.T) {
			authorizations, calls := 0, 0
			r := authorityRequest(scenario.method, scenario.path, strings.Repeat("a", 64))
			w := httptest.NewRecorder()
			localIngressWithAuthority(http.HandlerFunc(func(out http.ResponseWriter, request *http.Request) {
				calls++
				if _, bound := localOperationPrincipal(request); bound {
					t.Fatal("bootstrap/static request acquired a resource principal")
				}
				out.WriteHeader(http.StatusNoContent)
			}), ingressTestPort, func(*http.Request) bool { authorizations++; return false }).ServeHTTP(w, r)
			if w.Code != http.StatusNoContent || authorizations != 0 || calls != 1 {
				t.Fatal("existing bootstrap/static authority exemption changed")
			}
		})
	}
}
