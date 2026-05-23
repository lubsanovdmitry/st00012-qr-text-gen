package sbpgen

import (
	"fmt"
	"unicode/utf8"
)

func ValidateBankDetails(details BankDetails) error {
	if err := validateRequiredDetails(details.required); err != nil {
		return err
	}
	if err := validateOptionalDetails(details.optional); err != nil {
		return err
	}
	return nil
}

func validateRequiredDetails(details RequiredDetails) error {
	nameLen := utf8.RuneCountInString(details.Name)
	if nameLen == 0 {
		return fmt.Errorf("Name — обязательный реквизит.")
	}
	if nameLen > 160 {
		return fmt.Errorf("Длина Name превышает допустимую")
	}

	personalAccLen := utf8.RuneCountInString(details.PersonalAcc)
	if personalAccLen == 0 {
		return fmt.Errorf("PersonalAcc — обязательный реквизит.")
	}
	if personalAccLen != 20 {
		return fmt.Errorf("Длина PersonalAcc должна быть 20 знаков")
	}
	if !isAllDigits(details.PersonalAcc) {
		return fmt.Errorf("PersonalAcc должен содержать только числа")
	}

	bankNameLen := utf8.RuneCountInString(details.BankName)
	if bankNameLen == 0 {
		return fmt.Errorf("BankName — обязательный реквизит.")
	}
	if bankNameLen > 45 {
		return fmt.Errorf("Длина BankName превышает допустимую")
	}

	bicLen := utf8.RuneCountInString(details.BIC)
	if bicLen == 0 {
		return fmt.Errorf("BIC — обязательный реквизит.")
	}
	if bicLen != 9 {
		return fmt.Errorf("Длина BIC должна быть 9 знаков")
	}
	if !isAllDigits(details.BIC) {
		return fmt.Errorf("BIC должен содержать только числа")
	}

	correspAccLen := utf8.RuneCountInString(details.CorrespAcc)
	if correspAccLen == 0 {
		return fmt.Errorf("CorrespAcc — обязательный реквизит.")
	}
	if correspAccLen != 20 {
		return fmt.Errorf("Длина CorrespAcc должна быть 20 знаков")
	}

	return nil
}

func validateOptionalDetails(details OptionalDetails) error {
	if details.Sum != nil {
		if *details.Sum < 0 {
			return fmt.Errorf("Sum не может быть отрицательным")
		}
		if *details.Sum > 999999999999999999 {
			return fmt.Errorf("Sum превышает допустимое количество знаков (18)")
		}
	}

	if purposeLen := utf8.RuneCountInString(details.Purpose); purposeLen > 210 {
		return fmt.Errorf("Длина Purpose превышает допустимую")
	}

	if payeeInnLen := utf8.RuneCountInString(details.PayeeINN); payeeInnLen > 0 && payeeInnLen != 12 {
		return fmt.Errorf("Длина PayeeINN должна быть 12 знаков")
	}

	if payerInnLen := utf8.RuneCountInString(details.PayerINN); payerInnLen > 0 && payerInnLen != 12 {
		return fmt.Errorf("Длина PayerINN должна быть 12 знаков")
	}

	if drawerStatusLen := utf8.RuneCountInString(details.DrawerStatus); drawerStatusLen > 0 && (drawerStatusLen < 1 || drawerStatusLen > 2) {
		return fmt.Errorf("Длина DrawerStatus должна быть 1-2 знака")
	}

	if kppLen := utf8.RuneCountInString(details.KPP); kppLen > 0 && kppLen != 9 {
		return fmt.Errorf("Длина KPP должна быть 9 знаков")
	}

	if cbcLen := utf8.RuneCountInString(details.CBC); cbcLen > 20 {
		return fmt.Errorf("Длина CBC превышает допустимую")
	}

	if oktmoLen := utf8.RuneCountInString(details.OKTMO); oktmoLen > 0 && (oktmoLen < 1 || oktmoLen > 11) {
		return fmt.Errorf("Длина OKTMO должна быть 1-11 знаков")
	}

	if paytReasonLen := utf8.RuneCountInString(details.PaytReason); paytReasonLen > 0 && (paytReasonLen < 1 || paytReasonLen > 2) {
		return fmt.Errorf("Длина PaytReason должна быть 1-2 значный")
	}

	if taxPeriodLen := utf8.RuneCountInString(details.TaxPeriod); taxPeriodLen > 0 && (taxPeriodLen < 1 || taxPeriodLen > 10) {
		return fmt.Errorf("Длина TaxPeriod должна быть 1-10 знаков")
	}

	if docNoLen := utf8.RuneCountInString(details.DocNo); docNoLen > 15 {
		return fmt.Errorf("Длина DocNo превышает допустимую")
	}

	if docDateLen := utf8.RuneCountInString(details.DocDate); docDateLen > 10 {
		return fmt.Errorf("Длина DocDate превышает допустимую")
	}

	if taxPaytkindLen := utf8.RuneCountInString(details.TaxPaytkind); taxPaytkindLen > 0 && (taxPaytkindLen < 1 || taxPaytkindLen > 2) {
		return fmt.Errorf("Длина TaxPaytkind должна быть 1-2 значный")
	}

	return nil
}

func isAllDigits(s string) bool {
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}
