package testfiles

type fakeClock struct{}

func (fakeClock) Now() int { return 0 }

type helper struct{} // want `fakeclock_test\.go holds class fakeClock, so type helper belongs in its own file helper_test\.go`
