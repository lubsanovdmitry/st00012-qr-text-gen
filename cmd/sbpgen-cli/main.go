package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/lubsanovdmitry/st00012-qr-text-gen/sbpgen"
	"github.com/spf13/cobra"
)

var (
	// Required flags
	name        string
	personalAcc string
	bankName    string
	bic         string
	correspAcc  string

	// Optional flags
	sum             string
	purpose         string
	payeeINN        string
	payerINN        string
	drawerStatus    string
	kpp             string
	cbc             string
	oktmo           string
	paytReason      string
	taxPeriod       string
	docNo           string
	docDate         string
	taxPaytkind     string
	lastName        string
	firstName       string
	middleName      string
	payerAddress    string
	personalAccount string
	docIdx          string
	pensAcc         string
	contract        string
	persAcc         string
	flat            string
	phone           string
	payerIdType     string
	payerIdNum      string
	childFio        string
	birthDate       string
	paymTerm        string
	paymPeriod      string
	category        string
	serviceName     string
	counterId       string
	counterVal      string
	quittId         string
	quittDate       string
	instNum         string
	classNum        string
	specFio         string
	addAmount       int64
	ruleId          string
	execid          string
	regType         string
	uIN             string
	techCode        string
)

var rootCmd = &cobra.Command{
	Use:          "sbpgen-cli",
	Short:        "Генератор текста в формате ST0001 для QR-кодов СБП/банковских переводов",
		Long:         `Инструмент командной строки для генерации реквизитов банковского перевода в формате ST0001 для последующего использования в генераторах QR-кодов.`,
	SilenceUsage: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		details := sbpgen.BankDetails{}

		// Set required fields
		if name == "" || personalAcc == "" || bankName == "" || bic == "" || correspAcc == "" {
			return fmt.Errorf("все обязательные флаги должны быть указаны: --Name, --PersonalAcc, --BankName, --BIC, --CorrespAcc")
		}

		details.SetRequired(sbpgen.RequiredDetails{
			Name:        name,
			PersonalAcc: personalAcc,
			BankName:    bankName,
			BIC:         bic,
			CorrespAcc:  correspAcc,
		})

		// Set optional fields
		optional := sbpgen.OptionalDetails{}
		if cmd.Flags().Changed("Sum") {
			sum = strings.ReplaceAll(sum, ".", "")
			sum = strings.ReplaceAll(sum, ",", "")
			sumInt, err := strconv.ParseInt(sum, 10, 64)
			if err != nil {
				return err
			}
			optional.Sum = &sumInt
		}
		if purpose != "" {
			optional.Purpose = purpose
		}
		if payeeINN != "" {
			optional.PayeeINN = payeeINN
		}
		if payerINN != "" {
			optional.PayerINN = payerINN
		}
		if drawerStatus != "" {
			optional.DrawerStatus = drawerStatus
		}
		if kpp != "" {
			optional.KPP = kpp
		}
		if cbc != "" {
			optional.CBC = cbc
		}
		if oktmo != "" {
			optional.OKTMO = oktmo
		}
		if paytReason != "" {
			optional.PaytReason = paytReason
		}
		if taxPeriod != "" {
			optional.TaxPeriod = taxPeriod
		}
		if docNo != "" {
			optional.DocNo = docNo
		}
		if docDate != "" {
			optional.DocDate = docDate
		}
		if taxPaytkind != "" {
			optional.TaxPaytkind = taxPaytkind
		}
		if lastName != "" {
			optional.LastName = lastName
		}
		if firstName != "" {
			optional.FirstName = firstName
		}
		if middleName != "" {
			optional.MiddleName = middleName
		}
		if payerAddress != "" {
			optional.PayerAddress = payerAddress
		}
		if personalAccount != "" {
			optional.PersonalAccount = personalAccount
		}
		if docIdx != "" {
			optional.DocIdx = docIdx
		}
		if pensAcc != "" {
			optional.PensAcc = pensAcc
		}
		if contract != "" {
			optional.Contract = contract
		}
		if persAcc != "" {
			optional.PersAcc = persAcc
		}
		if flat != "" {
			optional.Flat = flat
		}
		if phone != "" {
			optional.Phone = phone
		}
		if payerIdType != "" {
			optional.PayerIdType = payerIdType
		}
		if payerIdNum != "" {
			optional.PayerIdNum = payerIdNum
		}
		if childFio != "" {
			optional.ChildFio = childFio
		}
		if birthDate != "" {
			optional.BirthDate = birthDate
		}
		if paymTerm != "" {
			optional.PaymTerm = paymTerm
		}
		if paymPeriod != "" {
			optional.PaymPeriod = paymPeriod
		}
		if category != "" {
			optional.Category = category
		}
		if serviceName != "" {
			optional.ServiceName = serviceName
		}
		if counterId != "" {
			optional.CounterId = counterId
		}
		if counterVal != "" {
			optional.CounterVal = counterVal
		}
		if quittId != "" {
			optional.QuittId = quittId
		}
		if quittDate != "" {
			optional.QuittDate = quittDate
		}
		if instNum != "" {
			optional.InstNum = instNum
		}
		if classNum != "" {
			optional.ClassNum = classNum
		}
		if specFio != "" {
			optional.SpecFio = specFio
		}
		if cmd.Flags().Changed("AddAmount") {
			optional.AddAmount = &addAmount
		}
		if ruleId != "" {
			optional.RuleId = ruleId
		}
		if execid != "" {
			optional.Execid = execid
		}
		if regType != "" {
			optional.RegType = regType
		}
		if uIN != "" {
			optional.UIN = uIN
		}
		if techCode != "" {
			optional.TechCode = techCode
		}

		details.SetOptional(optional)

		result, err := sbpgen.GenerateST(details)
		if err != nil {
			return err
		}

		fmt.Println(result)
		return nil
	},
}

func init() {
	// Required
	rootCmd.Flags().StringVar(&name, "Name", "", "Обязательный. Наименование получателя (макс. 160 символов)")
	rootCmd.Flags().StringVar(&personalAcc, "PersonalAcc", "", "Обязательный. Расчетный счет получателя (20 цифр)")
	rootCmd.Flags().StringVar(&bankName, "BankName", "", "Обязательный. Наименование банка (макс. 45 символов)")
	rootCmd.Flags().StringVar(&bic, "BIC", "", "Обязательный. БИК (9 цифр)")
	rootCmd.Flags().StringVar(&correspAcc, "CorrespAcc", "", "Обязательный. Корреспондентский счет (20 символов)")

	rootCmd.Flags().StringVar(&sum, "Sum", "", "Необязательный. Сумма в копейках (макс. 18 цифр). Разделители дробной части (.,) будут удалены")
	rootCmd.Flags().StringVar(&purpose, "Purpose", "", "Необязательный. Назначение платежа (макс. 210 символов)")
	rootCmd.Flags().StringVar(&payeeINN, "PayeeINN", "", "Необязательный. ИНН получателя (12 символов)")
	rootCmd.Flags().StringVar(&payerINN, "PayerINN", "", "Необязательный. ИНН плательщика (12 символов)")
	rootCmd.Flags().StringVar(&drawerStatus, "DrawerStatus", "", "Необязательный. Статус составителя (1-2 символа)")
	rootCmd.Flags().StringVar(&kpp, "KPP", "", "Необязательный. КПП (9 символов)")
	rootCmd.Flags().StringVar(&cbc, "CBC", "", "Необязательный. КБК (макс. 20 символов)")
	rootCmd.Flags().StringVar(&oktmo, "OKTMO", "", "Необязательный. ОКТМО (1-11 символов)")
	rootCmd.Flags().StringVar(&paytReason, "PaytReason", "", "Необязательный. Основание налогового платежа (1-2 символа)")
	rootCmd.Flags().StringVar(&taxPeriod, "TaxPeriod", "", "Необязательный. Налоговый период (1-10 символов)")
	rootCmd.Flags().StringVar(&docNo, "DocNo", "", "Необязательный. Номер документа (макс. 15 символов)")
	rootCmd.Flags().StringVar(&docDate, "DocDate", "", "Необязательный. Дата документа (макс. 10 символов)")
	rootCmd.Flags().StringVar(&taxPaytkind, "TaxPaytkind", "", "Необязательный. Вид налогового платежа (1-2 символа)")
	rootCmd.Flags().StringVar(&lastName, "LastName", "", "Необязательный. Фамилия плательщика")
	rootCmd.Flags().StringVar(&firstName, "FirstName", "", "Необязательный. Имя плательщика")
	rootCmd.Flags().StringVar(&middleName, "MiddleName", "", "Необязательный. Отчество плательщика")
	rootCmd.Flags().StringVar(&payerAddress, "PayerAddress", "", "Необязательный. Адрес плательщика")
	rootCmd.Flags().StringVar(&personalAccount, "PersonalAccount", "", "Необязательный. Лицевой счет")
	rootCmd.Flags().StringVar(&docIdx, "DocIdx", "", "Необязательный. Индекс документа")
	rootCmd.Flags().StringVar(&pensAcc, "PensAcc", "", "Необязательный. Пенсионный счет")
	rootCmd.Flags().StringVar(&contract, "Contract", "", "Необязательный. Договор")
	rootCmd.Flags().StringVar(&persAcc, "PersAcc", "", "Необязательный. Лицевой счет")
	rootCmd.Flags().StringVar(&flat, "Flat", "", "Необязательный. Квартира")
	rootCmd.Flags().StringVar(&phone, "Phone", "", "Необязательный. Телефон")
	rootCmd.Flags().StringVar(&payerIdType, "PayerIdType", "", "Необязательный. Тип документа плательщика")
	rootCmd.Flags().StringVar(&payerIdNum, "PayerIdNum", "", "Необязательный. Номер документа плательщика")
	rootCmd.Flags().StringVar(&childFio, "ChildFio", "", "Необязательный. ФИО ребенка")
	rootCmd.Flags().StringVar(&birthDate, "BirthDate", "", "Необязательный. Дата рождения")
	rootCmd.Flags().StringVar(&paymTerm, "PaymTerm", "", "Необязательный. Срок платежа")
	rootCmd.Flags().StringVar(&paymPeriod, "PaymPeriod", "", "Необязательный. Период оплаты")
	rootCmd.Flags().StringVar(&category, "Category", "", "Необязательный. Категория")
	rootCmd.Flags().StringVar(&serviceName, "ServiceName", "", "Необязательный. Наименование услуги")
	rootCmd.Flags().StringVar(&counterId, "CounterId", "", "Необязательный. Идентификатор счетчика")
	rootCmd.Flags().StringVar(&counterVal, "CounterVal", "", "Необязательный. Показание счетчика")
	rootCmd.Flags().StringVar(&quittId, "QuittId", "", "Необязательный. Идентификатор квитанции")
	rootCmd.Flags().StringVar(&quittDate, "QuittDate", "", "Необязательный. Дата квитанции")
	rootCmd.Flags().StringVar(&instNum, "InstNum", "", "Необязательный. Номер учреждения")
	rootCmd.Flags().StringVar(&classNum, "ClassNum", "", "Необязательный. Номер класса")
	rootCmd.Flags().StringVar(&specFio, "SpecFio", "", "Необязательный. ФИО специалиста")
	rootCmd.Flags().Int64Var(&addAmount, "AddAmount", 0, "Необязательный. Дополнительная сумма")
	rootCmd.Flags().StringVar(&ruleId, "RuleId", "", "Необязательный. Идентификатор правила")
	rootCmd.Flags().StringVar(&execid, "Execid", "", "Необязательный. Идентификатор исполнителя")
	rootCmd.Flags().StringVar(&regType, "RegType", "", "Необязательный. Тип регистрации")
	rootCmd.Flags().StringVar(&uIN, "UIN", "", "Необязательный. УИН")
	rootCmd.Flags().StringVar(&techCode, "TechCode", "", "Необязательный. Технический код")
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
