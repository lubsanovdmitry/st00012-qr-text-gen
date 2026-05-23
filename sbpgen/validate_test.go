package sbpgen

import (
	"strings"
	"testing"
)

func ptrInt64(v int64) *int64 {
	return &v
}

func TestValidateBankDetails(t *testing.T) {
	validRequired := RequiredDetails{
		Name:        "ООО Ромашка",
		PersonalAcc: "12345678901234567890",
		BankName:    "ПАО СБЕРБАНК",
		BIC:         "123456789",
		CorrespAcc:  "12345678901234567890",
	}

	tests := []struct {
		name    string
		details BankDetails
		wantErr bool
	}{
		{
			name: "valid only required",
			details: BankDetails{
				required: validRequired,
			},
			wantErr: false,
		},
		{
			name: "valid with optional",
			details: BankDetails{
				required: validRequired,
				optional: OptionalDetails{
					Purpose:  "Оплата услуг",
					PayeeINN: "123456789012",
				},
			},
			wantErr: false,
		},
		{
			name: "invalid required",
			details: BankDetails{
				required: RequiredDetails{
					Name:        "",
					PersonalAcc: "12345678901234567890",
					BankName:    "ПАО СБЕРБАНК",
					BIC:         "123456789",
					CorrespAcc:  "12345678901234567890",
				},
			},
			wantErr: true,
		},
		{
			name: "invalid optional",
			details: BankDetails{
				required: validRequired,
				optional: OptionalDetails{
					PayeeINN: "123",
				},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateBankDetails(tt.details)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateBankDetails() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidateRequiredDetails(t *testing.T) {
	valid := RequiredDetails{
		Name:        "ООО Ромашка",
		PersonalAcc: "12345678901234567890",
		BankName:    "ПАО СБЕРБАНК",
		BIC:         "123456789",
		CorrespAcc:  "12345678901234567890",
	}

	tests := []struct {
		name    string
		details RequiredDetails
		wantErr bool
	}{
		{
			name:    "valid",
			details: valid,
			wantErr: false,
		},
		{
			name: "empty name",
			details: RequiredDetails{
				Name:        "",
				PersonalAcc: valid.PersonalAcc,
				BankName:    valid.BankName,
				BIC:         valid.BIC,
				CorrespAcc:  valid.CorrespAcc,
			},
			wantErr: true,
		},
		{
			name: "name too long",
			details: RequiredDetails{
				Name:        strings.Repeat("а", 161),
				PersonalAcc: valid.PersonalAcc,
				BankName:    valid.BankName,
				BIC:         valid.BIC,
				CorrespAcc:  valid.CorrespAcc,
			},
			wantErr: true,
		},
		{
			name: "name exactly 160",
			details: RequiredDetails{
				Name:        strings.Repeat("а", 160),
				PersonalAcc: valid.PersonalAcc,
				BankName:    valid.BankName,
				BIC:         valid.BIC,
				CorrespAcc:  valid.CorrespAcc,
			},
			wantErr: false,
		},
		{
			name: "empty personal acc",
			details: RequiredDetails{
				Name:        valid.Name,
				PersonalAcc: "",
				BankName:    valid.BankName,
				BIC:         valid.BIC,
				CorrespAcc:  valid.CorrespAcc,
			},
			wantErr: true,
		},
		{
			name: "personal acc too short",
			details: RequiredDetails{
				Name:        valid.Name,
				PersonalAcc: "1234567890123456789",
				BankName:    valid.BankName,
				BIC:         valid.BIC,
				CorrespAcc:  valid.CorrespAcc,
			},
			wantErr: true,
		},
		{
			name: "personal acc too long",
			details: RequiredDetails{
				Name:        valid.Name,
				PersonalAcc: "123456789012345678901",
				BankName:    valid.BankName,
				BIC:         valid.BIC,
				CorrespAcc:  valid.CorrespAcc,
			},
			wantErr: true,
		},
		{
			name: "personal acc not digits",
			details: RequiredDetails{
				Name:        valid.Name,
				PersonalAcc: "1234567890123456789a",
				BankName:    valid.BankName,
				BIC:         valid.BIC,
				CorrespAcc:  valid.CorrespAcc,
			},
			wantErr: true,
		},
		{
			name: "empty bank name",
			details: RequiredDetails{
				Name:        valid.Name,
				PersonalAcc: valid.PersonalAcc,
				BankName:    "",
				BIC:         valid.BIC,
				CorrespAcc:  valid.CorrespAcc,
			},
			wantErr: true,
		},
		{
			name: "bank name too long",
			details: RequiredDetails{
				Name:        valid.Name,
				PersonalAcc: valid.PersonalAcc,
				BankName:    strings.Repeat("а", 46),
				BIC:         valid.BIC,
				CorrespAcc:  valid.CorrespAcc,
			},
			wantErr: true,
		},
		{
			name: "bank name exactly 45",
			details: RequiredDetails{
				Name:        valid.Name,
				PersonalAcc: valid.PersonalAcc,
				BankName:    strings.Repeat("а", 45),
				BIC:         valid.BIC,
				CorrespAcc:  valid.CorrespAcc,
			},
			wantErr: false,
		},
		{
			name: "empty bic",
			details: RequiredDetails{
				Name:        valid.Name,
				PersonalAcc: valid.PersonalAcc,
				BankName:    valid.BankName,
				BIC:         "",
				CorrespAcc:  valid.CorrespAcc,
			},
			wantErr: true,
		},
		{
			name: "bic too short",
			details: RequiredDetails{
				Name:        valid.Name,
				PersonalAcc: valid.PersonalAcc,
				BankName:    valid.BankName,
				BIC:         "12345678",
				CorrespAcc:  valid.CorrespAcc,
			},
			wantErr: true,
		},
		{
			name: "bic too long",
			details: RequiredDetails{
				Name:        valid.Name,
				PersonalAcc: valid.PersonalAcc,
				BankName:    valid.BankName,
				BIC:         "1234567890",
				CorrespAcc:  valid.CorrespAcc,
			},
			wantErr: true,
		},
		{
			name: "bic not digits",
			details: RequiredDetails{
				Name:        valid.Name,
				PersonalAcc: valid.PersonalAcc,
				BankName:    valid.BankName,
				BIC:         "12345678a",
				CorrespAcc:  valid.CorrespAcc,
			},
			wantErr: true,
		},
		{
			name: "empty corresp acc",
			details: RequiredDetails{
				Name:        valid.Name,
				PersonalAcc: valid.PersonalAcc,
				BankName:    valid.BankName,
				BIC:         valid.BIC,
				CorrespAcc:  "",
			},
			wantErr: true,
		},
		{
			name: "corresp acc too short",
			details: RequiredDetails{
				Name:        valid.Name,
				PersonalAcc: valid.PersonalAcc,
				BankName:    valid.BankName,
				BIC:         valid.BIC,
				CorrespAcc:  "1234567890123456789",
			},
			wantErr: true,
		},
		{
			name: "corresp acc too long",
			details: RequiredDetails{
				Name:        valid.Name,
				PersonalAcc: valid.PersonalAcc,
				BankName:    valid.BankName,
				BIC:         valid.BIC,
				CorrespAcc:  "123456789012345678901",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateRequiredDetails(tt.details)
			if (err != nil) != tt.wantErr {
				t.Errorf("validateRequiredDetails() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidateOptionalDetails(t *testing.T) {
	tests := []struct {
		name    string
		details OptionalDetails
		wantErr bool
	}{
		{
			name:    "empty optional",
			details: OptionalDetails{},
			wantErr: false,
		},
		{
			name: "valid sum",
			details: OptionalDetails{
				Sum: ptrInt64(100),
			},
			wantErr: false,
		},
		{
			name: "sum negative",
			details: OptionalDetails{
				Sum: ptrInt64(-1),
			},
			wantErr: true,
		},
		{
			name: "sum too large",
			details: OptionalDetails{
				Sum: ptrInt64(999999999999999999 + 1),
			},
			wantErr: true,
		},
		{
			name: "sum exactly max",
			details: OptionalDetails{
				Sum: ptrInt64(999999999999999999),
			},
			wantErr: false,
		},
		{
			name: "purpose too long",
			details: OptionalDetails{
				Purpose: strings.Repeat("а", 211),
			},
			wantErr: true,
		},
		{
			name: "purpose exactly 210",
			details: OptionalDetails{
				Purpose: strings.Repeat("а", 210),
			},
			wantErr: false,
		},
		{
			name: "payee inn too short",
			details: OptionalDetails{
				PayeeINN: "12345678901",
			},
			wantErr: true,
		},
		{
			name: "payee inn too long",
			details: OptionalDetails{
				PayeeINN: "1234567890123",
			},
			wantErr: true,
		},
		{
			name: "payee inn exactly 12",
			details: OptionalDetails{
				PayeeINN: "123456789012",
			},
			wantErr: false,
		},
		{
			name: "payer inn too short",
			details: OptionalDetails{
				PayerINN: "12345678901",
			},
			wantErr: true,
		},
		{
			name: "payer inn too long",
			details: OptionalDetails{
				PayerINN: "1234567890123",
			},
			wantErr: true,
		},
		{
			name: "payer inn exactly 12",
			details: OptionalDetails{
				PayerINN: "123456789012",
			},
			wantErr: false,
		},
		{
			name: "drawer status too long",
			details: OptionalDetails{
				DrawerStatus: "123",
			},
			wantErr: true,
		},
		{
			name: "drawer status exactly 2",
			details: OptionalDetails{
				DrawerStatus: "12",
			},
			wantErr: false,
		},
		{
			name: "drawer status exactly 1",
			details: OptionalDetails{
				DrawerStatus: "1",
			},
			wantErr: false,
		},
		{
			name: "kpp too short",
			details: OptionalDetails{
				KPP: "12345678",
			},
			wantErr: true,
		},
		{
			name: "kpp too long",
			details: OptionalDetails{
				KPP: "1234567890",
			},
			wantErr: true,
		},
		{
			name: "kpp exactly 9",
			details: OptionalDetails{
				KPP: "123456789",
			},
			wantErr: false,
		},
		{
			name: "cbc too long",
			details: OptionalDetails{
				CBC: strings.Repeat("1", 21),
			},
			wantErr: true,
		},
		{
			name: "cbc exactly 20",
			details: OptionalDetails{
				CBC: strings.Repeat("1", 20),
			},
			wantErr: false,
		},
		{
			name: "cbc empty allowed",
			details: OptionalDetails{
				CBC: "",
			},
			wantErr: false,
		},
		{
			name: "oktmo too long",
			details: OptionalDetails{
				OKTMO: strings.Repeat("1", 12),
			},
			wantErr: true,
		},
		{
			name: "oktmo exactly 11",
			details: OptionalDetails{
				OKTMO: strings.Repeat("1", 11),
			},
			wantErr: false,
		},
		{
			name: "oktmo exactly 1",
			details: OptionalDetails{
				OKTMO: "1",
			},
			wantErr: false,
		},
		{
			name: "payt reason too long",
			details: OptionalDetails{
				PaytReason: "123",
			},
			wantErr: true,
		},
		{
			name: "payt reason exactly 2",
			details: OptionalDetails{
				PaytReason: "12",
			},
			wantErr: false,
		},
		{
			name: "tax period too long",
			details: OptionalDetails{
				TaxPeriod: strings.Repeat("1", 11),
			},
			wantErr: true,
		},
		{
			name: "tax period exactly 10",
			details: OptionalDetails{
				TaxPeriod: strings.Repeat("1", 10),
			},
			wantErr: false,
		},
		{
			name: "doc no too long",
			details: OptionalDetails{
				DocNo: strings.Repeat("1", 16),
			},
			wantErr: true,
		},
		{
			name: "doc no exactly 15",
			details: OptionalDetails{
				DocNo: strings.Repeat("1", 15),
			},
			wantErr: false,
		},
		{
			name: "doc date too long",
			details: OptionalDetails{
				DocDate: strings.Repeat("1", 11),
			},
			wantErr: true,
		},
		{
			name: "doc date exactly 10",
			details: OptionalDetails{
				DocDate: strings.Repeat("1", 10),
			},
			wantErr: false,
		},
		{
			name: "tax paytkind too long",
			details: OptionalDetails{
				TaxPaytkind: "123",
			},
			wantErr: true,
		},
		{
			name: "tax paytkind exactly 2",
			details: OptionalDetails{
				TaxPaytkind: "12",
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateOptionalDetails(tt.details)
			if (err != nil) != tt.wantErr {
				t.Errorf("validateOptionalDetails() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestIsAllDigits(t *testing.T) {
	tests := []struct {
		name string
		s    string
		want bool
	}{
		{"empty", "", true},
		{"only digits", "1234567890", true},
		{"with letter", "123a", false},
		{"with space", "123 456", false},
		{"with unicode digit", "١٢٣", false},
		{"with sign", "-123", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := isAllDigits(tt.s)
			if got != tt.want {
				t.Errorf("isAllDigits(%q) = %v, want %v", tt.s, got, tt.want)
			}
		})
	}
}
