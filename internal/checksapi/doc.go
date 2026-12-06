// Package checksapi defines the checks that modules provide and the findings
// they report.
//
// A check receives a Repo, reports each violation with Repo.Fail and returns
// an error only when it could not look. Checks run the same in CI and locally,
// so this package and the checks written against it import nothing from
// internal/hookapis.
package checksapi
