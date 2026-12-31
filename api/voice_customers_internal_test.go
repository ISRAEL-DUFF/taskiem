package api

import "testing"

// What is left to the business's people, and the plain questions answered
// at once (docs/spec/voice.md §36).
func TestCustomerForStaff(t *testing.T) {
	for _, said := range []string{
		"please cancel my order, it is not coming on time", "I have paid you, how much remain?", "I do not owe you anything", "I don't owe you", "I no owe una",
		"abeg I don pay, wetin remain for my invoice?", "we've paid already, send my invoice", "I sent the money for my order, when is it coming?", "I want a refund for my order that is done",
		"give me my money back, my order is not ready", "I don’t want my order again, where is it", "my order is late, when is it coming", "My food don reach but e spoil",
		"I am not happy with my order, when will it come", "my order has not arrived", "I have been waiting for my order since morning, when is it coming", "my invoice is wrong", "the invoice has been paid",
	} {
		if !customerForStaff(said) {
			t.Errorf("answered as a question: %q", said)
		}
	}
	for _, said := range []string{
		"Is my order ready?", "where is my order", "how much I owe una?", "wetin I owe?", "how much do I owe you?", "send me my invoice", "abeg my food dey come?", "How far my order?",
		"How much I still owe for Ebube?", "how much remain for me to pay", "I have not received my order, where is it?", "is the order I paid for ready?", "how do I make payment for my invoice",
		"where do I send the money for my invoice", "una don send my order?", "has my invoice been paid?", "my order don ready?", "how much I go pay", "when will my order reach",
	} {
		if customerForStaff(said) {
			t.Errorf("left to staff: %q", said)
		}
		if kind, _ := readCustomerAsk(said); kind == "" && said != "How far my order?" {
			t.Logf("not read as a question: %q", said)
		}
	}
	// A school's own words are not a complaint.
	for _, said := range []string{"when is the late payment due", "is Ebube missing any result"} {
		if parentForStaff(said) {
			t.Errorf("a parent's question left to staff: %q", said)
		}
	}
}
