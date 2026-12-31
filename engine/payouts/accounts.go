package payouts

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
)

// Accounts finds the bank accounts staff froze
// (docs/operator-console.md#freeze-a-bank-account), which Taskiem pays
// nothing to whoever asks. They are kept as hashes of their numbers. A
// number counts at every bank: payment companies name the same bank by
// different codes, and the banks that give their customers' phone numbers
// as account numbers give one person the same one.
type Accounts struct {
	// Key is TASKIEM_MESSAGE_HASH_KEY (32 bytes); without it no account
	// can be frozen.
	Key []byte
}

// Ready reports whether accounts can be frozen here.
func (a Accounts) Ready() bool { return len(a.Key) == 32 }

// Digits are an account number's, "" when they are too few for one.
func Digits(number string) string {
	d := strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, number)
	if len(d) < 6 {
		return ""
	}
	return d
}

// Digest is what an account number is kept as.
func (a Accounts) Digest(number string) []byte {
	narrow := hmac.New(sha256.New, a.Key)
	narrow.Write([]byte("taskiem frozen accounts"))
	m := hmac.New(sha256.New, narrow.Sum(nil))
	m.Write([]byte(Digits(number)))
	return m.Sum(nil)
}

// numberKeys are the fields that name the account a payment goes to, in
// every connector's action that sends money, whatever else it calls the
// account the money comes from (the test in connectors/builtin).
var numberKeys = []string{"account_number", "bank_account_no", "nuban"}

// To are the numbers of the accounts a payment step's input pays, those of
// a list of payments too; open is a value in plain words, opened when it is
// sealed.
func To(input any, open func(any) (any, error)) ([]string, error) {
	var out []string
	var walk func(v any) error
	walk = func(v any) error {
		switch x := v.(type) {
		case map[string]any:
			if opened, err := open(x); err != nil {
				return err
			} else if m, ok := opened.(map[string]any); !ok {
				return walk(opened)
			} else {
				x = m
			}
			for k, v := range x {
				if !isNumberKey(k) {
					if err := walk(v); err != nil {
						return err
					}
					continue
				}
				v, err := open(v)
				if err != nil {
					return err
				}
				var s string
				switch n := v.(type) {
				case string:
					s = n
				case float64:
					s = strconv.FormatFloat(n, 'f', 0, 64)
				case int64:
					s = strconv.FormatInt(n, 10)
				}
				// A number that lost its leading zeros is still that one.
				if s = Digits(s); s != "" && len(s) < 10 {
					s = strings.Repeat("0", 10-len(s)) + s
				}
				if s != "" {
					out = append(out, s)
				}
			}
		case []any:
			for _, v := range x {
				if err := walk(v); err != nil {
					return err
				}
			}
		}
		return nil
	}
	return out, walk(input)
}

func isNumberKey(k string) bool {
	for _, n := range numberKeys {
		if k == n {
			return true
		}
	}
	return false
}

// Check answers that a payment to any of these accounts is stopped, nil
// when none is frozen.
func (a Accounts) Check(ctx context.Context, tx pgx.Tx, numbers []string) (*Held, error) {
	if !a.Ready() || len(numbers) == 0 {
		return nil, nil
	}
	digests := make([][]byte, len(numbers))
	for i, n := range numbers {
		digests[i] = a.Digest(n)
	}
	var frozen bool
	if err := tx.QueryRow(ctx, `SELECT taskiem_accounts_frozen($1)`, digests).Scan(&frozen); err != nil || !frozen {
		return nil, err
	}
	return &Held{Account: true}, nil
}
