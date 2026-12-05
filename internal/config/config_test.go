package config

import "testing"

func TestValidClientID(t *testing.T) {
	valid := []string{
		"123456789012345678",
		"1234567890123456789",
		"12345678901234567890",
	}
	for _, id := range valid {
		if !ValidClientID(id) {
			t.Errorf("%q should be valid", id)
		}
	}

	invalid := []string{
		"",
		"123",
		"1234567890123456",      // too short
		"123456789012345678901", // too long
		"12345678901234567a",
		" 123456789012345678",
		"MTIzNDU2Nzg5MDEyMzQ1Njc4.ABCDEF",
	}
	for _, id := range invalid {
		if ValidClientID(id) {
			t.Errorf("%q should be invalid", id)
		}
	}
}
