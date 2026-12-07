package detect

import (
	"regexp"
	"sort"
	"strings"
)

type Match struct {
	Type       string  `json:"type"`
	Value      string  `json:"value"`
	Start      int     `json:"start"`
	End        int     `json:"end"`
	Confidence float64 `json:"confidence"`
	Country    string  `json:"country,omitempty"`
}

type Custom struct {
	Name       string
	Re         *regexp.Regexp
	Confidence float64
}

type Engine struct {
	custom []Custom
}

func New() *Engine { return &Engine{} }

func (e *Engine) AddCustom(name, pattern string) error {
	re, err := regexp.Compile(pattern)
	if err != nil {
		return err
	}
	e.custom = append(e.custom, Custom{Name: name, Re: re, Confidence: 0.8})
	return nil
}

var (
	reEmail    = regexp.MustCompile(`[A-Za-z0-9._%+\-]+@[A-Za-z0-9.\-]+\.[A-Za-z]{2,}`)
	rePhoneInt = regexp.MustCompile(`\+\d{1,3}[\s\-]?\(?\d{1,4}\)?[\s\-]?\d{3,4}[\s\-]?\d{3,4}`)
	rePhoneLoc = regexp.MustCompile(`\b0[0-9]{8,10}\b`)
	reCard     = regexp.MustCompile(`\b(?:\d[ \-]?){12,18}\d\b`)
	reIBAN     = regexp.MustCompile(`(?i)\b[A-Z]{2}\d{2}[A-Z0-9]{11,30}\b`)
	reEmirates = regexp.MustCompile(`\b784[ \-]?\d{4}[ \-]?\d{7}[ \-]?\d\b`)
	reSaudi    = regexp.MustCompile(`\b[12]\d{9}\b`)
	reQatar    = regexp.MustCompile(`\b[23]\d{10}\b`)
	reEgypt    = regexp.MustCompile(`\b[23]\d{13}\b`)
	reNINO     = regexp.MustCompile(`(?i)\b[A-CEGHJ-PR-TW-Z]{2}\s?\d{2}\s?\d{2}\s?\d{2}\s?[A-D]\b`)
	reSSN      = regexp.MustCompile(`\b\d{3}[- ]\d{2}[- ]\d{4}\b`)
	reAadhaar  = regexp.MustCompile(`\b[2-9]\d{11}\b`)
	reCPF      = regexp.MustCompile(`\b\d{3}\.?\d{3}\.?\d{3}-?\d{2}\b`)
	reAmount   = regexp.MustCompile(`(?i)(?:£|\$|€|AED|SAR|QAR|EGP|USD|GBP|EUR)\s?\d[\d,]*(?:\.\d{2})?|\d[\d,]*(?:\.\d{2})?\s?(?:AED|SAR|QAR|EGP|USD|GBP|EUR)`)
	reAddress  = regexp.MustCompile(`(?i)(?:street|st\.|road|rd\.|avenue|ave\.|building|bldg\.|villa|apartment|apt\.|floor|po box|p\.o\. box|شارع|طريق|فيلا|شقة|عمارة|صندوق بريد)[^\n.;]{3,80}`)
	reNameEN   = regexp.MustCompile(`\b[A-Z][a-z]{1,20}(?:\s+[A-Z][a-z]{1,20}){1,2}\b`)
	reDOB      = regexp.MustCompile(`(?i)(?:born|dob|date of birth|تاريخ الميلاد)[^\d]{0,20}(\d{1,4}[-/.]\d{1,2}[-/.]\d{1,4})`)
	reNameAR   = regexp.MustCompile(`(?:اسمي|أنا|انا|الاسم)\s+([\p{Arabic}]+(?:\s+[\p{Arabic}]+){1,2})`)
)

var typePriority = map[string]int{
	"iban": 100, "emirates_id": 97, "egypt_id": 96, "credit_card": 95, "saudi_id": 93,
	"qatar_id": 92, "uk_nino": 90, "us_ssn": 89,
	"aadhaar": 88, "cpf": 87, "email": 80, "phone": 70,
	"date_of_birth": 60, "name": 40, "address": 35, "amount": 30,
}

func (e *Engine) Detect(text, country string) []Match {
	var out []Match

	add := func(loc []int, typ, c string, conf float64, valid func(string) bool) {
		v := text[loc[0]:loc[1]]
		if valid != nil && !valid(v) {
			return
		}
		out = append(out, Match{Type: typ, Value: v, Start: loc[0], End: loc[1], Confidence: conf, Country: c})
	}

	for _, loc := range reEmail.FindAllStringIndex(text, -1) {
		add(loc, "email", "", 0.99, nil)
	}
	for _, loc := range rePhoneInt.FindAllStringIndex(text, -1) {
		add(loc, "phone", phoneCountry(text[loc[0]:loc[1]]), 0.75, phoneValid)
	}
	for _, loc := range rePhoneLoc.FindAllStringIndex(text, -1) {
		add(loc, "phone", phoneCountry(text[loc[0]:loc[1]]), 0.7, phoneValid)
	}
	for _, loc := range reCard.FindAllStringIndex(text, -1) {
		add(loc, "credit_card", "", 0.97, cardValid)
	}
	for _, loc := range reIBAN.FindAllStringIndex(text, -1) {
		add(loc, "iban", ibanCountry(text[loc[0]:loc[1]]), 0.98, ibanValid)
	}
	for _, loc := range reEmirates.FindAllStringIndex(text, -1) {
		add(loc, "emirates_id", "AE", 0.98, emiratesValid)
	}
	for _, loc := range reSaudi.FindAllStringIndex(text, -1) {
		add(loc, "saudi_id", "SA", 0.95, saudiValid)
	}
	for _, loc := range reQatar.FindAllStringIndex(text, -1) {
		add(loc, "qatar_id", "QA", 0.9, qatarValid)
	}
	for _, loc := range reEgypt.FindAllStringIndex(text, -1) {
		add(loc, "egypt_id", "EG", 0.9, egyptValid)
	}
	for _, loc := range reNINO.FindAllStringIndex(text, -1) {
		add(loc, "uk_nino", "GB", 0.96, ninoValid)
	}
	for _, loc := range reSSN.FindAllStringIndex(text, -1) {
		add(loc, "us_ssn", "US", 0.95, ssnValid)
	}
	for _, loc := range reAadhaar.FindAllStringIndex(text, -1) {
		add(loc, "aadhaar", "IN", 0.97, aadhaarValid)
	}
	for _, loc := range reCPF.FindAllStringIndex(text, -1) {
		add(loc, "cpf", "BR", 0.96, cpfValid)
	}
	for _, loc := range reAmount.FindAllStringIndex(text, -1) {
		add(loc, "amount", "", 0.7, nil)
	}
	for _, loc := range reAddress.FindAllStringIndex(text, -1) {
		add(loc, "address", "", 0.55, nil)
	}
	for _, loc := range reNameEN.FindAllStringIndex(text, -1) {
		add(loc, "name", "", 0.55, englishNameValid)
	}
	for _, sub := range reDOB.FindAllStringSubmatchIndex(text, -1) {
		if len(sub) >= 4 && sub[2] >= 0 {
			add([]int{sub[2], sub[3]}, "date_of_birth", "", 0.9, nil)
		}
	}
	for _, sub := range reNameAR.FindAllStringSubmatchIndex(text, -1) {
		if len(sub) >= 4 && sub[2] >= 0 {
			add([]int{sub[2], sub[3]}, "name", "", 0.8, nil)
		}
	}
	for _, c := range e.custom {
		for _, loc := range c.Re.FindAllStringIndex(text, -1) {
			add(loc, c.Name, "", c.Confidence, nil)
		}
	}

	out = dedupe(out)
	if country != "" {
		packTypes := map[string]bool{}
		for _, t := range TypesFor(country) {
			packTypes[t] = true
		}
		sort.SliceStable(out, func(i, j int) bool {
			pi, pj := packTypes[out[i].Type], packTypes[out[j].Type]
			if pi != pj {
				return pi
			}
			return out[i].Start < out[j].Start
		})
	}
	return out
}

func dedupe(ms []Match) []Match {
	sort.SliceStable(ms, func(i, j int) bool {
		pi, pj := typePriority[ms[i].Type], typePriority[ms[j].Type]
		if pi != pj {
			return pi > pj
		}
		return (ms[i].End - ms[i].Start) > (ms[j].End - ms[j].Start)
	})
	var out []Match
	for _, m := range ms {
		overlap := false
		for _, o := range out {
			if m.Start < o.End && o.Start < m.End {
				overlap = true
				break
			}
		}
		if !overlap {
			out = append(out, m)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Start < out[j].Start })
	return out
}

func ibanCountry(s string) string {
	s = strings.ToUpper(strings.ReplaceAll(s, " ", ""))
	if len(s) < 2 {
		return ""
	}
	return s[:2]
}

func phoneCountry(s string) string {
	d := digitsOnly(s)
	if strings.HasPrefix(d, "00") {
		d = d[2:]
	}
	switch {
	case strings.HasPrefix(d, "971"):
		return "AE"
	case strings.HasPrefix(d, "966"):
		return "SA"
	case strings.HasPrefix(d, "974"):
		return "QA"
	case strings.HasPrefix(d, "20"):
		return "EG"
	case strings.HasPrefix(d, "44"):
		return "GB"
	case strings.HasPrefix(d, "1"):
		return "US"
	}
	return ""
}

var nameStop = map[string]bool{
	"the": true, "this": true, "that": true, "dear": true, "hello": true, "hi": true,
	"regards": true, "best": true, "thanks": true, "please": true, "customer": true,
	"support": true, "team": true, "bank": true, "account": true, "payment": true,
	"refund": true, "united": true, "arab": true, "emirates": true, "saudi": true,
	"arabia": true, "qatar": true, "egypt": true, "january": true, "february": true,
	"march": true, "april": true, "may": true, "june": true, "july": true, "august": true,
	"september": true, "october": true, "november": true, "december": true, "mr": true,
	"mrs": true, "ms": true, "dr": true, "sir": true, "madam": true, "my": true,
	"our": true, "your": true, "their": true, "his": true, "her": true, "we": true,
	"you": true, "they": true, "he": true, "she": true, "new": true, "york": true,
	"london": true, "dubai": true, "riyadh": true, "cairo": true, "doha": true,
	"monday": true, "tuesday": true, "wednesday": true, "thursday": true,
	"friday": true, "saturday": true, "sunday": true, "iban": true, "ssn": true,
	"nino": true, "aadhaar": true, "cpf": true, "visa": true, "mastercard": true,
	"road": true, "street": true, "avenue": true, "lane": true, "drive": true, "boulevard": true,
	"tower": true, "building": true, "floor": true, "apartment": true, "villa": true, "plaza": true,
}

func englishNameValid(s string) bool {
	words := strings.Fields(s)
	if len(words) < 2 || len(words) > 3 {
		return false
	}
	for _, w := range words {
		lw := strings.ToLower(w)
		if nameStop[lw] || len([]rune(w)) < 2 {
			return false
		}
	}
	return true
}
