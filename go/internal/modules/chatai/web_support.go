package chatai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

type webSupportTicket struct {
	ID        int64  `json:"id"`
	Subject   string `json:"subject"`
	Category  string `json:"category"`
	MessageID int64  `json:"message_id"`
	Message   string `json:"message"`
	Servers   []struct {
		Software string `json:"software"`
	} `json:"servers"`
}

func knownSupportReply(ticket webSupportTicket) string {
	if ticket.Category != "server" {
		return ""
	}
	text := strings.ToLower(ticket.Subject + "\n" + ticket.Message)
	for _, sensitive := range []string{"mất", "xóa", "khôi phục", "restore", "corrupt", "certificatevalidity", "hoàn tiền", "không vào", "bị lỗi", "của người khác"} {
		if strings.Contains(text, sensitive) {
			return ""
		}
	}
	worldIntent := strings.Contains(text, "map cũ") || strings.Contains(text, "world cũ") || strings.Contains(text, "world có sẵn") || strings.Contains(text, "map có sẵn")
	if worldIntent && (strings.Contains(text, "tải") || strings.Contains(text, "mở") || strings.Contains(text, "đưa") || strings.Contains(text, "làm sao")) {
		for _, server := range ticket.Servers {
			if strings.EqualFold(server.Software, "Bedrock") || strings.Contains(strings.ToLower(server.Software), "pocketmine") {
				return ""
			}
		}
		if len(ticket.Servers) > 0 {
			return "Được nha. Bạn dừng server và sao lưu trước, rồi tải lên và giải nén map trong Quản lý tệp. Kiểm tra level.dat nằm ngay trong thư mục map, đặt level-name trong server.properties thành tên thư mục đó, lưu rồi bật lại. Nếu map dùng mod, hãy cài đúng mod và phiên bản trước khi mở map."
		}
	}
	slots := strings.Contains(text, "max-players") || strings.Contains(text, "giới hạn người chơi") || strings.Contains(text, "tăng slot") || strings.Contains(text, "tăng số người chơi")
	if slots && len(ticket.Servers) == 1 && strings.EqualFold(ticket.Servers[0].Software, "Bedrock") {
		return "Bạn mở Tệp trong panel, chỉnh dòng max-players trong server.properties, lưu rồi khởi động lại máy chủ Bedrock. Nếu máy báo đầy dù chưa đủ slot, gửi mình dòng lỗi để kiểm tra thêm nha."
	}
	return ""
}

func webSupportRequest(ctx context.Context, key, method, path string, payload []byte) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, method, "http://127.0.0.1:3010/api/internal/support/tickets"+path, bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+key)
	if len(payload) > 0 {
		req.Header.Set("Content-Type", "application/json")
	}
	return supportHTTP.Do(req)
}

func processWebSupport(ctx context.Context, key string) error {
	for after := int64(0); ; {
		resp, err := webSupportRequest(ctx, key, http.MethodGet, fmt.Sprintf("?after=%d", after), nil)
		if err != nil {
			return err
		}
		var page struct {
			Tickets []webSupportTicket `json:"tickets"`
			Next    *int64             `json:"next"`
		}
		if resp.StatusCode != http.StatusOK {
			resp.Body.Close()
			return fmt.Errorf("ticket API returned HTTP %d", resp.StatusCode)
		}
		err = json.NewDecoder(resp.Body).Decode(&page)
		resp.Body.Close()
		if err != nil {
			return err
		}
		for _, ticket := range page.Tickets {
			text := knownSupportReply(ticket)
			if text == "" {
				continue
			}
			payload, err := json.Marshal(struct {
				TicketID  int64  `json:"ticketId"`
				MessageID int64  `json:"messageId"`
				Reply     string `json:"reply"`
			}{ticket.ID, ticket.MessageID, text})
			if err != nil {
				return err
			}
			response, err := webSupportRequest(ctx, key, http.MethodPost, "", payload)
			if err != nil {
				return err
			}
			response.Body.Close()
			if response.StatusCode != http.StatusCreated && response.StatusCode != http.StatusConflict {
				return fmt.Errorf("reply API returned HTTP %d", response.StatusCode)
			}
		}
		if page.Next == nil || *page.Next <= after {
			return nil
		}
		after = *page.Next
	}
}

// StartWebSupport handles questions with a known answer. Other tickets stay open for staff.
func StartWebSupport(ctx context.Context) {
	key := strings.TrimSpace(os.Getenv("KIYOMC_SUPPORT_API_KEY"))
	if key == "" {
		return
	}
	go func() {
		ticker := time.NewTicker(time.Minute)
		defer ticker.Stop()
		for {
			run, cancel := context.WithTimeout(ctx, 40*time.Second)
			if err := processWebSupport(run, key); err != nil && ctx.Err() == nil {
				log.Printf("KiyoMC web support: %v", err)
			}
			cancel()
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
			}
		}
	}()
}
