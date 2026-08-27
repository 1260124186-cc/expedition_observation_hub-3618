package domain

import "testing"

func TestStateRules(t *testing.T) {
	if !CanClassify(StatusPendingClassification) || CanClassify(StatusClassified) {
		t.Fatal("classification rule")
	}
	if !CanPublish(StatusClassified) || CanPublish(StatusPendingClassification) {
		t.Fatal("publish rule")
	}
	if !ValidLabel("amber") || ValidLabel("unknown") {
		t.Fatal("label rule")
	}
}
