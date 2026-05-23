package sbpgen

type RequiredDetails struct {
	Name        string // Макс. 160 знаков
	PersonalAcc string // 20 знаков, только числа
	BankName    string // Макс. 45 знаков
	BIC         string // 9 знаков, только числа
	CorrespAcc  string // 20 знаков
}

type OptionalDetails struct {
	Sum             *int64 //Макс. 18 знаков, в копейках
	Purpose         string // Макс. 210 знаков
	PayeeINN        string // 12 знаков
	PayerINN        string // 12 знаков
	DrawerStatus    string // 1-2 знака
	KPP             string // 9 знаков
	CBC             string //  0-20 знаков
	OKTMO           string //1-11 знаков
	PaytReason      string //  1-2 значный
	TaxPeriod       string // 1-10 знков
	DocNo           string // до 15 символов
	DocDate         string // до 10 символов
	TaxPaytkind     string // 1-2 значный
	LastName        string
	FirstName       string
	MiddleName      string
	PayerAddress    string
	PersonalAccount string
	DocIdx          string
	PensAcc         string
	Contract        string
	PersAcc         string
	Flat            string
	Phone           string
	PayerIdType     string
	PayerIdNum      string
	ChildFio        string
	BirthDate       string
	PaymTerm        string
	PaymPeriod      string
	Category        string
	ServiceName     string
	CounterId       string
	CounterVal      string
	QuittId         string
	QuittDate       string
	InstNum         string
	ClassNum        string
	SpecFio         string
	AddAmount       *int64
	RuleId          string
	Execid          string
	RegType         string
	UIN             string
	TechCode        string
}

type BankDetails struct {
	required RequiredDetails
	optional OptionalDetails
}

func (bd *BankDetails) SetRequired(req RequiredDetails) {
	bd.required = req
}

func (bd *BankDetails) SetOptional(opt OptionalDetails) {
	bd.optional = opt
}
