package config_test

import (
	"testing"

	"github.com/huykingsofm/project-b/platform/config"
)

func TestAStoreHoldsTheDocumentItWasMadeWithAtGenerationZeroAndANilStoreHoldsNothing(t *testing.T) {
	s, err := config.NewStore(document(nil))
	if err != nil {
		t.Fatal(err)
	}
	cur := s.Current()
	if cur.Generation != 0 || testCount.Get(cur.Snapshot) != 3 {
		t.Fatalf("current %+v", cur)
	}
	var none *config.Store
	if none.Current().Snapshot != nil || none.Changed() != nil {
		t.Fatal("a nil store holds something or signals")
	}
}

func TestAStoreIsNotMadeFromADocumentThatIsNotAWholeConfiguration(t *testing.T) {
	if s, err := config.NewStore(map[string]string{"test.count": "3"}); err == nil || s != nil {
		t.Fatalf("a store was made from a document that leaves variables out: %v", err)
	}
}

func TestADocumentIsTakenWholeAndSignalsOnceWhateverTheNumberOfApplys(t *testing.T) {
	s, err := config.NewStore(document(nil))
	if err != nil {
		t.Fatal(err)
	}
	doc := document(map[string]string{"test.count": "8"})
	if err := s.Apply(doc); err != nil {
		t.Fatal(err)
	}
	if s.Current().Generation != 1 {
		t.Fatalf("generation %d, want 1", s.Current().Generation)
	}
	if err := s.Apply(doc); err != nil {
		t.Fatal(err)
	}
	select {
	case <-s.Changed():
	default:
		t.Fatal("no signal after an Apply")
	}
	select {
	case <-s.Changed():
		t.Fatal("two Applys left two signals: a reader reads the latest anyway")
	default:
	}
}

func TestADocumentThatChangesAFixedVariableOrLeavesOneOutChangesNothing(t *testing.T) {
	s, err := config.NewStore(document(nil))
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Apply(document(map[string]string{"test.root": "65"})); err == nil {
		t.Fatal("a fixed variable was changed")
	}
	if err := s.Apply(map[string]string{"test.count": "4"}); err == nil {
		t.Fatal("a document that leaves variables out was taken")
	}
	if cur := s.Current(); cur.Generation != 0 || testCount.Get(cur.Snapshot) != 3 {
		t.Fatalf("the store changed: %+v", cur)
	}
}
