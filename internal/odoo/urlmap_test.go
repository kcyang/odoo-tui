package odoo

import "testing"

func TestModelFromURL(t *testing.T) {
	tests := []struct {
		name    string
		rawURL  string
		want    string
		wantErr bool
	}{
		{"CRM 기본", "https://gnstudio001.odoo.com/odoo/crm", "crm.lead", false},
		{"CRM 디버그", "https://gnstudio001.odoo.com/odoo/crm?debug=1", "crm.lead", false},
		{"연락처", "https://gnstudio001.odoo.com/odoo/contacts", "res.partner", false},
		{"판매", "https://gnstudio001.odoo.com/odoo/sales", "sale.order", false},
		{"직원", "https://gnstudio001.odoo.com/odoo/employees", "hr.employee", false},
		{"알 수 없는 경로", "https://gnstudio001.odoo.com/odoo/unknown-path", "", true},
		{"빈 경로", "https://gnstudio001.odoo.com/", "", true},
		{"잘못된 URL", "not-a-url", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ModelFromURL(tt.rawURL)
			if (err != nil) != tt.wantErr {
				t.Errorf("ModelFromURL(%q) error = %v, wantErr %v", tt.rawURL, err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("ModelFromURL(%q) = %q, want %q", tt.rawURL, got, tt.want)
			}
		})
	}
}

func TestModelFromPath(t *testing.T) {
	tests := []struct {
		path string
		want string
		ok   bool
	}{
		{"crm", "crm.lead", true},
		{"contacts", "res.partner", true},
		{"unknown", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			got, ok := ModelFromPath(tt.path)
			if ok != tt.ok {
				t.Errorf("ModelFromPath(%q) ok = %v, want %v", tt.path, ok, tt.ok)
			}
			if got != tt.want {
				t.Errorf("ModelFromPath(%q) = %q, want %q", tt.path, got, tt.want)
			}
		})
	}
}
