package sys

import (
	"reflect"
	"testing"
)

func TestParseDNSResolvers(t *testing.T) {
	raw := `DNS configuration

resolver #1
  nameserver[0] : 223.5.5.5
  nameserver[1] : 8.8.8.8
resolver #2
  nameserver[0] : 223.5.5.5
`
	got := ParseDNSResolvers(raw)
	want := []string{"223.5.5.5", "8.8.8.8"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ParseDNSResolvers = %v, want %v", got, want)
	}
}
