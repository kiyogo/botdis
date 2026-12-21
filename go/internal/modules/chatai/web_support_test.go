package chatai

import "testing"

func TestWebSupportLeavesRecoveryAndBillingOpen(t *testing.T) {
	for _, ticket := range []webSupportTicket{
		{Category: "billing", Subject: "Hoàn tiền"},
		{Category: "server", Subject: "Mở lại map cũ", Message: "World bị mất, nhờ khôi phục"},
		{Category: "server", Subject: "Server báo lỗi CertificateValidity"},
	} {
		if reply := knownSupportReply(ticket); reply != "" {
			t.Fatal("case requires staff review")
		}
	}
}
