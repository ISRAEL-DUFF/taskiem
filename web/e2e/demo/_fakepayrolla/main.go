// Command _fakepayrolla runs the fake Payrolla the Go tests use
// (connectors/payrolla/payrollatest) for the designer's demo world
// (web/e2e/demo), at an address of its own: start Taskiem with
//
//	TASKIEM_PAYROLLA_TEST_URL=http://<addr>/api/v1
//	TASKIEM_PAYROLLA_TEST_APP_URL=http://<addr>/app
//	TASKIEM_OAUTH_PAYROLLA_SANDBOX_CLIENT_ID=pyc_demo
//	TASKIEM_OAUTH_PAYROLLA_SANDBOX_CLIENT_SECRET=pys_demo
//
// Its consent page allows at once. What Payrolla would do by itself, or in
// its own screens, is asked for under /_fake (see control). Everything is
// kept in memory. The directory's name starts with an underscore so that
// ./... never builds it.
package main

import (
	"encoding/json"
	"flag"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strconv"
	"sync"
	"time"

	"github.com/israel-duff/taskiem/connectors/payrolla/payrollatest"
)

type employee struct {
	ID        string `json:"id"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Status    string `json:"status"`
	Bank      any    `json:"bank"`
	Pay       *struct {
		Gross int64 `json:"gross_kobo"`
	} `json:"pay"`
}

type server struct {
	fake *payrollatest.Fake
	team *payrollatest.Team
	key  string
	mu   sync.Mutex
}

func main() {
	addr := flag.String("addr", "127.0.0.1:12841", "where to listen")
	back := flag.String("back", "http://localhost:21000/v1/payrolla/callback", "Taskiem's callback")
	flag.Parse()
	f := payrollatest.New(payrollatest.Client{ID: "pyc_demo", Secret: "pys_demo", Redirects: []string{*back}})
	f.CompanyName = "Ada's Kitchen Ltd"
	f.ServeRuns()
	f.ServeReports()
	s := &server{fake: f, team: payrollatest.NewTeam(f), key: f.AddKey("employees:read", "employees:write", "pay:read", "payroll:read")}
	go func() {
		for range time.Tick(time.Second) {
			s.sync()
			f.Flush()
		}
	}()
	u, _ := url.Parse(f.URL)
	mux := http.NewServeMux()
	mux.Handle("/", httputil.NewSingleHostReverseProxy(u))
	mux.HandleFunc("/_fake/", s.control)
	log.Printf("fake Payrolla on %s", *addr)
	log.Fatal(http.ListenAndServe(*addr, mux)) //nolint:gosec // a fake
}

func (s *server) list() []employee {
	req, _ := http.NewRequest(http.MethodGet, s.fake.API()+"/connect/employees", nil)
	req.Header.Set("Authorization", "Bearer "+s.key)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil
	}
	defer func() { _ = resp.Body.Close() }()
	var out struct {
		Data struct {
			Employees []employee `json:"employees"`
		} `json:"data"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&out)
	return out.Data.Employees
}

// sync keeps who a payroll pays in step with who is employed.
func (s *server) sync() {
	s.mu.Lock()
	defer s.mu.Unlock()
	var ws []payrollatest.Worker
	for _, e := range s.list() {
		w := payrollatest.Worker{ID: e.ID, First: e.FirstName, Last: e.LastName, NoAccount: e.Bank == nil, Terminated: e.Status == "TERMINATED"}
		if e.Pay != nil {
			w.GrossKobo = e.Pay.Gross
		}
		ws = append(ws, w)
	}
	s.fake.SetWorkers(ws...)
}

// control does what Payrolla would, by path:
//
//	approver?id=&name=&email=&role=   someone who may use Payrolla (OWNER, APPROVER, ADMIN)
//	account?bank=&number=&name=       an account a bank has
//	employee?first=&last=&phone=&gross=&bank=&number=   someone on the payroll; gross in kobo
//	employees                         who is there, with their ids
//	code?id=                          the last code sent to an approver (their id) or an employee
//	locked?period=2026-11             a month already paid for in Payrolla
//	topup?kobo=  wallet?kobo=         money in the company's Payrolla wallet
//	payday?run=                       the pay date comes
//	approve?run=&id=                  approved in Payrolla's own screens
//	fail?employee=&reason=            the next payment to them fails
//	reverse?run=&employee=            the bank returns a payment
//	set?sod=1  set?compute_error=...  set?nostatutory=1  set?notin=1  set?nhis=1  (0 or empty: off)
//	refuse?method=&path=&status=&code=   what a request is answered instead (status 0: as before)
//	disconnect                        the company ends the connection
//	deny?on=1                         the consent page says no
//	writes                            what Taskiem wrote
func (s *server) control(w http.ResponseWriter, r *http.Request) {
	q, f := r.URL.Query(), s.fake
	num := func(k string) int64 { n, _ := strconv.ParseInt(q.Get(k), 10, 64); return n }
	var out any = "ok"
	switch r.URL.Path[len("/_fake/"):] {
	case "approver":
		role := q.Get("role")
		f.AddApprover(payrollatest.Approver{UserID: q.Get("id"), Name: q.Get("name"), Email: q.Get("email"), Role: role,
			CanApprove: role != "ADMIN", CanPay: role == "OWNER", CanConfirm: true, Channel: q.Get("channel")})
	case "account":
		s.team.AddAccount(q.Get("bank"), q.Get("number"), q.Get("name"))
	case "employee":
		g := num("gross")
		out = s.team.AddEmployee(payrollatest.Employee{FirstName: q.Get("first"), LastName: q.Get("last"), Phone: q.Get("phone"), Email: q.Get("email"),
			BankCode: q.Get("bank"), AccountNumber: q.Get("number"), StartDate: "2026-06-01",
			Pay: &payrollatest.Pay{Gross: g, Basic: g * 6 / 10, Housing: g * 25 / 100, Transport: g * 15 / 100, Pensionable: true, EffectiveFrom: "2026-06-01"}})
		s.sync()
	case "employees":
		out = s.list()
	case "code":
		out = map[string]string{"payroll": f.Code(q.Get("id")), "account_change": s.team.Code(q.Get("id"))}
	case "locked":
		out = f.AddLockedRun(q.Get("period"), "")
	case "topup":
		f.TopUp(num("kobo"))
	case "wallet":
		f.Runs().WalletKobo = num("kobo")
	case "payday":
		f.PayDay(q.Get("run"))
		out = f.PaymentStatus(q.Get("run"))
	case "approve":
		f.ApproveInPayrolla(q.Get("run"), q.Get("id"))
	case "fail":
		f.FailPayout(q.Get("employee"), q.Get("reason"))
	case "reverse":
		f.Reverse(q.Get("run"), q.Get("employee"))
	case "set":
		for k := range q {
			on := q.Get(k) == "1"
			switch k {
			case "sod":
				f.Runs().SeparationOfDuties = on
			case "compute_error":
				f.Runs().ComputeError = q.Get(k)
			case "nostatutory":
				f.Reports().NoStatutory = on
			case "notin":
				f.Reports().PAYETINSet = !on
			case "nhis":
				f.Reports().NHIS = on
			}
		}
	case "refuse":
		f.Refuse(q.Get("method"), q.Get("path"), int(num("status")), q.Get("code"))
	case "disconnect":
		f.RevokeByOwner()
	case "deny":
		f.Deny = q.Get("on") == "1"
	case "writes":
		out = f.Writes()
	default:
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(out)
}
