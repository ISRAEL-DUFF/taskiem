// Package builtin registers the first-party connectors compiled into the
// binary (spec 6: in-process Go connectors).
package builtin

import (
	"github.com/israel-duff/taskiem/connectors/africastalking"
	"github.com/israel-duff/taskiem/connectors/anchor"
	assistantconn "github.com/israel-duff/taskiem/connectors/assistant"
	"github.com/israel-duff/taskiem/connectors/bills"
	"github.com/israel-duff/taskiem/connectors/breet"
	"github.com/israel-duff/taskiem/connectors/brevo"
	"github.com/israel-duff/taskiem/connectors/desk"
	"github.com/israel-duff/taskiem/connectors/dojah"
	"github.com/israel-duff/taskiem/connectors/email"
	"github.com/israel-duff/taskiem/connectors/files"
	"github.com/israel-duff/taskiem/connectors/flutterwave"
	"github.com/israel-duff/taskiem/connectors/form"
	"github.com/israel-duff/taskiem/connectors/gmail"
	"github.com/israel-duff/taskiem/connectors/googlesheets"
	"github.com/israel-duff/taskiem/connectors/interswitch"
	"github.com/israel-duff/taskiem/connectors/invoices"
	"github.com/israel-duff/taskiem/connectors/iswallet"
	"github.com/israel-duff/taskiem/connectors/knowledge"
	"github.com/israel-duff/taskiem/connectors/lenco"
	linkconn "github.com/israel-duff/taskiem/connectors/link"
	"github.com/israel-duff/taskiem/connectors/mailchimp"
	"github.com/israel-duff/taskiem/connectors/meta"
	"github.com/israel-duff/taskiem/connectors/moniepoint"
	"github.com/israel-duff/taskiem/connectors/moniepointpos"
	"github.com/israel-duff/taskiem/connectors/mono"
	"github.com/israel-duff/taskiem/connectors/mpesa"
	"github.com/israel-duff/taskiem/connectors/mtnmomo"
	"github.com/israel-duff/taskiem/connectors/mysql"
	"github.com/israel-duff/taskiem/connectors/notify"
	"github.com/israel-duff/taskiem/connectors/opay"
	"github.com/israel-duff/taskiem/connectors/opaybusiness"
	"github.com/israel-duff/taskiem/connectors/payments"
	"github.com/israel-duff/taskiem/connectors/payrolla"
	"github.com/israel-duff/taskiem/connectors/paystack"
	"github.com/israel-duff/taskiem/connectors/postgres"
	"github.com/israel-duff/taskiem/connectors/prembly"
	"github.com/israel-duff/taskiem/connectors/privatehttp"
	"github.com/israel-duff/taskiem/connectors/quickbooks"
	"github.com/israel-duff/taskiem/connectors/remita"
	"github.com/israel-duff/taskiem/connectors/resend"
	"github.com/israel-duff/taskiem/connectors/riders"
	"github.com/israel-duff/taskiem/connectors/s3"
	"github.com/israel-duff/taskiem/connectors/schools"
	"github.com/israel-duff/taskiem/connectors/sftp"
	"github.com/israel-duff/taskiem/connectors/slack"
	"github.com/israel-duff/taskiem/connectors/speech"
	"github.com/israel-duff/taskiem/connectors/stock"
	"github.com/israel-duff/taskiem/connectors/storefront"
	"github.com/israel-duff/taskiem/connectors/telegram"
	"github.com/israel-duff/taskiem/connectors/termii"
	"github.com/israel-duff/taskiem/connectors/whatsapp"
	"github.com/israel-duff/taskiem/connectors/xenibase"
	"github.com/israel-duff/taskiem/connectors/youverify"
	"github.com/israel-duff/taskiem/connectors/zohobooks"
	"github.com/israel-duff/taskiem/connectors/zohocrm"
	"github.com/israel-duff/taskiem/connectors/zohomail"
	"github.com/israel-duff/taskiem/engine/connector"
)

// Options override provider base URLs (sandboxes, tests).
type Options struct {
	PaystackURL, TermiiURL, DojahURL, IswalletURL string
	FlutterwaveURL, AnchorURL, LencoURL, BreetURL string
	MoniepointURL, InterswitchURL                 string
	MoniepointPOSURL                              string
	S3URL                                         string
	AfricasTalkingURL, TelegramURL, WhatsAppURL   string
	SlackURL, GmailURL, GooglesheetsURL           string
	OpayURL, RemitaURL                            string
	OpayBusinessURL                               string
	MonoURL, PremblyURL, YouverifyURL             string
	MpesaURL, MTNMoMoURL                          string
	// PayrollaURL is Payrolla's Connect API (TASKIEM_PAYROLLA_URL; its
	// production address by default).
	PayrollaURL string
	// IswalletTestURL and PayrollaTestURL are the test modes' addresses
	// (TASKIEM_ISWALLET_TEST_URL, TASKIEM_PAYROLLA_TEST_URL: each
	// provider's sandbox by default). IswalletURL and PayrollaURL are the
	// live modes' (each provider's production by default).
	IswalletTestURL, PayrollaTestURL string
	// PayrollaAppURL and PayrollaTestAppURL are Payrolla's sign-in apps,
	// where an owner allows Taskiem when connecting in one step
	// (TASKIEM_PAYROLLA_APP_URL, TASKIEM_PAYROLLA_TEST_APP_URL; the
	// sandbox's by default, production's unset until Payrolla gives it).
	PayrollaAppURL, PayrollaTestAppURL string
	// QuickBooksURL and QuickBooksTestURL replace QuickBooks' production
	// and sandbox hosts, QuickBooksTokenURL Intuit's token endpoint
	// (TASKIEM_QUICKBOOKS_URL, _TEST_URL, _TOKEN_URL; tests, a proxy).
	QuickBooksURL, QuickBooksTestURL, QuickBooksTokenURL string
	// ZohoBooksURL and ZohoAccountsURL replace Zoho Books' API and Zoho's
	// accounts server for every connection, instead of each account's own
	// data centre (TASKIEM_ZOHO_BOOKS_URL, TASKIEM_ZOHO_ACCOUNTS_URL; tests).
	ZohoBooksURL, ZohoAccountsURL string
	// ZohoMailURL and ZohoCRMURL replace Zoho Mail's server and CRM's API
	// for every connection (TASKIEM_ZOHO_MAIL_URL, TASKIEM_ZOHO_CRM_URL;
	// tests).
	ZohoMailURL, ZohoCRMURL string
	// ResendURL and BrevoURL replace Resend's and Brevo's APIs
	// (TASKIEM_RESEND_URL, TASKIEM_BREVO_URL; tests).
	ResendURL, BrevoURL string
	// MailchimpURL and MailchimpMetadataURL replace every account's
	// Mailchimp server and Mailchimp's OAuth metadata
	// (TASKIEM_MAILCHIMP_URL, TASKIEM_MAILCHIMP_METADATA_URL; tests).
	MailchimpURL, MailchimpMetadataURL string
	// MetaURL replaces the Graph API for Messenger and Instagram
	// (TASKIEM_META_GRAPH_URL; tests).
	MetaURL string
	// XenibaseURL is the platform's Xenibase, for connections that name no
	// server of their own (TASKIEM_XENIBASE_URL; none by default).
	XenibaseURL string
	// GoogleTokenURL overrides Google's OAuth token endpoint (tests).
	GoogleTokenURL string
	// Storefront binds the storefront platform connector's actions to the
	// deployment's orders (docs/storefronts.md); nil: they fail plainly.
	Storefront storefront.Ops
	// Riders binds the riders platform connector (docs/dispatch.md); nil:
	// its actions fail plainly.
	Riders riders.Ops
	// Desk binds the desk platform connector (docs/spec/ecommerce.md §5);
	// nil: its action fails plainly.
	Desk desk.Ops
	// Bills binds the bills platform connector (business links, paying a
	// linked supplier's bill); nil: its action fails plainly.
	Bills bills.Ops
	// Payments binds the payments platform connector (paying people, P1);
	// nil: its actions fail plainly.
	Payments payments.Ops
	// Link binds the link platform connector (business links, L6); nil:
	// its actions fail plainly.
	Link linkconn.Ops
	// Stock binds the stock platform connector (docs/stock.md); nil: its
	// actions fail plainly.
	Stock stock.Ops
	// Forms binds the forms platform connector (docs/forms.md); nil: its
	// actions fail plainly.
	Forms form.Ops
	// Invoices binds the invoices platform connector (docs/invoices.md);
	// nil: its actions fail plainly.
	Invoices invoices.Ops
	// Schools binds the schools platform connector (docs/schools.md);
	// nil: its actions fail plainly.
	Schools schools.Ops
	// Email binds the inbound email platform connector (docs/email.md);
	// nil: its actions fail plainly.
	Email email.Ops
	// Files binds the run files platform connector (docs/files.md); nil:
	// its actions fail plainly.
	Files files.Ops
	// Speech binds the speech platform connector (docs/speech.md); nil:
	// hearing and speaking fail plainly.
	Speech speech.Ops
	// Knowledge binds what the assistant knows (docs/knowledge.md); nil:
	// its actions fail plainly.
	Knowledge knowledge.Ops
	// Assistant binds the customer assistant's actions
	// (docs/assistant-guard.md); nil: all but check_reply fail plainly.
	Assistant assistantconn.Ops
	// Notify delivers Tell me messages (notify@1) to the business's own
	// people; nil: they fail plainly.
	Notify notify.Teller
}

// Register adds every built-in connector to r.
func Register(r *connector.Registry, o Options) error {
	for _, c := range []*connector.Connector{
		paystack.New(paystack.Options{BaseURL: o.PaystackURL}),
		termii.New(termii.Options{BaseURL: o.TermiiURL}),
		dojah.New(dojah.Options{BaseURL: o.DojahURL}),
		iswallet.New(iswallet.Options{BaseURL: o.IswalletURL, LiveURL: o.IswalletURL, TestURL: o.IswalletTestURL}),
		flutterwave.New(flutterwave.Options{BaseURL: o.FlutterwaveURL}),
		anchor.New(anchor.Options{BaseURL: o.AnchorURL}),
		lenco.New(lenco.Options{BaseURL: o.LencoURL}),
		breet.New(breet.Options{BaseURL: o.BreetURL}),
		moniepoint.New(moniepoint.Options{BaseURL: o.MoniepointURL}),
		moniepointpos.New(moniepointpos.Options{BaseURL: o.MoniepointPOSURL}),
		interswitch.New(interswitch.Options{BaseURL: o.InterswitchURL}),
		africastalking.New(africastalking.Options{BaseURL: o.AfricasTalkingURL}),
		telegram.New(telegram.Options{BaseURL: o.TelegramURL}),
		whatsapp.New(whatsapp.Options{BaseURL: o.WhatsAppURL}),
		slack.New(slack.Options{BaseURL: o.SlackURL}),
		gmail.New(gmail.Options{BaseURL: o.GmailURL, TokenURL: o.GoogleTokenURL}),
		googlesheets.New(googlesheets.Options{BaseURL: o.GooglesheetsURL, TokenURL: o.GoogleTokenURL}),
		opay.New(opay.Options{BaseURL: o.OpayURL}),
		opaybusiness.New(opaybusiness.Options{BaseURL: o.OpayBusinessURL}),
		remita.New(remita.Options{BaseURL: o.RemitaURL}),
		mono.New(mono.Options{BaseURL: o.MonoURL}),
		prembly.New(prembly.Options{BaseURL: o.PremblyURL}),
		youverify.New(youverify.Options{BaseURL: o.YouverifyURL}),
		mpesa.New(mpesa.Options{BaseURL: o.MpesaURL}),
		mtnmomo.New(mtnmomo.Options{BaseURL: o.MTNMoMoURL}),
		payrolla.New(payrolla.Options{BaseURL: o.PayrollaURL, LiveURL: o.PayrollaURL, TestURL: o.PayrollaTestURL, LiveAppURL: o.PayrollaAppURL, TestAppURL: o.PayrollaTestAppURL}),
		quickbooks.New(quickbooks.Options{LiveURL: o.QuickBooksURL, TestURL: o.QuickBooksTestURL, TokenURL: o.QuickBooksTokenURL}),
		zohobooks.New(zohobooks.Options{BaseURL: o.ZohoBooksURL, AccountsServer: o.ZohoAccountsURL}),
		zohomail.New(zohomail.Options{BaseURL: o.ZohoMailURL, AccountsServer: o.ZohoAccountsURL}),
		zohocrm.New(zohocrm.Options{BaseURL: o.ZohoCRMURL, AccountsServer: o.ZohoAccountsURL}),
		meta.Messenger(meta.Options{BaseURL: o.MetaURL}),
		resend.New(resend.Options{BaseURL: o.ResendURL}),
		brevo.New(brevo.Options{BaseURL: o.BrevoURL}),
		mailchimp.New(mailchimp.Options{BaseURL: o.MailchimpURL, MetadataURL: o.MailchimpMetadataURL}),
		meta.Instagram(meta.Options{BaseURL: o.MetaURL}),
		postgres.New(),
		xenibase.New(xenibase.Options{BaseURL: o.XenibaseURL}),
		mysql.New(),
		s3.New(s3.Options{BaseURL: o.S3URL}),
		sftp.New(),
		privatehttp.New(),
		storefront.New(o.Storefront),
		riders.New(o.Riders),
		desk.New(o.Desk),
		bills.New(o.Bills),
		payments.New(o.Payments),
		linkconn.New(o.Link),
		stock.New(o.Stock),
		invoices.New(o.Invoices),
		schools.New(o.Schools),
		form.New(o.Forms),
		email.New(o.Email),
		files.New(o.Files),
		speech.New(o.Speech),
		knowledge.New(o.Knowledge),
		assistantconn.New(o.Assistant),
		notify.New(o.Notify),
	} {
		if err := r.Register(c); err != nil {
			return err
		}
	}
	return nil
}
