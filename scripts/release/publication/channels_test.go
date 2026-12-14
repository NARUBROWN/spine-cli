package main

import (
	"reflect"
	"testing"
)

func TestChannelPromotion(t *testing.T) {
	p, err := read("../../../.github/release-policy.json")
	if err != nil {
		t.Fatal(err)
	}
	if p["channel_defaults"] != true {
		t.Fatal("channel defaults disabled")
	}
	targets := object(p, "rc_cohort")
	targets[core] = "v0.7.6-rc.1"
	echo := core + "-echo-platform"
	targets[echo] = "v0.2.1"
	preview := doc{"upstream_evidence": doc{core: doc{"selected_version": "v0.7.6-preview.2"}, echo: doc{"selected_version": "v0.2.1-preview.1"}}}
	previous, err := sourceComponents(p, "preview", preview)
	if err != nil || field(object(object(previous, "recipe"), "modules"), core) != "v0.7.6-preview.2" {
		t.Fatal(previous, err)
	}
	if _, err := sourceComponents(p, "preview", doc{}); err == nil {
		t.Fatal("missing snapshot accepted")
	}
	for _, tc := range []struct{ channel, latest, want, branch string }{
		{"rc", "v0.7.5", "v0.7.6-rc.1", "rc"},
		{"rc", "v0.7.6", "v0.7.6", "rc"},
		{"stable", "", "v0.7.6", "main"},
	} {
		c, cohort, err := channelComponents(p, tc.channel, func(path, q string) (string, error) {
			if tc.channel == "stable" || q != "latest" {
				t.Fatal(path, q)
			}
			return tc.latest, nil
		})
		recipe := object(c, "recipe")
		if err != nil || field(recipe, "dependency_channel") != tc.branch || field(object(recipe, "modules"), core) != tc.want || cohort[core] != tc.want || cohort[echo] != "v0.2.1" || len(cohort) != 8 {
			t.Fatal(c, cohort, err)
		}
		if tc.channel == "rc" {
			manifest := doc{"dependency_cohort": cohort}
			replay, err := sourceComponents(p, "rc", manifest)
			if err != nil || !reflect.DeepEqual(c, replay) {
				t.Fatal(replay, err)
			}
			cohort[core] = "v0.7.7"
			if _, err := sourceComponents(p, "rc", manifest); err == nil {
				t.Fatal("unapproved change accepted")
			}
		}
	}
	if targets[core] != "v0.7.6-rc.1" || object(object(p, "recipe"), "modules")[core] != "preview" {
		t.Fatal("mutated source policy")
	}
	targets[core] = "v0.7.6-preview.1"
	if err := validatePolicy(p); err == nil {
		t.Fatal("preview in RC cohort accepted")
	}
}
