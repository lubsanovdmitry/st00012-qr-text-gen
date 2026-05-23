package sbpgen

import (
	"strings"
	"testing"
)

func TestGenerateST(t *testing.T) {
	validRequired := RequiredDetails{
		Name:        "ООО Ромашка",
		PersonalAcc: "12345678901234567890",
		BankName:    "ПАО СБЕРБАНК",
		BIC:         "123456789",
		CorrespAcc:  "12345678901234567890",
	}

	tests := []struct {
		name       string
		details    BankDetails
		wantErr    bool
		wantPrefix string
		wantParts  []string
		notWant    []string
	}{
		{
			name: "invalid details",
			details: BankDetails{
				required: RequiredDetails{
					Name: "",
				},
			},
			wantErr: true,
		},
		{
			name: "only required fields",
			details: BankDetails{
				required: validRequired,
			},
			wantErr:    false,
			wantPrefix: "ST00012",
			wantParts: []string{
				"|Name=ООО Ромашка",
				"|PersonalAcc=12345678901234567890",
				"|BankName=ПАО СБЕРБАНК",
				"|BIC=123456789",
				"|CorrespAcc=12345678901234567890",
			},
		},
		{
			name: "required with some optional strings",
			details: BankDetails{
				required: validRequired,
				optional: OptionalDetails{
					Purpose:  "Оплата услуг",
					PayeeINN: "123456789012",
				},
			},
			wantErr:    false,
			wantPrefix: "ST00012",
			wantParts: []string{
				"|Purpose=Оплата услуг",
				"|PayeeINN=123456789012",
			},
			notWant: []string{
				"|PayerINN=",
				"|KPP=",
			},
		},
		{
			name: "required with pointer optional set",
			details: BankDetails{
				required: validRequired,
				optional: OptionalDetails{
					Sum: ptrInt64(15000),
				},
			},
			wantErr:    false,
			wantPrefix: "ST00012",
			wantParts: []string{
				"|Sum=15000",
			},
		},
		{
			name: "required with pointer optional nil",
			details: BankDetails{
				required: validRequired,
				optional: OptionalDetails{
					Sum: nil,
				},
			},
			wantErr:    false,
			wantPrefix: "ST00012",
			notWant: []string{
				"|Sum=",
			},
		},
		{
			name: "empty optional strings are omitted",
			details: BankDetails{
				required: validRequired,
				optional: OptionalDetails{
					Purpose: "",
					KPP:     "",
				},
			},
			wantErr:    false,
			wantPrefix: "ST00012",
			notWant: []string{
				"|Purpose=",
				"|KPP=",
			},
		},
		{
			name: "multiple optional fields mixed",
			details: BankDetails{
				required: validRequired,
				optional: OptionalDetails{
					Purpose:  "Тестовый платеж",
					PayeeINN: "987654321098",
					Sum:      ptrInt64(999),
					AddAmount: ptrInt64(10),
					KPP:      "",
				},
			},
			wantErr:    false,
			wantPrefix: "ST00012",
			wantParts: []string{
				"|Purpose=Тестовый платеж",
				"|PayeeINN=987654321098",
				"|Sum=999",
				"|AddAmount=10",
			},
			notWant: []string{
				"|KPP=",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := GenerateST(tt.details)
			if (err != nil) != tt.wantErr {
				t.Fatalf("GenerateST() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}

			if !strings.HasPrefix(got, tt.wantPrefix) {
				t.Errorf("GenerateST() result = %q, want prefix %q", got, tt.wantPrefix)
			}

			for _, part := range tt.wantParts {
				if !strings.Contains(got, part) {
					t.Errorf("GenerateST() result missing expected part %q, got %q", part, got)
				}
			}

			for _, part := range tt.notWant {
				if strings.Contains(got, part) {
					t.Errorf("GenerateST() result contains unexpected part %q, got %q", part, got)
				}
			}
		})
	}
}
