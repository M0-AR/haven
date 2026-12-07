package detect

import "testing"

func TestDetectCoreTypes(t *testing.T) {
	e := New()
	text := "Email a@b.com card 4111 1111 1111 1111 phone +971501234567 iban GB82WEST12345698765432"
	ms := e.Detect(text, "AE")
	types := map[string]bool{}
	for _, m := range ms {
		types[m.Type] = true
	}
	for _, want := range []string{"email", "credit_card", "phone", "iban"} {
		if !types[want] {
			t.Fatalf("missing %s in %+v", want, ms)
		}
	}
}

func TestInvalidLuhnRejected(t *testing.T) {
	e := New()
	ms := e.Detect("card 4111 1111 1111 1112", "")
	for _, m := range ms {
		if m.Type == "credit_card" {
			t.Fatalf("invalid card accepted: %+v", m)
		}
	}
}

func TestEmiratesIDPrecedence(t *testing.T) {
	e := New()
	ms := e.Detect("Emirates ID 784-1985-1234567-3", "AE")
	for _, m := range ms {
		if m.Type == "emirates_id" {
			return
		}
	}
	t.Fatalf("valid emirates id not detected as emirates_id: %+v", ms)
}

func TestInvalidEmiratesIDRejected(t *testing.T) {
	e := New()
	ms := e.Detect("Emirates ID 784-1985-1234567-1", "AE")
	for _, m := range ms {
		if m.Type == "emirates_id" || m.Type == "credit_card" {
			t.Fatalf("invalid emirates id matched: %+v", m)
		}
	}
}

func TestArabicName(t *testing.T) {
	e := New()
	ms := e.Detect("مرحبا، اسمي نورة أحمد", "AE")
	found := false
	for _, m := range ms {
		if m.Type == "name" && m.Value == "نورة أحمد" {
			found = true
		}
	}
	if !found {
		t.Fatalf("arabic name not found: %+v", ms)
	}
}

func TestDedupeNoOverlap(t *testing.T) {
	e := New()
	ms := e.Detect("a@b.com and 4111111111111111", "")
	for i := 1; i < len(ms); i++ {
		if ms[i].Start < ms[i-1].End {
			t.Fatalf("overlapping matches: %+v", ms)
		}
	}
}

func TestCustomEntity(t *testing.T) {
	e := New()
	if err := e.AddCustom("employee_id", `EMP-\d{6}`); err != nil {
		t.Fatal(err)
	}
	ms := e.Detect("badge EMP-123456", "")
	found := false
	for _, m := range ms {
		if m.Type == "employee_id" && m.Value == "EMP-123456" {
			found = true
		}
	}
	if !found {
		t.Fatalf("custom entity not found: %+v", ms)
	}
}
