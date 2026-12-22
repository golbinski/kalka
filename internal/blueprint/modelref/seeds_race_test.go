//go:build race

package modelref

// The race detector makes these tests many times slower and has nothing to
// find in them, so they are few here; make test and the CI also run the
// package without it.
const seeds = 200
