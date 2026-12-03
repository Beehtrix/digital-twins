package agreement

import (
	"testing"
)

// TestAgreementUnderChange is the change test's own checks: after each change
// both APIs show it (step.then). Each shard's TestAgreementUnderChange
// compares its entities after each change (AgreementUnderChange); the checks
// run here once, under the same test's name, so a failure of one reads the
// same wherever it runs (the mutation harness names them: docs/mutation.md).
func TestAgreementUnderChange(t *testing.T) {
	t.Parallel()
	checkThen(t, underChangeSteps())
}

// TestAgreementAtTheSameClockTime is the clock test's own checks: an event
// dated in the future is in neither API until the clock reaches it, and in
// both the second it does.
func TestAgreementAtTheSameClockTime(t *testing.T) {
	t.Parallel()
	checkThen(t, sameClockSteps())
}
