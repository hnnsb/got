package main

import "testing"

func TestIsTransient(t *testing.T) {
	if !isTransient("banner exchange: kex_exchange_identification: read: Software caused connection abort") {
		t.Fatal("kex error should be transient")
	}
	if isTransient("fatal: Not possible to fast-forward, aborting.") {
		t.Fatal("ff error must not be retried")
	}
}
