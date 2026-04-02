package odoo

import (
	"fmt"
	"net/url"
	"strings"
)

// Odoo URL path → 모델명 매핑 (Odoo 19 기준)
var pathModelMap = map[string]string{
	"crm":               "crm.lead",
	"contacts":          "res.partner",
	"customers":         "res.partner",
	"calendar":          "calendar.event",
	"employees":         "hr.employee",
	"bills":             "account.move",
	"customer-invoices": "account.move",
	"vendor-bills":      "account.move",
	"entries":           "account.move",
	"deliveries":        "stock.picking",
	"internal":          "stock.picking",
	"receipts":          "stock.picking",
	"documents":         "documents.document",
	"all-tasks":         "project.task",
	"sales":             "sale.order",
	"purchase":          "purchase.order",
	"inventory":         "product.product",
	"products":          "product.template",
	"manufacturing":     "mrp.production",
	"timesheets":        "account.analytic.line",
	"expenses":          "hr.expense",
	"time-off":          "hr.leave",
	"recruitment":       "hr.applicant",
	"referrals":         "hr.referral",
	"fleet":             "fleet.vehicle",
	"maintenance":       "maintenance.request",
	"helpdesk":          "helpdesk.ticket",
	"appointments":      "appointment.type",
	"surveys":           "survey.survey",
	"email-marketing":   "mailing.mailing",
	"sms-marketing":     "mailing.mailing",
	"events":            "event.event",
	"lunch":             "lunch.order",
	"discuss":           "mail.channel",
	"approvals":         "approval.request",
	"sign":              "sign.request",
	"subscriptions":     "sale.order",
	"rental":            "sale.order",
}

// ModelFromPath는 URL 경로 세그먼트를 Odoo 모델명으로 변환한다.
func ModelFromPath(path string) (string, bool) {
	model, ok := pathModelMap[path]
	return model, ok
}

// ModelFromURL은 전체 URL을 파싱하여 Odoo 모델명을 반환한다.
func ModelFromURL(rawURL string) (string, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return "", fmt.Errorf("URL 파싱 실패: %w", err)
	}

	segments := strings.Split(strings.Trim(u.Path, "/"), "/")

	var pathKey string
	for i, seg := range segments {
		if seg == "odoo" && i+1 < len(segments) {
			pathKey = segments[i+1]
			break
		}
	}

	if pathKey == "" {
		return "", fmt.Errorf("URL에서 모델 경로를 찾을 수 없음: %s", rawURL)
	}

	model, ok := ModelFromPath(pathKey)
	if !ok {
		return "", fmt.Errorf("알 수 없는 경로: %q (URL: %s)", pathKey, rawURL)
	}

	return model, nil
}
