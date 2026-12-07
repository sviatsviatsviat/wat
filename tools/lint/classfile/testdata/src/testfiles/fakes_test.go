package testfiles

type fakeStore struct{} // want `class fakeStore belongs in fakestore_test\.go, not fakes_test\.go`

func (fakeStore) Get() int { return 0 }

type fakeNet struct{} // want `class fakeNet belongs in fakenet_test\.go, not fakes_test\.go`

func (fakeNet) Dial() {}
