// Package commentchurn warns about comments changed where code did not, and
// changed package overview sections over 60 words.
//
// Code is compared as Go tokens. Directives and example output count as code.
// Declarations are matched by package directory, receiver and name, so moved
// ones are still compared.
package commentchurn
