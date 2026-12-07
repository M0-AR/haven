package detect

type Pack struct {
	Code     string   `json:"code"`
	Name     string   `json:"name"`
	Law      string   `json:"law"`
	Timezone string   `json:"timezone"`
	Currency string   `json:"currency"`
	Types    []string `json:"types"`
}

var universalTypes = []string{
	"email", "phone", "credit_card", "iban", "name", "address", "date_of_birth", "amount",
}

var Packs = map[string]Pack{
	"AE": {Code: "AE", Name: "United Arab Emirates", Law: "UAE Personal Data Protection Law (Decree-Law 45 of 2021)", Timezone: "Asia/Dubai", Currency: "AED",
		Types: []string{"emirates_id", "iban", "phone", "email", "name", "address", "credit_card", "amount", "date_of_birth"}},
	"SA": {Code: "SA", Name: "Saudi Arabia", Law: "Saudi Personal Data Protection Law (SDAIA)", Timezone: "Asia/Riyadh", Currency: "SAR",
		Types: []string{"saudi_id", "iban", "phone", "email", "name", "address", "credit_card", "amount", "date_of_birth"}},
	"QA": {Code: "QA", Name: "Qatar", Law: "Qatar Personal Data Privacy Protection Law (Law 13 of 2016)", Timezone: "Asia/Qatar", Currency: "QAR",
		Types: []string{"qatar_id", "iban", "phone", "email", "name", "address", "credit_card", "amount", "date_of_birth"}},
	"EG": {Code: "EG", Name: "Egypt", Law: "Egypt Personal Data Protection Law (Law 151 of 2020)", Timezone: "Africa/Cairo", Currency: "EGP",
		Types: []string{"egypt_id", "iban", "phone", "email", "name", "address", "credit_card", "amount", "date_of_birth"}},
	"GB": {Code: "GB", Name: "United Kingdom", Law: "UK GDPR and Data Protection Act 2018", Timezone: "Europe/London", Currency: "GBP",
		Types: []string{"uk_nino", "iban", "phone", "email", "name", "address", "credit_card", "amount", "date_of_birth"}},
	"US": {Code: "US", Name: "United States", Law: "State privacy laws and sector rules (HIPAA, GLBA, CCPA/CPRA)", Timezone: "America/New_York", Currency: "USD",
		Types: []string{"us_ssn", "phone", "email", "name", "address", "credit_card", "amount", "date_of_birth"}},
	"DE": {Code: "DE", Name: "Germany", Law: "EU GDPR", Timezone: "Europe/Berlin", Currency: "EUR",
		Types: []string{"iban", "phone", "email", "name", "address", "credit_card", "amount", "date_of_birth"}},
	"FR": {Code: "FR", Name: "France", Law: "EU GDPR", Timezone: "Europe/Paris", Currency: "EUR",
		Types: []string{"iban", "phone", "email", "name", "address", "credit_card", "amount", "date_of_birth"}},
	"IE": {Code: "IE", Name: "Ireland", Law: "EU GDPR", Timezone: "Europe/Dublin", Currency: "EUR",
		Types: []string{"iban", "phone", "email", "name", "address", "credit_card", "amount", "date_of_birth"}},
	"NL": {Code: "NL", Name: "Netherlands", Law: "EU GDPR", Timezone: "Europe/Amsterdam", Currency: "EUR",
		Types: []string{"iban", "phone", "email", "name", "address", "credit_card", "amount", "date_of_birth"}},
	"IN": {Code: "IN", Name: "India", Law: "Digital Personal Data Protection Act 2023", Timezone: "Asia/Kolkata", Currency: "INR",
		Types: []string{"aadhaar", "phone", "email", "name", "address", "credit_card", "amount", "date_of_birth"}},
	"BR": {Code: "BR", Name: "Brazil", Law: "Lei Geral de Protecao de Dados (LGPD)", Timezone: "America/Sao_Paulo", Currency: "BRL",
		Types: []string{"cpf", "phone", "email", "name", "address", "credit_card", "amount", "date_of_birth"}},
	"CA": {Code: "CA", Name: "Canada", Law: "PIPEDA and provincial privacy laws", Timezone: "America/Toronto", Currency: "CAD",
		Types: []string{"phone", "email", "name", "address", "credit_card", "amount", "date_of_birth"}},
	"AU": {Code: "AU", Name: "Australia", Law: "Privacy Act 1988 and Australian Privacy Principles", Timezone: "Australia/Sydney", Currency: "AUD",
		Types: []string{"phone", "email", "name", "address", "credit_card", "amount", "date_of_birth"}},
	"SG": {Code: "SG", Name: "Singapore", Law: "Personal Data Protection Act 2012", Timezone: "Asia/Singapore", Currency: "SGD",
		Types: []string{"phone", "email", "name", "address", "credit_card", "amount", "date_of_birth"}},
	"NG": {Code: "NG", Name: "Nigeria", Law: "Nigeria Data Protection Act 2023", Timezone: "Africa/Lagos", Currency: "NGN",
		Types: []string{"phone", "email", "name", "address", "credit_card", "amount", "date_of_birth"}},
	"KE": {Code: "KE", Name: "Kenya", Law: "Kenya Data Protection Act 2019", Timezone: "Africa/Nairobi", Currency: "KES",
		Types: []string{"phone", "email", "name", "address", "credit_card", "amount", "date_of_birth"}},
	"GH": {Code: "GH", Name: "Ghana", Law: "Ghana Data Protection Act 2012 (Act 843)", Timezone: "Africa/Accra", Currency: "GHS",
		Types: []string{"phone", "email", "name", "address", "credit_card", "amount", "date_of_birth"}},
	"ZA": {Code: "ZA", Name: "South Africa", Law: "Protection of Personal Information Act 2013 (POPIA)", Timezone: "Africa/Johannesburg", Currency: "ZAR",
		Types: []string{"phone", "email", "name", "address", "credit_card", "amount", "date_of_birth"}},
}

func PackFor(country string) (Pack, bool) {
	p, ok := Packs[country]
	return p, ok
}

func TypesFor(country string) []string {
	p, ok := Packs[country]
	if !ok {
		return universalTypes
	}
	seen := map[string]bool{}
	var out []string
	for _, t := range p.Types {
		if !seen[t] {
			seen[t] = true
			out = append(out, t)
		}
	}
	return out
}
