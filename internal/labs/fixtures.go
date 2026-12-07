package labs

import "fmt"

// Fictional company context so the labs read like a real internal portal.
// All of this is invented mock data for training.

const Company = "Northwind Logistics"
const Portal = "NorthPort"

// Profile is a mock employee record.
type Profile struct {
	Name     string
	Title    string
	Dept     string
	Phone    string
	EmpID    string
	Location string
	Last     string
}

var profiles = map[string]Profile{
	"alice@corp.test":  {"Alice Tran", "Payroll Lead", "Finance", "+1-555-0141", "NL-0142", "Port Alder HQ", "Fri 17:58"},
	"bob@corp.test":    {"Bob Mercer", "Dispatch Supervisor", "Operations", "+1-555-0102", "NL-0233", "Dock 7", "Fri 22:14"},
	"carol@corp.test":  {"Carol Dann", "Procurement Officer", "Supply Chain", "+1-555-0119", "NL-0310", "Port Alder HQ", "Thu 09:03"},
	"dave@corp.test":   {"Dave Oyelaran", "Support Engineer", "IT Service Desk", "+1-555-0150", "NL-0415", "Remote", "Fri 11:47"},
	"erin@corp.test":   {"Erin Boyd", "HR Generalist", "People Ops", "+1-555-0177", "NL-0506", "Port Alder HQ", "Wed 15:20"},
	"frank@corp.test":  {"Frank Iwu", "Systems Admin", "IT Infrastructure", "+1-555-0188", "NL-0518", "Data Hall B", "Fri 08:31"},
	"grace@corp.test":  {"Grace Okafor", "Executive Assistant", "Office of the CEO", "+1-555-0190", "NL-0601", "Port Alder HQ", "Fri 18:40"},
	"victim@corp.test": {"Marcus Vale", "Chief Financial Officer", "Finance", "+1-555-0100", "NL-0007", "Port Alder HQ", "Fri 19:12"},
	"me@corp.test":     {"You (contractor)", "Security Tester", "External", "+1-555-0999", "EXT-0001", "Remote", "now"},
	"you@corp.test":    {"Sam Rhodes", "Operations Analyst", "Operations", "+1-555-0128", "NL-0288", "Port Alder HQ", "Fri 20:05"},
}

// ProfileFor returns a profile, falling back to a generic record.
func ProfileFor(email string) Profile {
	if p, ok := profiles[email]; ok {
		return p
	}
	return Profile{Name: email, Title: "Employee", Dept: Company, Phone: "—", EmpID: "—", Location: "—", Last: "—"}
}

// ProfileCard renders an employee record as an HTML card.
func ProfileCard(email string) string {
	p := ProfileFor(email)
	return fmt.Sprintf(`<div class="card profile"><h3>%s · Employee Record</h3>
<dl class="kv">
<dt>Name</dt><dd>%s</dd>
<dt>Title</dt><dd>%s</dd>
<dt>Department</dt><dd>%s</dd>
<dt>Email</dt><dd>%s</dd>
<dt>Phone</dt><dd>%s</dd>
<dt>Employee ID</dt><dd>%s</dd>
<dt>Location</dt><dd>%s</dd>
<dt>Last sign-in</dt><dd>%s</dd>
</dl></div>`, E(Company), E(p.Name), E(p.Title), E(p.Dept), E(email), E(p.Phone), E(p.EmpID), E(p.Location), E(p.Last))
}

// CompanyPanel renders a small block of mock internal records, for pages that
// expose "protected" company data.
func CompanyPanel() string {
	return `<div class="card"><h3>` + E(Portal) + ` · Internal Records</h3>
<table>
<tr><th>Reference</th><th>Item</th><th>Amount</th><th>Status</th></tr>
<tr><td>PO-4471</td><td>Reefer units, Dock 7</td><td>$84,200</td><td>Approved</td></tr>
<tr><td>WIRE-0092</td><td>Carrier settlement, EU lane</td><td>$512,900</td><td>Pending</td></tr>
<tr><td>PAY-2026-37</td><td>Weekly payroll run</td><td>$1,284,110</td><td>Scheduled Fri</td></tr>
<tr><td>VND-220</td><td>Fuel contract renewal</td><td>$96,000</td><td>Draft</td></tr>
</table></div>`
}

// Scenario is the short story shown at the top of a lab.
type Scenario struct {
	Target string // display name of the person/asset in play
	Brief  string // one or two sentences of narrative
}

var scenarios = map[string]Scenario{
	"01": {"Alice Tran, Payroll Lead", "Northwind's payroll portal unlocks Friday's $1.28M run. You phished Alice's password but the portal still wants her one-time code. Beat the OTP step before the run closes."},
	"02": {"Bob Mercer, Dispatch", "Bob approves outbound shipments by SMS code. The verify endpoint never tires. Guess the code and seize dispatch."},
	"03": {"Carol Dann, Procurement", "Procurement caps login tries — but on the wrong signal. Slip the limiter and sign in as Carol to redirect a purchase order."},
	"04": {"Expense portal", "Finance reuses one-time codes it should burn. Get a dead code accepted and the expense queue is yours."},
	"05": {"Dave Oyelaran, Service Desk", "The support console 'helpfully' echoes the code it just sent the victim. Find the leak and walk in."},
	"06": {"Erin Boyd, People Ops", "A legacy HR tool still mints predictable codes. Reproduce one without Erin's phone."},
	"07": {"Frank Iwu, Systems Admin", "IT onboarding left Frank's authenticator secret reachable. Recover it, mint a live TOTP, own the admin account."},
	"08": {"Grace Okafor, Exec Assistant", "Grace guards the CEO's calendar. Her recovery codes are weak. Recover her mailbox access."},
	"09": {"NorthPort Ops Dashboard", "Password accepted; the 2FA step is still pending. Reach the ops dashboard without finishing it."},
	"10": {"Marcus Vale, CFO", "Password reset is live for finance. The reset isn't bound to who asked. Point it at the CFO and take the account."},
	"11": {"Marcus Vale, CFO", "The board portal emails magic links. The tokens are guessable or mis-issued. Log in as the CFO."},
	"12": {"Marcus Vale, CFO", "'Remember this device' skips 2FA. The cookie isn't signed. Forge it as the CFO and skip straight in."},
	"13": {"Wire-approval token", "A one-time code authorizes a single wire release. Race it and release the wire twice."},
	"14": {"Marcus Vale, CFO", "Disabling 2FA should need re-auth. It doesn't. Turn off the CFO's 2FA from across the web."},
}

// ScenarioBanner renders a lab's story strip. Empty if the lab has none.
func ScenarioBanner(labID string) string {
	s, ok := scenarios[labID]
	if !ok {
		return ""
	}
	return fmt.Sprintf(`<div class="brief"><span class="brief-co">%s · %s</span>
<span class="brief-tgt">Target: %s</span>
<p>%s</p></div>`, E(Company), E(Portal), E(s.Target), E(s.Brief))
}
