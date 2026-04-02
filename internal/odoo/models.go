package odoo

// FieldDef는 Odoo 모델의 필드 정의를 나타낸다.
type FieldDef struct {
	String    string          `json:"string"`
	Type      string          `json:"type"`
	Required  bool            `json:"required"`
	Readonly  bool            `json:"readonly"`
	Selection [][]interface{} `json:"selection,omitempty"`
	Relation  string          `json:"relation,omitempty"`
	Help      string          `json:"help,omitempty"`
}

// DefaultFields는 일반적인 Odoo 모델의 기본 필드 목록을 제공한다.
var DefaultFields = map[string][]string{
	"crm.lead":         {"name", "partner_id", "stage_id", "user_id", "expected_revenue", "probability", "date_deadline"},
	"res.partner":      {"name", "email", "phone", "city", "country_id", "is_company"},
	"sale.order":       {"name", "partner_id", "state", "amount_total", "date_order", "user_id"},
	"purchase.order":   {"name", "partner_id", "state", "amount_total", "date_order", "user_id"},
	"account.move":     {"name", "partner_id", "state", "amount_total", "invoice_date", "journal_id"},
	"stock.picking":    {"name", "partner_id", "state", "scheduled_date", "picking_type_id"},
	"project.task":     {"name", "project_id", "user_ids", "stage_id", "date_deadline", "priority"},
	"hr.employee":      {"name", "job_id", "department_id", "work_email", "work_phone"},
	"product.template": {"name", "list_price", "standard_price", "categ_id", "active"},
}

// FieldsForModel은 주어진 모델의 기본 필드 목록을 반환한다.
// 등록되지 않은 모델의 경우 기본 필드를 반환한다.
func FieldsForModel(model string) []string {
	if fields, ok := DefaultFields[model]; ok {
		return fields
	}
	return []string{"id", "display_name"}
}
