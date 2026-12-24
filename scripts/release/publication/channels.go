package main

import (
	"errors"
	"fmt"
	"maps"
	"reflect"

	"golang.org/x/mod/semver"
)

// The same policy and source tree travel through all three branches.
func channelComponents(p doc, channel string, lookup func(string, string) (string, error)) (doc, doc, error) {
	// Fixed stable recipes must be validated as written. Resolving "preview"
	// first would make rejection depend on the network and the branch tip.
	if channel == "stable" && p["channel_defaults"] != true {
		c, err := hashRecipe(object(p, "recipe"))
		return c, nil, err
	}
	if p["channel_defaults"] != true || channel == "preview" {
		c, err := components(p)
		return c, nil, err
	}
	recipe := maps.Clone(object(p, "recipe"))
	pins := maps.Clone(object(recipe, "modules"))
	targets := object(p, "rc_cohort")
	if len(targets) != len(modules) || (channel != "rc" && channel != "stable") {
		return nil, nil, errors.New("코어와 일곱 플랫폼의 승격 버전이 필요합니다")
	}
	cohort := doc{}
	for _, path := range modules {
		version := field(targets, path)
		match := releaseTag.FindStringSubmatch(version)
		if match == nil || match[2] == "preview" {
			return nil, nil, fmt.Errorf("잘못된 승격 버전 %s@%s", path, version)
		}
		if channel == "stable" {
			version = match[1]
		} else if match[2] == "rc" {
			// RC clients also select an already published release of the same version.
			published, err := lookup(path, "latest")
			if err != nil {
				return nil, nil, err
			}
			if published == match[1] {
				version = published
			}
		}
		cohort[path] = version
	}
	for path, v := range pins {
		if v == "preview" {
			if cohort[path] == nil {
				return nil, nil, fmt.Errorf("승격 대상이 없는 모듈 %s", path)
			}
			pins[path] = cohort[path]
		}
	}
	recipe["modules"] = pins
	recipe["dependency_channel"] = field(object(p, "branches"), channel)
	c, err := hashRecipe(recipe)
	return c, cohort, err
}

// Replay the verified Preview snapshot, never today's moving preview branch.
func sourceComponents(p doc, channel string, manifest doc) (doc, error) {
	if p["channel_defaults"] != true {
		return components(p)
	}
	if channel == "preview" {
		snapshot := object(manifest, "upstream_evidence")
		return resolveComponents(p, func(path, _ string) (string, error) {
			selected := field(object(snapshot, path), "selected_version")
			if !semver.IsValid(selected) {
				return "", fmt.Errorf("Preview 검증 버전 누락: %s", path)
			}
			return selected, nil
		})
	}
	recorded := object(manifest, "dependency_cohort")
	expected, cohort, err := channelComponents(p, channel, func(path, _ string) (string, error) { return field(recorded, path), nil })
	if err != nil {
		return nil, err
	}
	if !reflect.DeepEqual(manifest["dependency_cohort"], cohort) || manifest["public_validation_scope"] == "tag-install" {
		return nil, errors.New("이전 후보의 전체 모듈 검증 기록이 정책과 다릅니다")
	}
	return expected, nil
}
